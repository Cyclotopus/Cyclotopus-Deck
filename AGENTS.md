# AGENTS.md — Instruções para Agentes de Código

## Visão Rápida
Cockpit local-first e open source em Go para orquestrar sessões de agentes de IA sobre SSH, Mosh/ET e tmux/Zellij, com detecção de estado e aprovação atômica.

## Regras Inegociáveis
1. **Local-first:** nenhum código-fonte, PTY ou API key sai da máquina do usuário.
2. **Sem over-engineering:** implemente **apenas** a fase solicitada no prompt atual. Não crie arquivos da Fase 3 quando estiver na Fase 1.
3. **Sem TypeScript no Web:** use JavaScript vanilla onde couber; no Go, mantenha pacotes pequenos e sem dependências pesadas desnecessárias.
4. **Aprovação segura:** nunca injete input no PTY sem validar `approval_id`, `TTL` e `prompt_hash`.
5. **Convenções Go:** use `go test ./...` antes de encerrar qualquer tarefa. Mantenha erros tratados explicitamente.
6. **Changelog e SemVer:** toda alteração no projeto deve atualizar o `CHANGELOG.md` no mesmo update, seguindo [Semantic Versioning](https://semver.org/) (`MAJOR.MINOR.PATCH`) e o padrão [Keep a Changelog](https://keepachangelog.com/) (seções `Adicionado`, `Alterado`, `Corrigido`, `Removido`, `Segurança`).

## Estrutura
- `cmd/agentd/` — daemon local
- `cmd/agentctl/` — CLI/TUI (Bubble Tea / Lip Gloss)
- `internal/` — `adapter`, `transport`, `mux`, `approval`, `notify`, `api`, `tui`, `voice`
- `adapters/` — arquivos `.toml` declarativos

## Ao finalizar cada tarefa
- Rode `go build ./...` e `go test ./...`.
- Atualize o `CHANGELOG.md` seguindo SemVer + Changelog (ver Regra 6).
- Liste os arquivos criados/alterados e o comando exato para eu testar manualmente.