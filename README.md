<p align="center">
  <img src="assets/banner.png" alt="punisher" width="100%"/>
</p>

<p align="center">
  <strong>Thirty minutes of CS fundamentals a day, written for you by your own AI coding CLI.</strong><br/>
  Runs on your own computer (macOS or Linux), and generates lectures with your own Claude Code, Codex or Antigravity login.
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-yellow.svg" alt="License: MIT"/></a>
  <img src="https://img.shields.io/badge/macOS-universal-lightgrey.svg" alt="macOS universal"/>
  <img src="https://img.shields.io/badge/Linux-amd64%20%7C%20arm64-lightgrey.svg" alt="Linux amd64 | arm64"/>
  <a href="https://github.com/forgen-team/punisher/actions/workflows/ci.yml"><img src="https://github.com/forgen-team/punisher/actions/workflows/ci.yml/badge.svg" alt="CI"/></a>
  <a href="https://github.com/forgen-team/forgen"><img src="https://img.shields.io/badge/forgen-family-f97316.svg" alt="Part of the forgen family"/></a>
</p>

<p align="center">
  English &middot; <a href="README.ko.md">한국어</a>
</p>

---

> **Lectures are written by AI and can be wrong.** Every lecture passes a factual review before it is published, but check the sources and the review badge, and treat numbers and version-specific details with care.

<p align="center">
  <img src="assets/screenshots/today.png" alt="Today" width="49%"/>
  <img src="assets/screenshots/lecture.png" alt="Lecture with an in-lecture exercise" width="49%"/>
  <img src="assets/screenshots/check.png" alt="Check with a tutor" width="49%"/>
  <img src="assets/screenshots/map.png" alt="Knowledge map" width="49%"/>
</p>

## What it is

Punisher is a personal learning app for computer-science fundamentals, in English or Korean.

- **Today's lecture.** It recommends the next concept to study and writes a ~30-minute lecture on it, streamed live as your AI writes.
- **Your level.** On first start it asks how much you have coded (new to coding · some code · web developer · solid CS) and how well you know each area. Explanations get denser or plainer to match — the facts taught stay the same — and newcomers start with a 13-concept Foundations track.
- **Read actively.** Tap a term for a short gloss (easier · ask more · read later). Select a passage (tap a sentence on a phone) for easier · deeper · ask · note; each passage keeps its own conversation with follow-ups, and a conversation can become a deeper lecture. "Dig into a lecture" as many levels down as you like: your trail stays on screen, goes back one step or straight to where you left the first lecture, and survives closing the app. History shows each course with the lectures you dug into as a tree.
- **Skip what you don't need.** Mark a concept "not needed" to drop it from recommendations (undo any time).
- **Practice while reading.** "Try it yourself" exercises ask for your answer before showing the solution, with a one-line tutor comment. Some lectures add a lab: one read-only command to run in your own terminal (`lsof`, `dig`, `curl -I` …); paste the output and the tutor reads it with you.
- **Check and review.** After a lecture, answer a few short questions; a tutor narrows the question instead of giving the answer. Say how sure you are before answering — a confident wrong answer is called out as a misconception. Each learning objective builds a mastery level, and spaced reviews (1, 7, 30 days by default, adjusted per objective) bring it back.
- **Weekly synthesis.** Once you have checked a few concepts, a weekly problem mixes 3–4 of them in one realistic scene.
- **Lectures that improve.** Where you got stuck (missed exercises, labs, questions) shows up as "Things to fix", and remaking the lecture uses it.
- **Reviewed lectures.** Every lecture passes a factual review before it is published; generation shows only the writing → review → fix stages.
- **Knowledge map.** 245 concepts — a Foundations track plus 9 areas (data structures, computer architecture, OS, network/web, databases, distributed systems, infra/ops, security/design, AI/LLMs) with your progress and goals.
- **Study requests.** Write down a topic; Punisher finds the concept and prepares its lecture in advance.
- **Your prompts.** Every instruction block (outline → lecture → review → gloss → Q&A → explain) can be viewed and edited, with preview and history.
- **English or Korean.** Settings → Learning → "언어 / Language" switches the UI and the language of new lectures, questions and tutor replies (existing lectures keep theirs). The first start follows the OS language (`LANG`, or the macOS system language): Korean if it is Korean, English otherwise. `PUNISHER_LOCALE=en punisher` sets it explicitly.
- **Local only.** One binary serves the web UI on `127.0.0.1`, stores everything in one SQLite file, and calls the AI CLI you are already logged in to (`claude`, `codex` or `agy`). No server, Docker, database, API key or account.

## Requirements

- macOS (Apple Silicon or Intel) or Linux (amd64 / arm64)
- **One** AI coding CLI installed and logged in — any of these. Punisher picks the installed one on first start (Claude Code → Codex → Antigravity); change it in Settings → AI connection, or start with `PUNISHER_AI_PROVIDER=codex punisher`.

  **[Claude Code](https://docs.claude.com/en/docs/claude-code).** With the install script, download it and read it before running it:
  ```sh
  curl -fsSL https://claude.ai/install.sh -o claude-install.sh
  less claude-install.sh      # read what it does
  bash claude-install.sh
  claude                      # run once, log in, then /exit
  ```
  `claude auth status` should report `"loggedIn": true`. Usage counts against your Claude subscription.

  **[Codex](https://developers.openai.com/codex).** `npm install -g @openai/codex`, then `codex login`; `codex login status` should say you are logged in. Codex sends a long built-in prompt with every call, so the same work uses more of your quota.

  **[Antigravity CLI](https://antigravity.google/docs/cli/headless)** (`agy`, Gemini). Install it and run `agy` once in a terminal to sign in. (Since June 2026, Gemini subscriptions use the Antigravity CLI instead of the Gemini CLI.)

## Install

1. Unzip `punisher-<version>-macos-universal.zip` (Linux: `tar xzf punisher-<version>-linux-amd64.tar.gz`, or `-arm64`).
2. In a terminal, from the unzipped folder:
   ```sh
   sh install.sh      # copies punisher to ~/bin and adds ~/bin to PATH
   ```
   Or by hand:
   ```sh
   mkdir -p ~/bin && cp punisher ~/bin/ && chmod +x ~/bin/punisher
   xattr -d com.apple.quarantine ~/bin/punisher   # unsigned binary: skip the Gatekeeper prompt
   ```

## Run

```sh
punisher                 # opens http://127.0.0.1:4710 (or a free port)
punisher --no-browser    # don't open the browser
punisher --port 4800     # pick a port
punisher --version
```

Stop it with `Ctrl+C`. Running it again while it is up just reopens the page.

Data lives in one SQLite file: `~/Library/Application Support/Punisher/punisher.db` on macOS, `~/.local/share/punisher/punisher.db` on Linux (`$XDG_DATA_HOME` is honored). Upgrades migrate it automatically; see [CHANGELOG.md](CHANGELOG.md).

```sh
punisher export                 # punisher-backup-YYYYMMDD.zip (fine while the app runs; also Settings → Export data)
punisher import backup.zip      # app must be stopped; the current folder is kept as <folder>.bak-<time>
```

An export contains everything you typed, including pasted lab outputs.

## Phone access

`punisher phone on` publishes the app to your own devices with Tailscale Serve and keeps it running with a LaunchAgent (Linux: a `systemd --user` service — run `loginctl enable-linger $USER` once to keep it up while logged out, and `sudo tailscale set --operator=$USER` if Tailscale refuses); `punisher phone off` undoes it. The app stays bound to 127.0.0.1, Funnel is never used, and a Mac that is asleep cannot be reached. See [section 8 of the Korean guide](README.ko.md#8-폰에서-보기).

## Build from source

```sh
make build     # web UI (Vite + React) embedded into a universal macOS binary: dist/punisher
make test      # go vet + go test + typecheck + lint + vitest
make linux     # dist/punisher-linux-{amd64,arm64}
make release VERSION=v0.8.0   # macOS zip + Linux tar.gz in dist/release/
```

Go (see `go.mod`) and Node 22. See [CONTRIBUTING.md](CONTRIBUTING.md) for the curriculum format and how to send changes, and [SECURITY.md](SECURITY.md) to report a vulnerability. SQLite is pure Go (modernc.org/sqlite), so no CGO.
Logo and banner PNGs are generated from `assets/*.svg` with `scripts/generate-brand-assets.sh` (rsvg-convert).
Punisher is ported from a private monorepo; see [NOTICE](NOTICE) and [docs/SYNC.md](docs/SYNC.md).

## Part of the forgen family

Punisher is a companion to [forgen](https://github.com/forgen-team/forgen), which makes Claude fit the way you work.
It shares the forgen flame and orange accent with its sibling Handoff, a local workflow agent you drive from your phone.

## License

MIT © 2026 jang-ujin
