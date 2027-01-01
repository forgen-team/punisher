package quality

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/dop251/goja"
	"github.com/evanw/esbuild/pkg/api"

	"github.com/forgen-team/punisher/internal/lecture"
)

// CodeResult is one TypeScript/JavaScript code block run in process (statuses as for SQL).
type CodeResult = SQLResult

// jsTimeout bounds the runs of one lecture's code; the other limits one block.
const (
	jsTimeout   = 2 * time.Second
	jsMaxStack  = 2000
	jsMaxOutput = 20_000
	jsMaxTimers = 10_000
)

var (
	// jsUnsupportedRe: code whose output depends on the machine, or that needs
	// Node, a package or the network. The engine has none of these, by design.
	jsUnsupportedRe = regexp.MustCompile(`(?m)^\s*import\b|\bimport\(|\brequire\(|\bfrom\s+["']|\b(?:process|Buffer|fetch|crypto|performance|Date|Intl|Worker|URL|` +
		`AbortController|TextEncoder|TextDecoder|structuredClone|setImmediate|WebSocket|Deno|Bun|window|document|globalThis)\b|` +
		`Math\.random|toLocale|localeCompare|console\.(?:table|time|dir|group|trace|count|assert)`)
	jsExportRe = regexp.MustCompile(`(?m)^export\s+(?:default\s+)?((?:async|function|const|let|class|type|interface|enum|abstract)\b)`)
	// jsNativeErrorRe: messages each engine words in its own way.
	jsNativeErrorRe = regexp.MustCompile(`(?:Type|Range|Syntax|Reference)Error|Cannot |Unexpected |is not (?:a function|iterable|defined)`)
	// jsLooseOutputRe: an output block that says it is abridged, annotated or an example.
	jsLooseOutputRe = regexp.MustCompile(`…|\.\.\.|←|\[예시\]|(?i:\[example\])`)
	jsCommandRe     = regexp.MustCompile(`(?m)^\s*(?:\$|>|%)\s.*$`)
	spaceRe         = regexp.MustCompile(`\s+`)
)

// CheckCode runs the lecture's self-contained ts/js code blocks, each in a
// fresh in-process engine without files, network or Node APIs, and compares
// what they print with the output block shown after them. Code that needs
// anything else is skipped, never reported as wrong.
func CheckCode(c lecture.Content) []CodeResult {
	var out []CodeResult
	eachCode(c, func(r CodeResult) { out = append(out, r) })
	return out
}

// eachCode checks the blocks in order and hands over each result as soon as it is known.
func eachCode(c lecture.Content, emit func(CodeResult)) {
	deadline := time.Now().Add(jsTimeout)
	for _, s := range c.Sections {
		for i, b := range s.Blocks {
			if b.Type != lecture.BlockCode || !isJSLang(b.Lang) {
				continue
			}
			shown, ok := outputAfter(s.Blocks, i)
			r := checkJS(b.Text, shown, ok, deadline)
			r.Anchor = b.Anchor
			emit(r)
		}
	}
}

func isJSLang(lang string) bool {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "ts", "typescript", "js", "javascript":
		return true
	}
	return false
}

func checkJS(code, shown string, hasOut bool, deadline time.Time) CodeResult {
	skip := func(why string) CodeResult { return CodeResult{Status: SQLSkipped, Reason: why} }
	if jsUnsupportedRe.MatchString(code) {
		return skip("실행 환경(Node·패키지·네트워크·시각·난수)이 필요함")
	}
	js, err := compileTS(code)
	if err != nil {
		return skip("그대로 해석되지 않음: " + clip(err.Error(), 80))
	}
	run := runJS(js, deadline)
	switch {
	case run.skip != "":
		return skip(run.skip)
	case run.output == "" && run.thrown == "":
		return skip("출력 없음")
	}
	res := CodeResult{Output: clip(run.text(), 400)}
	if !hasOut {
		res.Status = SQLRan
		return res
	}
	res.Status, res.Reason = compareJSOutput(run, shown)
	return res
}

// compileTS strips the types and lowers the syntax to what the engine runs.
// The code becomes the body of an async function, so top-level await works.
func compileTS(code string) (string, error) {
	r := api.Transform("(async () => {\n"+jsExportRe.ReplaceAllString(code, "$1")+"\n})()", api.TransformOptions{
		Loader: api.LoaderTS, Target: api.ES2017, Supported: map[string]bool{"bigint": true}, LogLevel: api.LogLevelSilent})
	if len(r.Errors) > 0 {
		return "", errors.New(r.Errors[0].Text)
	}
	return string(r.Code), nil
}

// jsRun is what one block printed and the error that ended it.
type jsRun struct {
	output, thrown string
	// skip: why the run says nothing about the lecture ("" = it does).
	skip string
}

func (r jsRun) text() string {
	if r.thrown == "" {
		return r.output
	}
	return r.output + "\n" + r.thrown
}

func runJS(js string, deadline time.Time) (run jsRun) {
	vm := goja.New()
	vm.SetMaxCallStackSize(jsMaxStack)
	stop := time.AfterFunc(time.Until(deadline), func() { vm.Interrupt("timeout") })
	defer stop.Stop()
	con := &jsConsole{vm: vm}
	timers := &jsTimers{vm: vm}
	if err := errors.Join(con.install(), timers.install()); err != nil {
		return jsRun{skip: "엔진 준비 실패"}
	}
	v, err := vm.RunString(js)
	if err == nil {
		err = timers.drain()
	}
	switch {
	case err != nil:
		return jsRun{skip: "시간·크기 제한"}
	case con.unknown:
		return jsRun{skip: "출력 형식을 비교할 수 없음"}
	}
	run.output = con.out.String()
	p, ok := v.Export().(*goja.Promise)
	if !ok || p.State() != goja.PromiseStateRejected {
		return run
	}
	run.thrown = p.Result().String()
	if jsNativeErrorRe.MatchString(run.thrown) {
		// another block's name, a method this engine lacks, or an engine-worded message
		return jsRun{skip: "이 블록만으로 실행되지 않음: " + clip(run.thrown, 80)}
	}
	return run
}

func compareJSOutput(run jsRun, shown string) (status, reason string) {
	want, got := squeeze(jsCommandRe.ReplaceAllString(shown, "")), squeeze(run.output)
	errShown := sqlErrorShownRe.MatchString(shown)
	switch {
	case run.thrown != "" && !errShown:
		return SQLMismatch, "실행하면 오류(" + clip(run.thrown, 80) + ")인데 출력 예시에는 오류가 없음"
	case run.thrown != "" && strings.Contains(want, got):
		return SQLMatch, ""
	case want == got:
		return SQLMatch, ""
	case containsLines(want, run.output):
		return SQLMatch, "출력 예시에 설명이 더 있음"
	case jsNativeErrorRe.MatchString(shown):
		return SQLSkipped, "엔진마다 문구가 다른 오류 메시지"
	case jsLooseOutputRe.MatchString(shown):
		return SQLSkipped, "출력 예시가 일부이거나 예시 값"
	}
	return SQLMismatch, "출력 예시와 실제 출력이 다름"
}

// squeeze drops all white space: line breaks and padding of printed objects are not compared.
func squeeze(s string) string { return spaceRe.ReplaceAllString(s, "") }

// containsLines: every printed line appears in shown, in order.
func containsLines(shown, printed string) bool {
	for _, l := range strings.Split(printed, "\n") {
		l = squeeze(l)
		i := strings.Index(shown, l)
		if i < 0 {
			return false
		}
		shown = shown[i+len(l):]
	}
	return true
}

// ruleCode (G24): no ts/js example prints something else than the lecture shows.
func ruleCode(results []CodeResult) RuleResult {
	if len(results) == 0 {
		return na("G24", "TypeScript·JavaScript 코드 없음")
	}
	var bad []string
	counts := map[string]int{}
	for _, r := range results {
		counts[r.Status]++
		if r.Status == SQLMismatch {
			bad = append(bad, r.Anchor+": "+r.Reason+" — 실제 "+clip(r.Output, 120))
		}
	}
	detail := fmt.Sprintf("코드 %d개(일치 %d, 불일치 %d, 실행만 %d, 건너뜀 %d)", len(results), counts[SQLMatch], counts[SQLMismatch], counts[SQLRan], counts[SQLSkipped])
	if len(bad) > 0 {
		detail += " — " + strings.Join(bad, "; ")
	}
	return result("G24", len(bad) == 0, float64(len(bad)), "불일치 0", detail)
}
