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
```bash
go run ./cmd/agentd
```
