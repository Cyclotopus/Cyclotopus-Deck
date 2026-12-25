# Cyclotopus Deck — Local-First Terminal & Web PTY for AI Agents

Local-first Go cockpit (tmux + Web PTY) to manage AI agents with optional offline voice—no cloud required.

[English](README.md) | [Português (BR)](README-pt-BR.md) | [Español](README-es-ES.md) | [Français](README-fr-FR.md) | [Deutsch](README-de-DE.md) | [Italiano](README-it-IT.md)

## What Works Today (`v0.3.2`)
- **Local Web Cockpit (`go run ./cmd/agentd` or pre-built binary):**
  - Opens automatically at `http://127.0.0.1:7777` with 100% local assets (`web/vendor/` and `web/assets/`, including **Prompt** and **PT Mono** fonts—no external CDN).
  - **6-Language UI (i18n):** English, Portuguese (BR), Spanish, French, German, and Italian.
  - **Dashboard (Home):** catalog of 16 adapters with individual agent logos, quick search, 2-column session history with **Resume**, and **Repository / Folder** modal (macOS Finder or GitHub `git clone`).
  - **Active Monitor:** multiple `xterm.js` terminals side by side (auto 1–2 columns, vertical resize, drag-and-drop), green focus border, centered **Dictate** button (`microphone.svg` / `microphone-slash.svg`), and `x-circle.svg` close button.
  - **Maestro:** centered `70px` command bar (`@all`, `@<agent>`, or `@<session_id>` when multiple instances of the same agent are active) to send text or voice orders simultaneously, with live red-pulsing recording and blinking-pencil transcribing states.
  - **Offline Voice Dictation (Parakeet Ultra `v3`):** on-demand download (~706 MB) with resumable `Range` support, 17 dictation languages, configurable shortcut (default `Alt + Space`), and local transcription via `sherpa-onnx` (automatically hiding Web Speech API on offline/Brave/Arc browsers).
  - **Voice & Prompt History:** view (Prompts Only or Prompts + Clean Responses), **Select All**, single/batch delete, and export to `.MD`, `.TXT`, and `.JSON`.
  - **Settings & Danger Zone:** agent PATH **Scan**, terminal font size, voice engine/language/shortcut, and GitHub-style typed confirmation modals (`Parakeet-Ultra-Model`, `clear all sessions`, `delete all voice history`).
- **CLI / TUI (`go run ./cmd/agentctl`):**
  - Subcommands `scan`, `sessions`, `start`, `attach`, `kill`, and Bubble Tea / Lip Gloss TUI over `tmux` (`ag-` prefix).
- **16 Adapters (`adapters/*.toml`):**
  - `claude-code`, `codex`, `opencode`, `cursor`, `kimi-code`, `qwen-code`, `antigravity` (`agy`), `grok-build`, `hermes`, `github-copilot`, `gemini-cli`, `aider`, `goose`, `cline`, `windsurf`, and `amazon-q`.

## Quick Start

### Option A: Pre-built Binary (macOS, Linux, Windows)
Download the binary for your OS from GitHub Releases (or build locally into `dist/`):
- **macOS (Apple Silicon):** `./cyclotopus-deck-darwin-arm64`
- **macOS (Intel):** `./cyclotopus-deck-darwin-amd64`
- **Linux (x86_64 / ARM64):** `./cyclotopus-deck-linux-amd64` / `./cyclotopus-deck-linux-arm64`
- **Windows (x86_64):** `cyclotopus-deck-windows-amd64.exe`

```bash
chmod +x cyclotopus-deck-darwin-arm64   # macOS / Linux
./cyclotopus-deck-darwin-arm64
```

### Option B: From Source
```bash
go run ./cmd/agentd
```

## Troubleshooting
- **Browser doesn't open automatically:** open `http://127.0.0.1:7777` manually (or pass `-no-open` to disable auto-open).
- **Voice dictation shows `network` error on Brave/Arc:** Brave and Arc strip Google's Web Speech API key. Cyclotopus Deck automatically hides Web Speech API on these browsers—use **Parakeet Ultra (Offline)** in **Settings**.
- **Parakeet transcription fails:** ensure `sherpa-onnx-offline` is in your `PATH`, or installed via `pipx install sherpa-onnx && pipx inject sherpa-onnx click`.
- **macOS Gatekeeper blocks unsigned binary:** run `xattr -d com.apple.quarantine ./cyclotopus-deck-darwin-arm64` before executing.

## Local Storage (`~/.agent-room/`)
- `~/.agent-room/history.json` — recent projects/agents for resuming sessions.
- `~/.agent-room/voice-history.json` — voice/prompt and response history.
- `~/.agent-room/models/parakeet-ultra/` — offline voice model (if downloaded).
- `~/.agent-room/repos/` — repositories cloned via the GitHub modal.

## In Development (see [TASKS.md](TASKS.md))
The `internal/transport` (SSH ProxyJump, Mosh, Eternal Terminal, fallback) and `internal/notify` (Webhook, Telegram, Discord, ntfy) packages already have implementations and unit tests, and will be wired into `agentd` and `agentctl connect` in a later phase (opt-in).

## Tests
```bash
go build ./...
go test -v ./...
```


### Icons

[Phospor Icons](https://phosphoricons.com/?q=write)
[Dashboard Icons](https://dashboardicons.com/) 

See [CHANGELOG.md](CHANGELOG.md) for version history.
