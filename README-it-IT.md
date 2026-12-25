Cyclotopus Deck — Terminale Local-First & Web PTY per Agenti IA

Cockpit local-first in Go (tmux + Web PTY) per gestire agenti IA con voce offline opzionale — senza bisogno di cloud.

[English](README.md) | [Português (BR)](README-pt-BR.md) | [Español](README-es-ES.md) | [Français](README-fr-FR.md) | [Deutsch](README-de-DE.md) | [Italiano](README-it-IT.md)

## Cosa funziona oggi
- **Cockpit Web Locale (`go run ./cmd/agentd`):** si apre automaticamente su `http://127.0.0.1:7777` con asset 100% locali (`web/vendor/`).
- **Dashboard (Home):** catalogo di 16 adapter, ricerca rapida, cronologia con **Riprendi** e modale **Repository / Cartella** (Finder o `git clone`).
- **Monitor Attivo:** terminali `xterm.js` affiancati (1 o 2 colonne auto, ridimensionamento verticale, drag-and-drop) e approvazione atomica.
- **Maestro:** barra di comando (`@all` o `@<agente>`) tramite testo o voce.
- **Dettatura Offline (Parakeet Ultra `v3`):** download su richiesta (~706 MB) e trascrizione locale tramite `sherpa-onnx`.
- **CLI / TUI (`go run ./cmd/agentctl`):** `scan`, `sessions`, `start`, `attach`, `kill` su `tmux`.

## Avvio rapido

### Opzione A: Binario Precompilato (macOS, Linux, Windows)
Scarica il binario per il tuo sistema da [GitHub Releases](https://github.com/flavioconca/cyclotopus-deck/releases/latest):
- **macOS (Apple Silicon):** `cyclotopus-deck-darwin-arm64`
- **macOS (Intel):** `cyclotopus-deck-darwin-amd64`
- **Linux (x86_64 / ARM64):** `cyclotopus-deck-linux-amd64` / `cyclotopus-deck-linux-arm64`
- **Windows (x86_64):** `cyclotopus-deck-windows-amd64.exe`

```bash
chmod +x cyclotopus-deck-darwin-arm64   # macOS / Linux
./cyclotopus-deck-darwin-arm64
```

### Opzione B: Da codice sorgente
```bash
go run ./cmd/agentd
```
