Cyclotopus Deck — Local-First Terminal & Web PTY für KI-Agenten

Local-first Go-Cockpit (tmux + Web PTY) zur Verwaltung von KI-Agenten mit optionaler Offline-Spracheingabe — keine Cloud erforderlich.

[English](README.md) | [Português (BR)](README-pt-BR.md) | [Español](README-es-ES.md) | [Français](README-fr-FR.md) | [Deutsch](README-de-DE.md) | [Italiano](README-it-IT.md)

## Was heute funktioniert
- **Lokales Web-Cockpit (`go run ./cmd/agentd`):** öffnet automatisch unter `http://127.0.0.1:7777` mit 100% lokalen Assets (`web/vendor/`).
- **Dashboard (Home):** Katalog mit 16 Adaptern, Schnellsuche, Sitzungsverlauf mit **Fortsetzen** und **Repository / Ordner**-Modal (Finder oder `git clone`).
- **Aktiver Monitor:** mehrere `xterm.js`-Terminals nebeneinander (1 oder 2 Spalten, vertikale Größenänderung, Drag-and-Drop) und atomare Freigabe.
- **Maestro:** Befehlsleiste (`@all` oder `@<agent>`) per Text oder Sprache.
- **Offline-Spracheingabe (Parakeet Ultra `v3`):** Download bei Bedarf (~706 MB) und lokale Transkription über `sherpa-onnx`.
- **CLI / TUI (`go run ./cmd/agentctl`):** `scan`, `sessions`, `start`, `attach`, `kill` über `tmux`.

## Schnellstart

### Option A: Vorkompiliertes Binary (macOS, Linux, Windows)
Lade das Binary für dein System unter [GitHub Releases](https://github.com/flavioconca/cyclotopus-deck/releases/latest) herunter:
- **macOS (Apple Silicon):** `cyclotopus-deck-darwin-arm64`
- **macOS (Intel):** `cyclotopus-deck-darwin-amd64`
- **Linux (x86_64 / ARM64):** `cyclotopus-deck-linux-amd64` / `cyclotopus-deck-linux-arm64`
- **Windows (x86_64):** `cyclotopus-deck-windows-amd64.exe`

```bash
chmod +x cyclotopus-deck-darwin-arm64   # macOS / Linux
./cyclotopus-deck-darwin-arm64
```

### Option B: Aus dem Quellcode
```bash
go run ./cmd/agentd
```
