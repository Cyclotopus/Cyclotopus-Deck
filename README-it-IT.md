Cyclotopus Deck — Terminale Local-First & Web PTY per Agenti IA

Cockpit local-first in Go (tmux + Web PTY) per gestire agenti IA con voce offline opzionale — senza bisogno di cloud.

[English](README.md) | [Português (BR)](README-pt-BR.md) | [Español](README-es-ES.md) | [Français](README-fr-FR.md) | [Deutsch](README-de-DE.md) | [Italiano](README-it-IT.md)

---

## Installare ed eseguire direttamente nel terminale (senza Go)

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



## Cosa funziona oggi
- **Cockpit Web Locale (`go run ./cmd/agentd`):** si apre automaticamente su `http://127.0.0.1:7777` con asset 100% locali (`web/vendor/`).
- **Dashboard (Home):** catalogo di 16 adapter, ricerca rapida, cronologia con **Riprendi** e modale **Repository / Cartella** (Finder o `git clone`).
- **Monitor Attivo:** terminali `xterm.js` affiancati (1 o 2 colonne auto, ridimensionamento verticale, drag-and-drop) e approvazione atomica.
- **Maestro:** barra di comando (`@all` o `@<agente>`) tramite testo o voce.
- **Dettatura Offline (Parakeet Ultra `v3`):** download su richiesta (~706 MB) e trascrizione locale tramite `sherpa-onnx`.
- **CLI / TUI (`go run ./cmd/agentctl`):** `scan`, `sessions`, `start`, `attach`, `kill` su `tmux`.

## Avvio rapido
```bash
go run ./cmd/agentd
```
