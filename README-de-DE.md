Cyclotopus Deck — Local-First Terminal & Web PTY für KI-Agenten

Local-first Go-Cockpit (tmux + Web PTY) zur Verwaltung von KI-Agenten mit optionaler Offline-Spracheingabe — keine Cloud erforderlich.

[English](README.md) | [Português (BR)](README-pt-BR.md) | [Español](README-es-ES.md) | [Français](README-fr-FR.md) | [Deutsch](README-de-DE.md) | [Italiano](README-it-IT.md)

---

## Direkt im Terminal installieren und starten (ohne Go)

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



## Was heute funktioniert
- **Lokales Web-Cockpit (`go run ./cmd/agentd`):** öffnet automatisch unter `http://127.0.0.1:7777` mit 100% lokalen Assets (`web/vendor/`).
- **Dashboard (Home):** Katalog mit 16 Adaptern, Schnellsuche, Sitzungsverlauf mit **Fortsetzen** und **Repository / Ordner**-Modal (Finder oder `git clone`).
- **Aktiver Monitor:** mehrere `xterm.js`-Terminals nebeneinander (1 oder 2 Spalten, vertikale Größenänderung, Drag-and-Drop) und atomare Freigabe.
- **Maestro:** Befehlsleiste (`@all` oder `@<agent>`) per Text oder Sprache.
- **Offline-Spracheingabe (Parakeet Ultra `v3`):** Download bei Bedarf (~706 MB) und lokale Transkription über `sherpa-onnx`.
- **CLI / TUI (`go run ./cmd/agentctl`):** `scan`, `sessions`, `start`, `attach`, `kill` über `tmux`.

## Schnellstart
```bash
go run ./cmd/agentd
```
