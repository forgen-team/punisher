// Command punisher runs the standalone Punisher learning app: a local web
// server on 127.0.0.1 with the UI embedded, SQLite storage and lecture
// generation through the locally installed Claude Code CLI.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	seedfiles "github.com/forgen-team/punisher/curriculum"
	"github.com/forgen-team/punisher/internal/agycli"
	"github.com/forgen-team/punisher/internal/backup"
	"github.com/forgen-team/punisher/internal/claudecli"
	"github.com/forgen-team/punisher/internal/clicore"
	"github.com/forgen-team/punisher/internal/codexcli"
	"github.com/forgen-team/punisher/internal/config"
	"github.com/forgen-team/punisher/internal/curriculum"
	"github.com/forgen-team/punisher/internal/glossary"
	httpapi "github.com/forgen-team/punisher/internal/http"
	"github.com/forgen-team/punisher/internal/http/handlers"
	"github.com/forgen-team/punisher/internal/llm"
	"github.com/forgen-team/punisher/internal/middleware"
	"github.com/forgen-team/punisher/internal/phone"
	"github.com/forgen-team/punisher/internal/quality"
	"github.com/forgen-team/punisher/internal/reminder"
	"github.com/forgen-team/punisher/internal/scheduler"
	"github.com/forgen-team/punisher/internal/services"
	"github.com/forgen-team/punisher/internal/store"
	"github.com/forgen-team/punisher/internal/webui"
	"github.com/forgen-team/punisher/internal/witems"
	"github.com/forgen-team/punisher/migrations"
)

// version is set at build time (-ldflags "-X main.version=...").
var version = "dev"

func main() {
	if len(os.Args) > 1 && os.Args[1] == quality.CodeChildCommand {
		os.Exit(quality.RunCodeChild(os.Stdin, os.Stdout))
	}
	if exe, err := os.Executable(); err != nil {
		log.Printf("code examples run in this process: %v", err)
	} else {
		quality.RunCodeIn(exe)
	}
	if len(os.Args) > 1 && os.Args[1] == "phone" {
		os.Exit(runPhone(os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "samples" {
		os.Exit(runSamples(os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "quality" {
		os.Exit(runQuality(os.Args[2:], os.Stdout))
	}
	if len(os.Args) > 1 && (os.Args[1] == "export" || os.Args[1] == "import") {
		os.Exit(runBackup(os.Args[1], os.Args[2:]))
	}
	cfg := config.Load()
	showVersion := flag.Bool("version", false, tr("버전을 출력하고 종료", "print the version and exit"))
	flag.IntVar(&cfg.Port, "port", cfg.Port, tr("포트 (0 = 4710, 사용 중이면 빈 포트)", "port (0 = 4710, or a free port if taken)"))
	flag.StringVar(&cfg.DataDir, "data-dir", cfg.DataDir, tr("데이터 폴더 (punisher.db 위치)", "data folder (where punisher.db lives)"))
	noBrowser := flag.Bool("no-browser", false, tr("시작할 때 브라우저를 열지 않음", "do not open the browser on start"))
	flag.Usage = func() {
		flag.CommandLine.SetOutput(os.Stderr)
		flag.PrintDefaults()
		fmt.Fprintln(os.Stderr, "\n"+phoneUsage+"\n\n"+backupUsage)
	}
	flag.Parse()
	if flag.NArg() > 0 {
		fmt.Fprintln(os.Stderr, phoneUsage)
		os.Exit(2)
	}
	if *showVersion {
		fmt.Printf("punisher %s\npart of the forgen family — https://github.com/forgen-team/forgen\n© 2026 jang-ujin · MIT License\n", version)
		return
	}
	if *noBrowser {
		cfg.OpenBrowser = false
	}
	if err := run(cfg); err != nil {
		log.Fatalf("punisher: %v", err)
	}
}

const phoneUsage = `폰 연결 (순서는 README.ko.md의 8번을 보세요):
  punisher phone on    내 폰에서 열 수 있게 켜기. Tailscale이 필요하고, 로그인할 때 자동으로 켜져요
  punisher phone off   끄기. 자동 시작도 함께 꺼져요`

// runPhone handles `punisher phone on|off` and returns the exit code.
func runPhone(args []string) int {
	if len(args) != 1 || (args[0] != "on" && args[0] != "off") {
		fmt.Fprintln(os.Stderr, phoneUsage)
		return 2
	}
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		fmt.Fprintln(os.Stderr, tr("폰 연결은 macOS와 Linux에서만 쓸 수 있어요.", "Phone access is available on macOS and Linux only."))
		return 1
	}
	m, err := newPhoneManager()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// The first Ctrl+C cleans up; a second one is free to end the process.
	context.AfterFunc(ctx, stop)
	if args[0] == "on" {
		err = m.On(ctx)
	} else {
		err = m.Off(ctx)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func newPhoneManager() (*phone.Manager, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf(tr("실행 파일 위치를 찾지 못했어요: %w", "could not find the executable: %w"), err)
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return nil, fmt.Errorf(tr("실행 파일 위치를 찾지 못했어요: %w", "could not find the executable: %w"), err)
	}
	if strings.Contains(exe, "/go-build") {
		return nil, errors.New(tr("go run 으로는 켤 수 없어요. 설치한 punisher 로 실행해 주세요.", "this cannot be enabled from go run; run the installed punisher instead"))
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf(tr("홈 폴더를 찾지 못했어요: %w", "could not find the home folder: %w"), err)
	}
	cfg := config.Load()
	// launchd starts with a minimal environment; keep what finding claude needs
	// and this user's Punisher settings.
	var env []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "PATH=") || strings.HasPrefix(kv, "LANG=") || strings.HasPrefix(kv, "LC_ALL=") ||
			strings.HasPrefix(kv, "LC_MESSAGES=") || strings.HasPrefix(kv, "PUNISHER_") {
			env = append(env, kv)
		}
	}
	return phone.New(cfg.DataDir, cfg.DataDir != config.DefaultDataDir(), exe, home, env), nil
}

// loadPhoneAccess reads the phone-access settings. A broken file means phone
// access stays off rather than failing the app.
func loadPhoneAccess(dataDir string) phone.Access {
	access, err := phone.LoadAccess(dataDir)
	if err != nil {
		log.Printf(tr("폰 연결 설정을 무시합니다: %v", "ignoring the phone access setting: %v"), err)
		return phone.Access{}
	}
	return access
}

func run(cfg config.Config) error {
	app := cfg.Witems
	if app.Enabled {
		if err := app.Validate(); err != nil {
			return err
		}
		cfg.OpenBrowser = false
	}
	ln, existing, err := listenFor(cfg)
	if err != nil {
		return err
	}
	if existing != "" {
		fmt.Printf(tr("Punisher가 이미 실행 중입니다: %s\n", "Punisher is already running: %s\n"), existing)
		if cfg.OpenBrowser {
			openBrowser(existing)
		}
		return nil
	}
	url := "http://" + ln.Addr().String()

	// 같은 데이터 폴더를 두 번 열지 않게(가져오기와 겹치지 않게) 잠근다.
	lock, err := backup.Lock(cfg.DataDir)
	if err != nil {
		_ = ln.Close()
		return err
	}
	defer backup.Unlock(lock)
	ctx := context.Background()
	dbPath := filepath.Join(cfg.DataDir, "punisher.db")
	st, err := store.Open(dbPath)
	if err != nil {
		_ = ln.Close()
		return err
	}
	defer st.Close()
	// 설정을 저장한 적 없는 사용자의 언어는 OS 로캘(PUNISHER_LOCALE 로 덮어쓰기)을 따른다.
	store.SetDefaultLocale(cfg.Locale)
	if !cfg.Witems.Enabled {
		store.SetDefaultAIProvider(detectProvider(cfg))
	}
	if err := st.Migrate(ctx, migrations.Files); err != nil {
		return fmt.Errorf("migrations: %w", err)
	}
	if err := syncCurriculum(ctx, cfg, st); err != nil {
		return fmt.Errorf("curriculum seed: %w", err)
	}
	if !app.Enabled {
		// Witems 앱은 옮겨 온 기록으로 시작하므로 맛보기 강의를 넣지 않는다.
		seedSamples(ctx, st)
	}
	// 확인 문항 만들기·채점은 이 프로세스 안에서만 돌므로, 지난 실행이 남긴 진행 중 작업은 끝나지 않는다.
	if r, err := st.RecoverInterruptedChecks(ctx); err != nil {
		log.Printf("recover interrupted checks: %v", err)
	} else if r != (store.RecoveredChecks{}) {
		log.Printf("recovered interrupted checks: %d jobs, %d sessions, %d turns, %d exercise attempts", r.Jobs, r.Sessions, r.Turns, r.Attempts)
	} // 데이터 폴더 잠금이 있어 프로세스는 하나뿐이다: 지금 '생성 중'인 강의는 지난 실행의 것이라, 다시 만들 수 있게 끝낸다.
	if n, err := st.FailStaleJobs(ctx, 0); err != nil {
		log.Printf("end interrupted jobs: %v", err)
	} else if n > 0 {
		log.Printf("ended %d interrupted generation jobs", n)
	}

	gen, status, ai := newGenerator(cfg, st)
	terms, err := glossary.Load(seedfiles.Glossary)
	if err != nil {
		log.Printf("glossary: %v (term glosses are generated instead)", err)
	}
	svc := &services.Service{
		Glossary: terms,
		Store:    st,
		LLM:      gen,
		Keys:     services.GatewayKeys{},
		Hub:      services.NewHub(),
		Cfg: services.Config{
			LectureModel:      cfg.LectureModel,
			FastModel:         cfg.FastModel,
			OwnerUserID:       middleware.LocalUserID,
			DailyLectureLimit: cfg.DailyLectureLimit,
			DailyTokenLimit:   cfg.DailyTokenLimit,
			LibraryAhead:      cfg.LibraryAhead,
			NightAhead:        cfg.NightAhead,
			NightStartHour:    cfg.NightStartHour,
			NightEndHour:      cfg.NightEndHour,
			StudyPregenerate:  cfg.StudyPregenerate,
			LectureMaxTokens:  cfg.LectureMaxTokens,
			// 단독판은 사용자가 한 명이라 라이브러리(추천 미리 만들기) 강의도 그 사람의 프롬프트를 따른다.
			LibraryUsesUserPrompts: true,

			CheckModel:           cfg.CheckModel,
			CheckRegradeModel:    cfg.CheckRegradeModel,
			DailyCheckTokenLimit: cfg.DailyCheckTokenLimit,

			BackfillReviewEnabled: cfg.BackfillReviewEnabled,
			InstantOutline:        cfg.InstantOutline,
			LectureVerify:         cfg.LectureVerify,
		},
	}
	if hosts, err := quality.CurriculumHosts(seedfiles.Files); err != nil {
		log.Printf("source hosts: %v (official hosts only)", err)
	} else {
		svc.SourceHosts = hosts
	}
	if cfg.LinkCheck {
		svc.Links = quality.NewLinkChecker()
	}

	if app.Enabled && app.RSSServerURL != "" {
		// 다음 챕터 제안에 Witems RSS 의 최근 읽은 글·관심 신호를 쓴다(비우면 끔).
		svc.Signals = witems.OwnerSignals{
			Source:      services.RSSSignals{BaseURL: app.RSSServerURL, Token: app.InternalToken},
			OwnerUserID: app.OwnerUserID,
		}
	}
	deps := httpapi.RouterDependencies{
		Store: st, Services: svc, Claude: status, AppVersion: version, DataDir: cfg.DataDir,
	}
	if ai != nil {
		deps.AIProviders, deps.SelectedAI = ai.statuses, ai.router.Provider
	}
	if app.Enabled {
		guard := &witems.Guard{AuthServiceURL: app.AuthServiceURL, OwnerUserID: app.OwnerUserID, Origin: app.Origin, InternalToken: app.InternalToken}
		deps.Guard = guard.Middleware
		deps.App = witems.AppHandler(version)
	} else {
		access := loadPhoneAccess(cfg.DataDir)
		deps.UI, deps.AllowedHost, deps.AllowedLogin = webui.Handler(), access.Host, access.Login
	}
	// No WriteTimeout: instant lectures stream over SSE for minutes.
	srv := &http.Server{
		Handler:           httpapi.NewRouter(deps),
		ReadHeaderTimeout: 10 * time.Second,
	}

	schedCtx, stopScheduler := context.WithCancel(llm.WithBackground(context.Background()))
	defer stopScheduler()
	if cfg.SchedulerEnabled {
		sched := &scheduler.Scheduler{Svc: svc, Interval: cfg.SchedulerInterval, InitialDelay: 2 * time.Minute}
		go sched.Run(schedCtx)
	}
	// 복습 알림(설정 > 학습에서 켬): 단독판 macOS 만. Witems 앱 모드는 앱이 보낼 알림 경로가 없어 앱 안 배지만 쓴다.
	if !app.Enabled && runtime.GOOS == "darwin" {
		go reminder.Run(schedCtx, st, middleware.LocalUserID, func(ctx context.Context) string { return st.LocaleFor(ctx, middleware.LocalUserID) }, reminder.MacNotify)
	}

	// Register before serving: startup below can take seconds (the AI CLI
	// check), and a signal arriving then must still shut down cleanly.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()

	if ai != nil {
		reportProvider(ctx, ai)
	} else {
		reportGateway(ctx, status)
	}
	if app.Enabled {
		log.Printf("punisher %s (Witems app) listening on %s, data %s", version, ln.Addr(), dbPath)
	} else {
		fmt.Printf(tr("\nPunisher 실행 중: %s\n데이터: %s\n종료하려면 이 창에서 Ctrl+C 를 누르세요.\n\n", "\nPunisher is running: %s\nData: %s\nPress Ctrl+C in this window to quit.\n\n"), url, dbPath)
	}
	if cfg.OpenBrowser {
		openBrowser(url)
	}

	select {
	case <-stop:
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("server: %w", err)
		}
	}
	fmt.Println(tr("종료합니다...", "Shutting down..."))
	stopScheduler()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
	return nil
}

// localAI is the standalone generation backend: the provider router and
// each provider's status source.
type localAI struct {
	router   *llm.Router
	statuses map[string]handlers.ClaudeStatusSource
}

// newGenerator picks the generation backend: the host claude-gateway in the
// Witems app mode (ai = nil), otherwise the local AI CLIs behind a router that
// reads the owner's aiProvider setting on every call.
func newGenerator(cfg config.Config, st *store.SQLiteStore) (services.LLM, handlers.ClaudeStatusSource, *localAI) {
	if cfg.Witems.Enabled {
		gw := &llm.ClaudeGatewayClient{BaseURL: cfg.Witems.GatewayURL, InternalToken: cfg.Witems.InternalToken}
		// The gateway lets a call wait 45 s at most, so long generations take turns here first.
		gate := clicore.NewGate(clicore.GateConfig{Concurrency: cfg.Concurrency, DailyLimit: cfg.DailyCallLimit})
		return &clicore.Queued{Client: gw, Gate: gate, Codes: clicore.CodesFor(llm.ProviderClaudeGateway, "")}, witems.GatewayStatus{Client: gw}, nil
	}
	// One gate for every provider: the process limit and daily cap hold whichever AI is selected.
	gate := clicore.NewGate(clicore.GateConfig{Concurrency: cfg.Concurrency, DailyLimit: cfg.DailyCallLimit})
	tmp := filepath.Join(cfg.DataDir, "tmp")
	claude := claudecli.New(claudecli.Config{Bin: cfg.ClaudeBin, TempBase: tmp, Gate: gate, DefaultModel: cfg.LectureModel})
	codex := codexcli.New(codexcli.Config{Bin: cfg.CodexBin, TempBase: tmp, Gate: gate})
	agy := agycli.New(agycli.Config{Bin: cfg.AgyBin, TempBase: tmp, Gate: gate})
	router := &llm.Router{
		Clients: map[string]llm.Client{llm.ProviderClaude: claude, llm.ProviderCodex: codex, llm.ProviderAgy: agy},
		Tiers: map[string]llm.Tiers{
			llm.ProviderCodex: {Lecture: cfg.CodexLectureModel, Fast: cfg.CodexFastModel},
			llm.ProviderAgy:   {Lecture: cfg.AgyLectureModel, Fast: cfg.AgyFastModel},
		},
		FastModel:    cfg.FastModel,
		RegradeModel: cfg.CheckRegradeModel,
		Selected:     func(ctx context.Context) string { return st.AIProviderFor(ctx, middleware.LocalUserID) },
	}
	ai := &localAI{router: router, statuses: map[string]handlers.ClaudeStatusSource{
		llm.ProviderClaude: claude, llm.ProviderCodex: codex, llm.ProviderAgy: agy}}
	return router, claude, ai
}

// listenFor binds the Witems app address as given (inside a container), or
// the standalone loopback port.
func listenFor(cfg config.Config) (net.Listener, string, error) {
	if !cfg.Witems.Enabled {
		return listen(cfg.Port)
	}
	ln, err := net.Listen("tcp", cfg.Witems.Addr)
	if err != nil {
		return nil, "", fmt.Errorf("listen %s: %w", cfg.Witems.Addr, err)
	}
	return ln, "", nil
}

func reportGateway(ctx context.Context, status handlers.ClaudeStatusSource) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if st := status.Status(ctx); st.Ready {
		log.Printf("claude-gateway connected (%s)", st.Version)
	} else {
		log.Printf("claude-gateway not ready: %s", st.Code)
	}
}

// listen binds 127.0.0.1 on the requested port (default 4710). When the
// default port is taken by another running Punisher its URL is returned so
// the caller can just open it; when taken by something else a free port is
// used instead.
func listen(port int) (net.Listener, string, error) {
	explicit := port != 0
	if port == 0 {
		port = config.DefaultPort
	}
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	ln, err := net.Listen("tcp", addr)
	if err == nil {
		return ln, "", nil
	}
	if url := "http://" + addr; isPunisher(url) {
		return nil, url, nil
	}
	if explicit {
		return nil, "", fmt.Errorf(tr("포트 %d 를 사용할 수 없습니다: %w", "port %d is not available: %w"), port, err)
	}
	ln, err = net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, "", fmt.Errorf("listen: %w", err)
	}
	return ln, "", nil
}

func isPunisher(url string) bool {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(url + "/v1/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var body struct {
		Service string `json:"service"`
	}
	return json.NewDecoder(resp.Body).Decode(&body) == nil && body.Service == "punisher"
}

// providerNames are the startup-report names of the AIs.
var providerNames = map[string]string{llm.ProviderClaude: "Claude Code", llm.ProviderCodex: "Codex", llm.ProviderAgy: "Antigravity (agy)"}

// providerCommands are their terminal commands (install / sign-in hints).
var providerCommands = map[string][2]string{
	llm.ProviderClaude: {"claude", "`claude` (/login)"},
	llm.ProviderCodex:  {"codex", "`codex login`"},
	llm.ProviderAgy:    {"agy", "`agy`"},
}

// reportProvider prints the selected AI's state at startup.
func reportProvider(ctx context.Context, ai *localAI) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	p := ai.router.Provider(ctx)
	st := ai.statuses[p].Status(ctx)
	name, cmd := providerNames[p], providerCommands[p]
	switch st.Code {
	case p + "_unavailable":
		fmt.Println(tr("[주의] "+services.ProviderMessage(p, "missing"),
			fmt.Sprintf("[warning] %s (the %s command) was not found. Install it, sign in with %s in a terminal, then try again.", name, cmd[0], cmd[1])))
	case p + "_not_logged_in":
		fmt.Println(tr("[주의] "+services.ProviderMessage(p, "logged_out"),
			fmt.Sprintf("[warning] %s is not signed in. Run %s in a terminal and sign in, then try again.", name, cmd[1])))
	default:
		fmt.Printf(tr("%s 연결됨 (%s)\n", "%s connected (%s)\n"), name, st.Version)
	}
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		log.Printf(tr("브라우저를 열지 못했습니다(%v). 직접 %s 를 여세요.", "Could not open the browser (%v). Open %s yourself."), err, url)
		return
	}
	go func() { _ = cmd.Wait() }()
}

// syncCurriculum loads the embedded seed (or PUNISHER_CURRICULUM_DIR in dev),
// validates it and upserts it in one transaction. An invalid seed aborts startup.
func syncCurriculum(ctx context.Context, cfg config.Config, st store.Store) error {
	var source fs.FS = seedfiles.Files
	if cfg.CurriculumDir != "" {
		source = os.DirFS(cfg.CurriculumDir)
		log.Printf("loading curriculum from %s", cfg.CurriculumDir)
	}
	seed, err := curriculum.Load(source)
	if err != nil {
		return err
	}
	applied, err := st.SyncCurriculum(ctx, seed)
	if err != nil {
		return err
	}
	if applied {
		log.Printf("curriculum %s applied: %d concepts, %d edges, %d aliases",
			seed.Version[:12], len(seed.Concepts), len(seed.Edges), len(seed.Aliases))
	}
	return nil
}

// detectProvider is the AI for a user who has not chosen one: PUNISHER_AI_PROVIDER
// when valid, else the first installed CLI of claude, codex, agy (claude if none).
func detectProvider(cfg config.Config) string {
	if p := strings.ToLower(strings.TrimSpace(os.Getenv("PUNISHER_AI_PROVIDER"))); llm.ValidProvider(p) {
		return p
	}
	switch {
	case claudecli.ResolveBin(cfg.ClaudeBin) != "":
		return llm.ProviderClaude
	case codexcli.ResolveBin(cfg.CodexBin) != "":
		return llm.ProviderCodex
	case agycli.ResolveBin(cfg.AgyBin) != "":
		return llm.ProviderAgy
	}
	return llm.ProviderClaude
}
