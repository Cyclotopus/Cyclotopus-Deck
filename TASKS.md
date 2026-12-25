# TASKS.md — Roteiro de Execução por Fases (Antigravity)

> **Como usar:** execute **uma fase por vez** (de preferência abrindo uma nova conversa/tarefa no Antigravity a cada fase). Só marque os checkboxes e avance depois que `go test ./...` passar e você validar manualmente.

---

## Fase 1 — Core Go (Daemon, Adapters TOML & Multiplexador `tmux`)

### Checklist
- [ ] `go.mod` inicializado e estrutura mínima criada (`cmd/agentd`, `cmd/agentctl`, `internal/adapter`, `internal/mux`, `adapters/`).
- [ ] `internal/adapter/schema.go`, `loader.go` e `detector.go` implementados e compatíveis com o schema TOML da seção 5 do `PRD.md`.
- [ ] 3 adapters iniciais criados em `adapters/`: `claude-code.toml`, `codex.toml` e `opencode.toml`.
- [ ] `internal/mux/tmux.go` com criação (`ag-{repo}-{agent}`), listagem e attach de sessões.
- [ ] Subcomandos `agentctl scan` e `agentctl sessions` funcionando.
- [ ] Testes unitários do loader TOML e detector passando (`go test ./...`).

### Prompt para colar no Antigravity
> Leia `AGENTS.md` e as seções 4 e 5 de `PRD.md`.
>
> Vamos executar **apenas a Fase 1 (Core Go)**. Não implemente SSH/Mosh fallback, Stripe, Next.js, Supabase, PWA nem licença Ed25519 ainda.
>
> Entregáveis desta fase:
> 1. Inicialize `go.mod` e a estrutura mínima para `cmd/agentd`, `cmd/agentctl`, `internal/adapter` e `internal/mux`.
> 2. Crie `internal/adapter/schema.go`, `loader.go` e `detector.go` compatíveis com o schema TOML da seção 5 do `PRD.md`.
> 3. Crie 3 adapters reais em `adapters/`: `claude-code.toml`, `codex.toml` e `opencode.toml`.
> 4. Implemente `internal/mux/tmux.go` com funções para criar sessão (`ag-{repo}-{agent}`), listar sessões vivas com prefixo `ag-` e fazer attach.
> 5. No `cmd/agentctl`, adicione dois subcomandos: `scan` (lista quais agentes dos adapters estão instalados no `PATH`) e `sessions` (lista sessões `tmux` com prefixo `ag-`).
> 6. Escreva testes unitários para o loader TOML e para a lógica de detecção.
>
> Pare ao final da Fase 1, rode `go build ./...` e `go test ./...`, e me mostre os comandos exatos para testar localmente.

---

## Fase 2 — Resiliência de Rede, Aprovação Atômica & Alertas BYO

### Checklist
- [ ] `internal/transport/` implementado: leitura de `~/.ssh/config` (`ProxyJump`), probe UDP (60000–61000) e fallback automático `mosh+tmux` → `et+tmux` → `ssh+tmux`.
- [ ] `internal/approval/` implementado: `watcher.go` (tail do pane `tmux` com debounce), `hash.go` (SHA-256 do prompt + TTL) e `resolver.go` (rejeita com `409 Conflict` se prompt mudou/expirou).
- [ ] `internal/notify/` implementado: `webhook.go`, `telegram.go`, `discord.go` e `ntfy.go` (BYO — zero servidor central).
- [ ] API local do `agentd` em `internal/api/` com `GET /v1/sessions`, `POST /v1/sessions/{id}/attach-hint`, `POST /v1/approvals/{approval_id}/resolve` e `GET /v1/events` (SSE).
- [ ] Testes unitários cobrindo fallback chain, geração/validação de hash e conflito `409` na aprovação.

### Prompt para colar no Antigravity
> Leia `AGENTS.md` e as seções 3, 4 e 6 de `PRD.md`.
>
> A Fase 1 já está concluída. Vamos executar **apenas a Fase 2 (Resiliência, Aprovação Atômica e Alertas BYO)**. Não implemente Next.js, Supabase, Stripe, PWA nem licença Ed25519 ainda.
>
> Entregáveis desta fase:
> 1. Implemente `internal/transport/` (`ssh_config.go`, `probe.go`, `mosh.go`, `et.go`, `fallback.go`) lendo `~/.ssh/config`, suportando `ProxyJump`, testando conectividade UDP (60000–61000) com timeout e executando a cadeia de fallback `mosh+tmux` → `et+tmux` → `ssh+tmux`.
> 2. Implemente `internal/approval/` (`watcher.go`, `hash.go`, `resolver.go`) com debounce, TTL configurável por adapter, cálculo SHA-256 do bloco de prompt atual e proteção contra dupla aprovação/tecla fantasma (`409 Conflict`).
> 3. Implemente `internal/notify/` (`webhook.go`, `telegram.go`, `discord.go`, `ntfy.go`) para alertas BYO com redaction básica de tokens/segredos óbvios.
> 4. Exponha em `internal/api/` e conecte no `cmd/agentd` os endpoints: `GET /v1/sessions`, `POST /v1/sessions/{id}/attach-hint`, `POST /v1/approvals/{approval_id}/resolve` e `GET /v1/events` (SSE).
> 5. Escreva testes unitários para a cadeia de fallback, cálculo de hash/TTL e resolução de conflito de aprovação.
>
> Pare ao final da Fase 2, rode `go build ./...` e `go test ./...`, e me mostre como testar os endpoints com `curl`.

---

## Fase 3 — Licenciamento Offline (`Ed25519`) & Micro SaaS (Next.js + Supabase + Stripe)

> **Dica:** mantenha o Micro SaaS em um **repositório separado** do projeto Go para não misturar dependências.

### Checklist
- [ ] Parte Go: `internal/license/` (`verify.go`, `pubkey.go`, `buildinfo.go`) validando assinatura `Ed25519` e `build_date <= updates_until` offline.
- [ ] `Makefile` / `scripts/build.sh` injetando `version` e `BuildDate` via `-ldflags`.
- [ ] Parte Web (repo separado): SQL das tabelas `profiles`, `licenses` e `webhook_events` com RLS aplicado no Supabase.
- [ ] Auth Magic Link / Google no Supabase capturando o lead e iniciando o trial de 30 dias (`trial_ends_at`).
- [ ] Route Handler `POST /api/webhooks/stripe` com validação de assinatura Stripe, idempotência via `webhook_events` e assinatura `Ed25519`.
- [ ] Página do portal do usuário para visualizar e baixar o arquivo `.lic`.

### Prompt para colar no Antigravity — Parte A (Repo Go)
> Leia `AGENTS.md` e a seção 8 de `PRD.md`.
>
> Vamos executar **apenas a Parte A da Fase 3 (Validação Offline Ed25519 no Go)**.
>
> Entregáveis:
> 1. Implemente `internal/license/` (`verify.go`, `pubkey.go`, `buildinfo.go`) para ler `~/.config/agent-room/license.lic` no formato `base64url(payload).base64url(signature)`.
> 2. Valide a assinatura com `crypto/ed25519` usando a chave pública embutida e compare `BuildDate` (injetada via `-ldflags`) com `updates_until`.
> 3. Trate os 3 estados no `agentctl`: `Pro/Team válido`, `Build fora do período de updates` (aviso amigável sem travar versão antiga) e `Sem licença` (trial/free).
> 4. Crie `Makefile` e `scripts/build.sh` injetando `version` e `BuildDate` (`YYYY-MM-DD`).
> 5. Escreva testes unitários com um par de chaves Ed25519 gerado em memória (licença válida, adulterada, expirada para o build).
>
> Rode `go test ./...` e finalize.

### Prompt para colar no Antigravity — Parte B (Repo Next.js separado)
> Use JavaScript vanilla (sem TypeScript) neste projeto Next.js com Supabase e Stripe. Consulte as seções 7 e 8 do `PRD.md`.
>
> Entregáveis:
> 1. Gere o arquivo SQL de migration para Supabase com as tabelas `profiles`, `licenses` e `webhook_events` e suas policies de RLS.
> 2. Implemente o Route Handler `app/api/webhooks/stripe/route.js` validando `stripe-signature`, checando idempotência em `webhook_events`, gerando o payload canônico da licença, assinando com `ED25519_PRIVATE_KEY` e salvando `signed_token` em `licenses`.
> 3. Crie uma página simples de portal (`/dashboard`) onde o usuário autenticado no Supabase vê o status do trial/licença e baixa o arquivo `license.lic`.
> 4. Liste todas as variáveis de ambiente necessárias em `.env.example`.

---

## Fase 4 — Mobile MVP (Web/PWA leve em `web/`)

### Checklist
- [ ] Frontend PWA leve (HTML/CSS/JS vanilla, sem TypeScript) consumindo `GET /v1/sessions` e `GET /v1/events` (SSE) do `agentd`.
- [ ] Tela de **Inbox de Aprovações** mobile-first com visualização compacta de diff e botões `Aprovar` / `Rejeitar` enviando `expected_hash`.
- [ ] Tratamento amigável para `409 Conflict` (exibe aviso de que o prompt mudou/já foi resolvido no desktop).
- [ ] Manifesto PWA (`manifest.json`) pronto para adicionar à tela inicial no iOS/Android (uso via LAN/VPN como Tailscale ou WireGuard).

### Prompt para colar no Antigravity
> Leia `AGENTS.md` e a seção 6 de `PRD.md`.
>
> Vamos executar **apenas a Fase 4 (Mobile MVP via Web/PWA)**. Use HTML, CSS e JavaScript vanilla (sem TypeScript e sem frameworks pesados).
>
> Entregáveis:
> 1. Crie em `web/` um PWA leve com `index.html`, `app.js`, `styles.css` e `manifest.json`.
> 2. Conecte na API local do `agentd` (`GET /v1/sessions`, `GET /v1/events` via SSE e `POST /v1/approvals/{id}/resolve`).
> 3. Exiba cards agrupados por projeto/agente com badges de estado (`running`, `needs_approval`, `errored`, `idle`) e transporte ativo (`mosh`, `et`, `ssh`).
> 4. Para pedidos em `needs_approval`, mostre o diff/prompt compacto com botões de aprovação enviando `expected_hash` e tratando `409 Conflict` claramente.
> 5. Opcional: sirva a pasta `web/` no `agentd` apenas quando flag `--enable-web` estiver ativa (bind default em `127.0.0.1`).
>
> Ao final, me diga como testar abrindo no navegador local e em um celular na mesma rede/VPN.

---

## Fase 5 — Lançamento, Empacotamento & Growth (GitHub / Product Hunt)

### Checklist
- [ ] `README.md` claro com pitch de 1 linha, selo *local-first / privacy-first*, instruções de instalação e link para o portal de adapters.
- [ ] Script de instalação enxuto (`scripts/install.sh`) e guia para `brew install`.
- [ ] Guia `CONTRIBUTING_ADAPTERS.md` incentivando PRs da comunidade em `adapters/*.toml`.
- [ ] `.gitignore` revisado (ignorando `.lic`, binários compilados, `.env*` e arquivos temporários).
- [ ] Roteiro do vídeo demo de 20 segundos gravado (3 agentes → troca Wi-Fi/5G → aprovação mobile em 1 toque).

### Prompt para colar no Antigravity
> Leia `AGENTS.md` e a seção 9 de `PRD.md`.
>
> Vamos executar **apenas a Fase 5 (Documentação e Empacotamento de Lançamento)**.
>
> Entregáveis:
> 1. Escreva um `README.md` de alto impacto para GitHub e Product Hunt destacando: pitch da "sala de agentes", arquitetura local-first (`0 bytes` saindo da rede), validação offline Ed25519, auto-detecção de agentes e tabela de planos (Trial 30 dias → Free vs. Pro Vitalício).
> 2. Crie `CONTRIBUTING_ADAPTERS.md` explicando em 5 passos como a comunidade pode enviar um novo arquivo `adapters/<agente>.toml`.
> 3. Crie `scripts/install.sh` simples e seguro para instalar `agentd` e `agentctl` localmente.
> 4. Revise ou crie o `.gitignore` garantindo que nenhum arquivo `.lic`, chave privada ou binário seja commitado.


## Versão Futura (Pós-MVP)
- [ ] **Maestro Conversacional Offline (`llama-server` + Gemma 3 1B GGUF):** download sob demanda (~700 MB disco / ~1 GB RAM) para roteamento em linguagem natural e respostas em chat curto (opcional para máquinas com 16 GB+ RAM).

## Em Desenvolvimento (Opt-in / Próximas Fases)
- [ ] **Transporte Remoto (`agentctl connect`):** integrar `internal/transport` (SSH ProxyJump, Mosh, Eternal Terminal e fallback automático) aos binários `agentd` / `agentctl`.
- [ ] **Notificações BYO:** integrar `internal/notify` (Webhook, Telegram, Discord, ntfy) aos eventos de `waiting_approval` e erro no `agentd`.
