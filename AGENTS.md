# AGENTS.md — Instruções para Agentes de Código

## O que é o Cyclotopus Deck

Cyclotopus é o ciclope-polvo: **um olho, muitos braços**. Um cockpit local-first em Go que abre no navegador e mostra, lado a lado, todos os agentes de IA que o usuário tem instalados na máquina — de provedores e CLIs diferentes (Antigravity, OpenCode, Codex, Copilot, Claude Code e os demais adapters), não papéis diferentes dentro de um único CLI.

O objetivo é orquestrar esses agentes de verdade:

- **Ver todos ao mesmo tempo:** catálogo dos agentes instalados e sessões de terminal reais (PTY) lado a lado, várias sessões do mesmo agente ou de agentes diferentes.
- **Passar a tarefa de um agente para outro** dentro da mesma pasta de trabalho, usando o que cada provedor faz melhor.
- **Comandar por voz uma única vez** e compartilhar o comando entre vários agentes, sem digitar textos longos em cada terminal.

> O projeto é totalmente open source e feito para a comunidade. Não há SSH, Mosh ou Zellij no produto: é um cockpit local, numa tela só, em vez de várias abas de terminal espalhadas.

## Direção do produto

- **Projeto aberto, agentes trabalhando em multicamadas:** abrir a pasta de um projeto e deixar vários agentes entregando em camadas, cada um com uma **skill pré-definida** (engenheiro de software, tester/QA, CTO com visão de negócio, revisor, segurança, documentação). O usuário escolhe **qual agente** roda **qual skill** dentro da pasta do projeto — a skill é o papel, o agente é o provedor, e os dois são independentes.
- **Chat limpo ao lado dos terminais:** conversar com um agente em texto puro (saída headless, sem o logo, a barra e o ruído visual do CLI) enquanto os outros seguem trabalhando nos terminais.
- **Futuro (não implementar sem pedido):** medição de consumo de tokens e custo em reais por agente/sessão, e conexão direta com APIs como OpenRouter para alguns agentes.

## Regras Inegociáveis

1. **Local-first:** nenhum código-fonte, PTY ou API key sai da máquina do usuário. Assets 100% locais e embutidos no binário (`web/vendor/`, `web/assets/`), zero CDN externa, zero telemetria.
2. **Multi-provedor, não multi-papel:** cada braço é um agente real de um provedor/CLI diferente, declarado em `adapters/*.toml`. Não transforme o produto num orquestrador de papéis (CTO, dev, QA) dentro de um único CLI.
3. **Sem TypeScript no Web:** JavaScript vanilla em `web/index.html`; no Go, pacotes pequenos e sem dependências pesadas desnecessárias.
4. **Aprovação segura no PTY:** nunca injete input numa sessão `waiting_approval` sem validar `approval_id`, `TTL` e `prompt_hash` (bloqueio `409 Conflict`).
5. **Sem over-engineering:** implemente apenas o que foi pedido na tarefa atual.
6. **Changelog e SemVer:** toda alteração atualiza o `CHANGELOG.md` no mesmo update, seguindo [Semantic Versioning](https://semver.org/) e [Keep a Changelog](https://keepachangelog.com/) (seções `Adicionado`, `Alterado`, `Corrigido`, `Removido`, `Segurança`).
7. **Convenções Go:** erros tratados explicitamente; `go build ./...`, `go vet ./...` e `go test ./...` antes de encerrar qualquer tarefa.

## Estrutura

- `cmd/agentd/` — binário principal (`cyclotopus-deck`): servidor HTTP/SSE local em `127.0.0.1:7777`, abre o navegador (flag `-no-open` desliga)
- `cmd/agentctl/` — CLI/TUI de terminal (Bubble Tea / Lip Gloss): `scan`, `sessions`, `start`, `attach`, `kill`
- `internal/api/` — API local, sessões PTY, Maestro, histórico, voz
- `internal/adapter/` — schema, loader e detector dos adapters TOML
- `internal/approval/` — aprovação atômica (hash, TTL, resolver)
- `internal/voice/` — ditado offline (Parakeet Ultra via `sherpa-onnx`)
- `internal/mux/`, `internal/tui/` — sessões tmux e dashboard de terminal
- `internal/transport/`, `internal/notify/` — código da direção antiga do projeto, não usado pelo produto atual
- `adapters/` — um `.toml` declarativo por agente (16 adapters)
- `web/` — UI embutida no binário via `embed.go` (6 idiomas de interface)

## Estado local (`~/.agent-room/`)

Histórico de sessões, histórico de voz/prompts, modelo Parakeet e repositórios clonados pela UI. Nada disso vai para o repositório, assim como binários compilados (`bin/`, `dist/`), licenças e `.env*`.

## Ao finalizar cada tarefa

- Rode `go build ./...`, `go vet ./...` e `go test ./...`.
- Atualize o `CHANGELOG.md` (regra 6).
- Liste os arquivos criados/alterados e o comando exato para testar manualmente.
