# Cyclotopus Deck
## Local-First Terminal & Web PTY for AI Agents

Local-first Go cockpit (tmux + Web PTY) to manage AI agents with optional offline voice—no cloud required.

[English](README.md) | [Português (BR)](README-pt-BR.md) | [Español](README-es-ES.md) | [Français](README-fr-FR.md) | [Deutsch](README-de-DE.md) | [Italiano](README-it-IT.md)

## What Works Today
- **Local Web Cockpit (`go run ./cmd/agentd`):**
  - Opens automatically at `http://127.0.0.1:7777` with 100% local assets (`web/vendor/`).
  - **Dashboard (Home):** catalog of 16 adapters (Installed vs. Not Found), quick search, session history with **Resume**, and **Repository / Folder** modal (macOS Finder or GitHub `git clone`).
  - **Active Monitor:** multiple `xterm.js` terminals side by side (1 or 2 auto columns, vertical resize, drag-and-drop), green focus border, and atomic approval (`approval_id` + `prompt_hash` + `TTL`).
  - **Maestro:** unified command bar (`@all` or `@<agent>`) to send text or voice orders to one or more agents simultaneously.
  - **Offline Voice Dictation (Parakeet Ultra `v3`):** on-demand download (~706 MB) with resumable `Range` support, blur modal, uninstall option, and local transcription via `sherpa-onnx` (with Web Speech API fallback).
  - **Voice & Prompt History:** view (Prompts Only or Prompts + Clean Responses), single/batch delete, and export to `.MD`, `.TXT`, and `.JSON`.
- **CLI / TUI (`go run ./cmd/agentctl`):**
  - Subcommands `scan`, `sessions`, `start`, `attach`, `kill`, and Bubble Tea / Lip Gloss TUI over `tmux` (`ag-` prefix).
- **16 Adapters (`adapters/*.toml`):**
  - `claude-code`, `codex`, `opencode`, `cursor`, `kimi-code`, `qwen-code`, `antigravity` (`agy`), `grok-build`, `hermes`, `github-copilot`, `gemini-cli`, `aider`, `goose`, `cline`, `windsurf`, and `amazon-q`.

## Prerequisites (Development)
- Go 1.22+
- `tmux` (optional, for CLI `agentctl` only: `brew install tmux`)
- `sherpa-onnx` (optional, for offline voice on dev Mac: `pipx install sherpa-onnx && pipx inject sherpa-onnx click`)

## Quick Start
```bash
go run ./cmd/agentd
```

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
