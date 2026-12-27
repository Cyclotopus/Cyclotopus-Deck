Cyclotopus Deck — Terminal Local-First y Web PTY para Agentes de IA

Cockpit local-first en Go (tmux + Web PTY) para gestionar agentes de IA con voz offline opcional — sin necesidad de nube.

[English](README.md) | [Português (BR)](README-pt-BR.md) | [Español](README-es-ES.md) | [Français](README-fr-FR.md) | [Deutsch](README-de-DE.md) | [Italiano](README-it-IT.md)

---

## Instalar y ejecutar directamente en la terminal (sin Go)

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



## Qué funciona hoy
- **Cockpit Web Local (`go run ./cmd/agentd`):** abre automáticamente en `http://127.0.0.1:7777` con assets 100% locales (`web/vendor/`).
- **Dashboard (Home):** catálogo de 16 adapters, búsqueda rápida, historial con **Retomar** y modal **Repositorio / Carpeta** (Finder o `git clone`).
- **Monitor Activo:** múltiples terminales `xterm.js` lado a lado (1 o 2 columnas automáticas, resize vertical, drag-and-drop), borde verde activo y aprobación atómica.
- **Maestro:** barra de comandos (`@all` o `@<agente>`) por texto o voz.
- **Dictado Offline (Parakeet Ultra `v3`):** descarga bajo demanda (~706 MB) y transcripción local vía `sherpa-onnx`.
- **CLI / TUI (`go run ./cmd/agentctl`):** `scan`, `sessions`, `start`, `attach`, `kill` sobre `tmux`.

## Cómo ejecutar
```bash
go run ./cmd/agentd
```
