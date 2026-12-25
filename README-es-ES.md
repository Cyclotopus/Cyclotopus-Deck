Cyclotopus Deck — Terminal Local-First y Web PTY para Agentes de IA

Cockpit local-first en Go (tmux + Web PTY) para gestionar agentes de IA con voz offline opcional — sin necesidad de nube.

[English](README.md) | [Português (BR)](README-pt-BR.md) | [Español](README-es-ES.md) | [Français](README-fr-FR.md) | [Deutsch](README-de-DE.md) | [Italiano](README-it-IT.md)

## Qué funciona hoy
- **Cockpit Web Local (`go run ./cmd/agentd`):** abre automáticamente en `http://127.0.0.1:7777` con assets 100% locales (`web/vendor/`).
- **Dashboard (Home):** catálogo de 16 adapters, búsqueda rápida, historial con **Retomar** y modal **Repositorio / Carpeta** (Finder o `git clone`).
- **Monitor Activo:** múltiples terminales `xterm.js` lado a lado (1 o 2 columnas automáticas, resize vertical, drag-and-drop), borde verde activo y aprobación atómica.
- **Maestro:** barra de comandos (`@all` o `@<agente>`) por texto o voz.
- **Dictado Offline (Parakeet Ultra `v3`):** descarga bajo demanda (~706 MB) y transcripción local vía `sherpa-onnx`.
- **CLI / TUI (`go run ./cmd/agentctl`):** `scan`, `sessions`, `start`, `attach`, `kill` sobre `tmux`.

## Cómo ejecutar

### Opción A: Binario Precompilado (macOS, Linux, Windows)
Descarga el binario para tu sistema desde [GitHub Releases](https://github.com/flavioconca/cyclotopus-deck/releases/latest):
- **macOS (Apple Silicon):** `cyclotopus-deck-darwin-arm64`
- **macOS (Intel):** `cyclotopus-deck-darwin-amd64`
- **Linux (x86_64 / ARM64):** `cyclotopus-deck-linux-amd64` / `cyclotopus-deck-linux-arm64`
- **Windows (x86_64):** `cyclotopus-deck-windows-amd64.exe`

```bash
chmod +x cyclotopus-deck-darwin-arm64   # macOS / Linux
./cyclotopus-deck-darwin-arm64
```

### Opción B: Desde el código fuente
```bash
go run ./cmd/agentd
```
