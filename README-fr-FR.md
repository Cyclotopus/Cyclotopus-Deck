Cyclotopus Deck — Terminal Local-First & Web PTY pour Agents IA

Cockpit local-first en Go (tmux + Web PTY) pour gérer des agents IA avec voix hors ligne optionnelle — sans cloud requis.

[English](README.md) | [Português (BR)](README-pt-BR.md) | [Español](README-es-ES.md) | [Français](README-fr-FR.md) | [Deutsch](README-de-DE.md) | [Italiano](README-it-IT.md)

---

## Installer et lancer directement dans le terminal (sans Go)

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



## Fonctionnalités actuelles
- **Cockpit Web Local (`go run ./cmd/agentd`) :** s'ouvre automatiquement sur `http://127.0.0.1:7777` avec des assets 100% locaux (`web/vendor/`).
- **Dashboard (Home) :** catalogue de 16 adapters, recherche rapide, historique avec **Reprendre** et modal **Dépôt / Dossier** (Finder ou `git clone`).
- **Moniteur Actif :** terminaux `xterm.js` côte à côte (1 ou 2 colonnes auto, redimensionnement vertical, glisser-déposer) et approbation atomique.
- **Maestro :** barre de commande (`@all` ou `@<agent>`) par texte ou voix.
- **Dictée Hors Ligne (Parakeet Ultra `v3`) :** téléchargement à la demande (~706 Mo) et transcription locale via `sherpa-onnx`.
- **CLI / TUI (`go run ./cmd/agentctl`) :** `scan`, `sessions`, `start`, `attach`, `kill` sur `tmux`.

## Démarrage rapide
```bash
go run ./cmd/agentd
```
