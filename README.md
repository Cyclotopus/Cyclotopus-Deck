# Cyclotopus Deck

**Local-first Go cockpit (Web PTY + tmux) to orchestrate multiple AI coding agents side-by-side with offline voice dictation—zero cloud telemetry, zero external CDNs.**

[English](README.md) | [Português (BR)](README-pt-BR.md) | [Español](README-es-ES.md) | [Français](README-fr-FR.md) | [Deutsch](README-de-DE.md) | [Italiano](README-it-IT.md)

---

## Compliance, plainly

Cyclotopus Deck drives the official CLIs you already installed and logged into, with your own subscriptions. It does not resell tokens, does not share or pool accounts, does not automate around provider limits, and never ships skip-permissions as a default: autonomous mode is explicit opt-in per flow. Your agents, your accounts, your machine.

## Install & Run Directly in Terminal (No Go Required)

### macOS (Apple Silicon)
```bash
curl -fsSL -o cyclotopus-deck https://github.com/Cyclotopus/Cyclotopus-Deck/releases/latest/download/cyclotopus-deck-darwin-arm64 && chmod +x cyclotopus-deck && sudo mv cyclotopus-deck /usr/local/bin/cyclotopus-deck && cyclotopus-deck
```

### macOS (Intel)
```bash
curl -fsSL -o cyclotopus-deck https://github.com/Cyclotopus/Cyclotopus-Deck/releases/latest/download/cyclotopus-deck-darwin-amd64 && chmod +x cyclotopus-deck && sudo mv cyclotopus-deck /usr/local/bin/cyclotopus-deck && cyclotopus-deck
```

### Linux (x86_64)
```bash
curl -fsSL -o cyclotopus-deck https://github.com/Cyclotopus/Cyclotopus-Deck/releases/latest/download/cyclotopus-deck-linux-amd64 && chmod +x cyclotopus-deck && sudo mv cyclotopus-deck /usr/local/bin/cyclotopus-deck && cyclotopus-deck
```

### Linux (ARM64)
```bash
curl -fsSL -o cyclotopus-deck https://github.com/Cyclotopus/Cyclotopus-Deck/releases/latest/download/cyclotopus-deck-linux-arm64 && chmod +x cyclotopus-deck && sudo mv cyclotopus-deck /usr/local/bin/cyclotopus-deck && cyclotopus-deck
```

### Windows (PowerShell)
```powershell
Invoke-WebRequest -Uri "https://github.com/Cyclotopus/Cyclotopus-Deck/releases/latest/download/cyclotopus-deck-windows-amd64.exe" -OutFile "cyclotopus-deck.exe"
.\cyclotopus-deck.exe
```

> After installing to `/usr/local/bin/cyclotopus-deck`, you can launch it from anywhere by typing `cyclotopus-deck` (or `cyclotopus-deck -no-open` to start without auto-opening the browser).

---

## Features (`v0.5.0`)

### 1. Dashboard (Home)
- **16-Agent Catalog:** Displays installed and unavailable agents with individual white SVG/PNG logos, `@<agent>` mention handles, and instant search filtering.
- **Session History (2-Column Grid):** Shows recent sessions with agent icon, repository name, directory path (`PT Mono`), **Resume** button, and per-item **Delete** menu.
- **Repository / Folder Modal:** Pick a local folder via macOS Finder or clone any GitHub repository directly into `~/.agent-room/repos/`.

### 2. Active Monitor
- **Real Side-by-Side Terminals:** Full `xterm.js` + `FitAddon` PTYs with 5,000-line scrollback, 64 KB raw buffer replay on reload, drag-and-drop card reordering, and vertical resize synced to the PTY.
- **Focus & Controls:** Green inset focus glow, centered **Dictate** button (`microphone.svg` when focused, `microphone-slash.svg` when unfocused), and `x-circle.svg` close button.
- **Atomic Approval:** Blocks raw PTY input (`409 Conflict`) while a session is `waiting_approval` until validated with `approval_id`, `prompt_hash`, and `TTL`.

### 3. Maestro Command Bar
- **Unified Dispatch:** Centered `70px` bar at the top of Active Monitor to send text or voice commands to `@all`, `@<agent>`, or individual sessions `@<agent> (<session_id>)` when multiple instances of the same agent are running.
- **Live Voice States:** Red-pulsing live button (`record.svg`) while recording and blinking white pencil (`pencil-line.svg`) while transcribing.

### 4. Offline Voice Dictation (Parakeet Ultra `v3`)
- **100% Local STT:** On-demand download (~706 MB) with resumable HTTP `Range` support and local transcription via `sherpa-onnx`.
- **17 Dictation Languages:** `pt-BR`, `pt-PT`, `en-US`, `en-GB`, `es-ES`, `fr-FR`, `de-DE`, `it-IT`, `nl-NL`, `pl-PL`, `ru-RU`, `tr-TR`, `ja-JP`, `ko-KR`, `zh-CN`, `ar-SA`, and `hi-IN`.
- **Smart Browser Detection:** Automatically hides Web Speech API when offline or on browsers without Google Speech keys (Brave, Arc), and hides voice buttons when no engine is ready.
- **Configurable Shortcut:** Default `Alt + Space` (`Option + Space` on macOS), customizable or clearable in Settings.

### 5. Voice & Prompt History
- **View Modes:** Switch between *Prompts Only* and *Prompts + Clean Responses* (captured via `xterm.js` idle-debounce).
- **Batch Actions:** **Select All**, individual copy/delete, and one-click export to **`.MD`**, **`.TXT`**, and **`.JSON`**.

### 6. Settings, i18n & Danger Zone
- **6 Interface Languages:** English, Português (BR), Español, Français, Deutsch, and Italiano.
- **PATH Scanner:** Re-scan installed agent CLIs on demand from Settings.
- **Danger Zone:** GitHub-style typed confirmation modals (`Parakeet-Ultra-Model`, `clear all sessions`, `delete all voice history`) with red focus glow.

---

## Supported Adapters (`adapters/*.toml`)

| Agent | Mention | Agent | Mention |
| :--- | :--- | :--- | :--- |
| Claude Code | `@claude-code` | OpenAI Codex | `@codex` |
| Antigravity | `@antigravity` | Gemini CLI | `@gemini-cli` |
| OpenCode | `@opencode` | Cursor | `@cursor` |
| Kimi Code | `@kimi-code` | Qwen Code | `@qwen-code` |
| Grok Build | `@grok-build` | Hermes | `@hermes` |
| GitHub Copilot | `@github-copilot` | Aider | `@aider` |
| Goose | `@goose` | Cline | `@cline` |
| Windsurf | `@windsurf` | Amazon Q | `@amazon-q` |

---

## CLI / TUI (`agentctl` — Terminal Only)
- `go run ./cmd/agentctl` — opens the interactive TUI directly in the terminal (terminal-only mode, separate from the Web Cockpit).

---

## Local Storage (`~/.agent-room/`)
- `~/.agent-room/history.json` — recent projects/agents for resuming sessions.
- `~/.agent-room/voice-history.json` — voice/prompt and response history.
- `~/.agent-room/models/parakeet-ultra/` — offline Parakeet Ultra `v3` model.
- `~/.agent-room/repos/` — repositories cloned via the GitHub modal.

---

## Development & Tests
- **Prerequisites:** Go 1.22+, `sherpa-onnx` (optional, for offline voice: `pipx install sherpa-onnx && pipx inject sherpa-onnx click`).

- **Clone & install Go dependencies:**
  ```bash
  git clone https://github.com/Cyclotopus/Cyclotopus-Deck.git && cd Cyclotopus-Deck && go mod download
  ```
- **Run the local Web Cockpit (`cmd/agentd`):**
  ```bash
  go run ./cmd/agentd
  ```
  - `-addr 127.0.0.1:7777` — sets the local HTTP listen address and port (default `127.0.0.1:7777`).
  - `-no-open` — starts the server without automatically opening a browser tab.
  - `-adapters adapters` — sets the path to the `.toml` adapters directory (uses embedded assets if omitted/missing).
  - `-web web` — sets the path to the web UI directory (uses embedded assets if omitted/missing).
- **Build all packages:** checks compilation across the entire Go module:
  ```bash
  go build ./...
  ```
- **Static analysis (`go vet`):** checks for suspicious constructs and common Go mistakes:
  ```bash
  go vet ./...
  ```
- **Run unit tests (`-v` prints each test case):**
  ```bash
  go test -v ./...
  ```

---

## Troubleshooting
- **Browser doesn't open automatically:** Open `http://127.0.0.1:7777` manually (or pass `-no-open` to disable auto-open).
- **macOS Gatekeeper blocks unsigned binary:** Run `xattr -d com.apple.quarantine /usr/local/bin/cyclotopus-deck`.
- **Voice dictation `network` error on Brave/Arc:** Brave and Arc strip Google's Web Speech API key. Cyclotopus Deck automatically hides Web Speech API on these browsers—download **Parakeet Ultra (Offline)** in **Settings**.
- **Parakeet transcription fails:** Ensure `sherpa-onnx-offline` is in your `PATH`, or installed via `pipx install sherpa-onnx && pipx inject sherpa-onnx click`.

---

## Credits & History
- Icons: [Phosphor Icons](https://phosphoricons.com/) & [Dashboard Icons](https://dashboardicons.com/)
- Release History: [CHANGELOG.md](CHANGELOG.md)

---

## Contributing
The easiest first contribution is a new agent adapter: one TOML file in `adapters/`, no Go required. See [CONTRIBUTING.md](CONTRIBUTING.md) for the 5-step guide, [ROADMAP.md](ROADMAP.md) for where the project is going, and [BENCHMARK.md](BENCHMARK.md) for an honest map of how this compares to Agent Teams, OpenBot, Paperclip and the multi-agent terminal category. Security reports go through [SECURITY.md](SECURITY.md), never a public issue.

## License
Cyclotopus Deck is open source under the [MIT License](LICENSE).
