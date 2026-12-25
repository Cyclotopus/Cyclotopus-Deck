Cyclotopus Deck — Terminal Local-First & Web PTY pour Agents IA

Cockpit local-first en Go (tmux + Web PTY) pour gérer des agents IA avec voix hors ligne optionnelle — sans cloud requis.

[English](README.md) | [Português (BR)](README-pt-BR.md) | [Español](README-es-ES.md) | [Français](README-fr-FR.md) | [Deutsch](README-de-DE.md) | [Italiano](README-it-IT.md)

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
