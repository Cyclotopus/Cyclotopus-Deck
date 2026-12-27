Cyclotopus Deck — Terminal Local-First & Web PTY para Agentes de IA

Cockpit local-first em Go (tmux + Web PTY) para gerenciar agentes de IA com voz offline opcional — sem precisar de nuvem.

[English](README.md) | [Português (BR)](README-pt-BR.md) | [Español](README-es-ES.md) | [Français](README-fr-FR.md) | [Deutsch](README-de-DE.md) | [Italiano](README-it-IT.md)

---

## Instalar e rodar direto no terminal (sem Go)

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



## O que funciona hoje
- **Cockpit Web Local (`go run ./cmd/agentd`):**
  - Abre automaticamente em `http://127.0.0.1:7777` com assets 100% locais (`web/vendor/`).
  - **Dashboard (Home):** catálogo dos 16 adapters (Instalados vs. Não encontrados), busca rápida, histórico de sessões com **Retomar**, e modal **Repositório / Pasta** (Finder do macOS ou `git clone` do GitHub).
  - **Monitor Ativo:** múltiplos terminais `xterm.js` lado a lado (1 ou 2 colunas automáticas, resize vertical, drag-and-drop), borda verde no card ativo e aprovação atômica (`approval_id` + `prompt_hash` + `TTL`).
  - **Maestro:** barra de comando unificada (`@all` ou `@<agente>`) para enviar ordens por texto ou voz para um ou vários agentes simultaneamente.
  - **Ditado por Voz Offline (Parakeet Ultra `v3`):** download sob demanda (~706 MB) com retomada automática, modal com blur, remoção em Configurações e transcrição local via `sherpa-onnx` (com fallback para Web Speech API).
  - **Histórico de Voz e Pedidos:** visualização (Somente Pedidos ou Pedidos + Respostas limpas), exclusão individual/em lote e exportação em `.MD`, `.TXT` e `.JSON`.
- **CLI / TUI (`go run ./cmd/agentctl`):**
  - Subcomandos `scan`, `sessions`, `start`, `attach`, `kill` e TUI em Bubble Tea / Lip Gloss sobre `tmux` (prefixo `ag-`).
- **16 Adapters (`adapters/*.toml`):**
  - `claude-code`, `codex`, `opencode`, `cursor`, `kimi-code`, `qwen-code`, `antigravity` (`agy`), `grok-build`, `hermes`, `github-copilot`, `gemini-cli`, `aider`, `goose`, `cline`, `windsurf` e `amazon-q`.

## Pré-requisitos (Desenvolvimento)
- Go 1.22+
- `tmux` (opcional, apenas para CLI `agentctl`: `brew install tmux`)
- `sherpa-onnx` (opcional, para voz offline no Mac de dev: `pipx install sherpa-onnx && pipx inject sherpa-onnx click`)

## Como rodar
```bash
go run ./cmd/agentd
```

## Armazenamento local (`~/.agent-room/`)
- `~/.agent-room/history.json` — projetos e agentes recentes para retomar sessões.
- `~/.agent-room/voice-history.json` — histórico de pedidos e respostas.
- `~/.agent-room/models/parakeet-ultra/` — modelo de voz offline (se baixado).
- `~/.agent-room/repos/` — repositórios clonados pelo modal do GitHub.

## Em desenvolvimento (ver [TASKS.md](TASKS.md))
Os pacotes `internal/transport` (SSH ProxyJump, Mosh, Eternal Terminal, fallback) e `internal/notify` (Webhook, Telegram, Discord, ntfy) já possuem implementação e testes unitários, e serão integrados ao `agentd` e `agentctl connect` em uma fase posterior (opt-in).

## Testes
```bash
go build ./...
go test -v ./...
```
