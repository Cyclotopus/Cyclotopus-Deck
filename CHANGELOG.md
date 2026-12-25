# Changelog

Todas as mudanças notáveis deste projeto serão documentadas neste arquivo, seguindo [Semantic Versioning](https://semver.org/).

## [0.3.2] - 2026-12-25

### Adicionado
- **Fontes locais (`web/vendor/fonts/`):** adicionada a fonte **PT Mono** (caminhos de diretório, `@<agente>` nos cards e ID da sessão no Monitor Ativo) e todos os 18 pesos/estilos da fonte **Prompt** (global, botões/títulos de seção com peso `300`, títulos de cards com peso `600`).
- **Identidade visual & favicons (`web/index.html`):** adicionado logo `/assets/-cyclotopus-brand-logo.svg` (`#brand-logo`, `180px`, branco) no cabeçalho e favicons de `web/assets/favicon/`.
- **Ícones de agentes (`web/index.html`):** mapeados os ícones individuais brancos de todos os 16 agentes (`AGENT_ICONS`) nos cards da Home, histórico de sessões e cabeçalhos do Monitor Ativo.
- **Histórico de Voz (`web/index.html`):** adicionado botão **Selecionar Todas** (`toggleSelectAllVoice()`) e ampliadas as opções de idioma de ditado (`#cfgVoiceLang`) para 17 idiomas.

### Alterado
- **Monitor Ativo & Maestro (`web/index.html`):** barra do Maestro centralizada horizontalmente com `70px` de altura, botão **Voltar** apenas com `/assets/caret-left.svg` à esquerda, animações de gravação (`/assets/record.svg` com pulso vermelho) e transcrição (`/assets/pencil-line.svg` piscando), botão **Ditar** centralizado nos cards com `/assets/microphone-slash.svg` / `/assets/microphone.svg` conforme foco, e botão de encerrar com `/assets/x-circle.svg` (removidos `#colsSelect` e badge `Running`).
- **Configurações & Danger Zone (`web/index.html`):** botão **Scan** movido para Configurações, dropdowns com `50%` de largura, textos de configurações em branco com peso `300`, pílulas com `padding: 10px 20px`, botão de download do Parakeet ocultado após conclusão, atalho de voz com botão de lixeira para limpar, e botões da Danger Zone alinhados com `/assets/trash.svg` na cor `#f87171`.

### Corrigido
- **Maestro multi-sessão (`web/index.html`):** quando há múltiplas sessões ativas do mesmo agente, `#maestroTarget` exibe `@<agente> (<session_id>)` e roteia individualmente.
- **Internacionalização & Modais (`web/index.html`):** internacionalizados `#repoModal`, `#dangerConfirmModal` (com `modal-box` e foco vermelho `#f85149`) e mensagens do botão **Scan** nos 6 idiomas (`pt`, `en`, `es`, `fr`, `de`, `it`).
- **Voz offline (`web/index.html`):** detecção automática de disponibilidade da Web Speech API (oculta a opção quando offline ou em Brave/Arc) e ocultação dos botões de voz quando nenhum motor está disponível.
- **`web/index.html`:** adicionados atributos `data-i18n` faltantes nas opções de colunas (`col_1`, `col_2`) e no botão `Gravar Atalho` (`btn_record_key`) para tradução completa em todos os idiomas, além da tradução completa das telas **Home** (incluindo badges `Instalado`/`Não encontrado`), **Monitor Ativo** (incluindo barra do Maestro e botões de sessão), **Histórico de Voz** (incluindo `Copiar`/`Apagar`), **Configurações** (selo/botão do Parakeet e Danger Zone) e botão **Repositório / Pasta** nos 6 idiomas suportados.

### Alterado
- **`web/index.html`:** nos cards de agentes instalados na Home, removida a tag verde `Instalado` e exibido o ícone SVG do agente (`agent--agy.svg`, `agent--claude-code.svg`, `agent--openai-codex.svg` ou `robot.svg` como fallback).
- **`web/index.html`:** nos cards de agentes instalados na Home, substituído `${a.binary} (${a.id})` por `@${a.id}` para exibir exatamente a menção usada no Maestro.
- **`web/index.html`:** ampliadas as opções de idioma do ditado por voz (`#cfgVoiceLang`) para incluir `pt-PT`, `en-GB`, `fr-FR`, `de-DE`, `it-IT`, `nl-NL`, `pl-PL`, `ru-RU`, `tr-TR`, `ja-JP`, `ko-KR`, `zh-CN`, `ar-SA` e `hi-IN`.
- **`web/index.html`:** redesenhado o modal de download do Parakeet Ultra (`#downloadModal`) com ícone de microfone, subtítulo `STT Offline • v3 Multilíngue`, barra de progresso com transição suave, status dinâmico (`Progresso` / `Concluído`) e botão primário **Concluir**.
- **`web/index.html`:** substituído o ícone/emoji do `#repoBtn` por `folders.svg` e adicionados ícones SVG locais aos botões `#scanBtn` (`list-magnifying-glass.svg`), **Retomar** (`arrow-clockwise.svg`) e **Iniciar Agente** (`play.svg`).
- **`web/index.html`:** adicionados ícones SVG locais de `web/assets/` nos botões principais da barra superior (`gauge.svg` em Dashboard, `robot.svg` em Monitor Ativo, `user-sound.svg` em Histórico de Voz, `gear-six.svg` em Configurações e `folder-open.svg` em Repositório / Pasta).
- **`web/index.html`:** movido o botão de deletar o modelo Parakeet Ultra para a **Danger Zone**, bloqueando o botão de download após baixado (`Baixado`) com indicação do modelo instalado, movido o selo `#voicePill` (`Parakeet: Não baixado` / `Parakeet Ultra v3: Baixado`) do cabeçalho para frente do botão **Baixar** nas Configurações, e adicionado modal de confirmação estilo GitHub (`#dangerConfirmModal`) exigindo digitação da frase de confirmação para deletar o modelo (`Parakeet-Ultra-Model`), limpar sessões (`clear all sessions`) e apagar histórico de voz (`delete all voice history`).

## [0.3.1] - 2026-12-25

### Segurança
- **`internal/api/server.go`:** adicionado `originGuard` bloqueando requisições `/api/*` com `Origin` externo (`403 Forbidden`) e bloqueio de `POST /api/sessions/{id}/input` com `409 Conflict` quando a sessão estiver em `waiting_approval`.
- **`web/index.html`:** assets servidos 100% localmente de `web/vendor/` (sem CDN externa) e eliminação de `innerHTML` / `onclick` inline para dados da API.

### Adicionado
- **Identidade & Documentação:** projeto renomeado para **Cyclotopus Deck**, `README.md` em inglês e traduções em `README-pt-BR.md`, `README-es-ES.md`, `README-fr-FR.md`, `README-de-DE.md` e `README-it-IT.md`.
- **Maestro (`POST /api/maestro`):** barra unificada no Monitor Ativo com seletor `@all` / `@<agente>` e microfone SVG local (`web/assets/microphone.svg`).
- **Gerenciamento de Histórico e Configurações:** Danger Zone nas Configurações, exclusão individual (`⋮`) no histórico de sessões, captura de resposta limpa do `xterm.js` com idle-debounce e exportação em `.MD`, `.TXT` e `.JSON`.
- **Abertura automática no navegador:** `cmd/agentd` abre `http://127.0.0.1:7777` automaticamente ao iniciar (com flag `-no-open`).

### Adicionado
- **`web/vendor/fonts/prompt/` & `web/index.html`:** baixados localmente todos os 18 pesos/estilos da fonte **Prompt** (Thin 100 até Black 900 Italic) e aplicados globalmente (`body`, `input`, `select`, `modal`, botões com peso `300`, títulos de seção da Home com peso `300`, títulos de cards com peso `600`, e ID da sessão no Monitor Ativo em `PT Mono`).
- **`web/vendor/fonts/PTMono-Regular.ttf` & `web/index.html`:** adicionada localmente a fonte **PT Mono** via `@font-face` para os caminhos/repositórios no histórico de sessões e para o `@<agente>` nos cards de agentes.
- **`web/index.html`:** adicionado botão **Selecionar Todas** (`toggleSelectAllVoice()`) no Histórico de Voz para marcar/desmarcar todas as conversas de uma vez antes de exportar ou apagar.

### Corrigido
- **SSE multiplexado (`web/index.html`):** unificado todo o streaming de PTY em um único `EventSource('/api/events')` com fechamento no `beforeunload`, eliminando o travamento de requisições `fetch` causado pelo limite de 6 conexões HTTP/1.1 do navegador.
- **Voz offline (`internal/voice/parakeet.go`):** atualizado o modelo Parakeet Ultra de `v2` (somente inglês) para `v3` (multilíngue) e adicionado fallback para o módulo Python `sherpa_onnx` (`pipx`) quando `sherpa-onnx-offline` não está no `PATH`.
- **Captura de respostas (`web/index.html`):** `scrollback` do `xterm.js` ampliado para `5000` linhas, captura por `startLine` exato e idle-debounce de 2,5s (teto de 60s) para não cortar respostas longas.
- **Layout e foco (`web/index.html`):** máximo de 2 colunas automáticas, altura `calc(100vh - 250px)` para 1–2 cards e 1/3 menor para 3+ cards, brilho verde interno (`inset`) no card/Maestro focado, `input:focus` sem outline padrão e remoção do resize horizontal (`resize-x`).
- **Sessões e UX (`web/index.html`):** botão **Retomar** foca a sessão já ativa em vez de abrir janela duplicada; debounce de 2s no botão `+ Iniciar Agente`; remoção do painel `Histórico Anterior` que exibia saída bruta de TUI.

## [0.3.0] - 2026-12-25

### Adicionado
- **Cockpit Web/Desktop Local (`cmd/agentd/`, `internal/api/server.go`, `web/index.html`):**
  - Servidor HTTP/SSE local em `127.0.0.1:7777` gerenciando múltiplos PTYs simultâneos.
  - Terminais reais `xterm.js` + `FitAddon` lado a lado com cores fiéis, entrada direta de teclado e replay de buffer bruto (`rawBuf` 64 KB) ao recarregar (`Cmd+R`).
  - Navegação em 3 abas: **Dashboard (Home)**, **Monitor Ativo** e **Configurações**.
  - Seletor de colunas (`Auto`, `1`, `2`), drag-and-drop entre cards, resize direcional horizontal/vertical sincronizado com o PTY (`/api/sessions/{id}/resize`), borda verde no card ativo e debounce de 2s no botão `+ Iniciar Agente`.
  - Seletor nativo de pastas do macOS (`GET /api/pick-folder` via `osascript`) e botão **Scan** com feedback visual.
  - Histórico persistente em `~/.agent-room/history.json` (`GET/DELETE /api/history`) com botão **Retomar**.
- **Modo de Voz Offline — Parakeet Ultra (`internal/voice/parakeet.go`):**
  - Download sob demanda do modelo `v3` multilíngue (~706 MB) para `~/.agent-room/models/parakeet-ultra/` com retomada via HTTP `Range` e retries automáticos.
  - Modal bloqueante com blur durante o download e botão **Desinstalar** (`DELETE /api/voice/model`).
  - Transcrição local (`POST /api/voice/transcribe`) via `sherpa-onnx-offline` ou módulo `sherpa_onnx` (`pipx`), além de fallback para Web Speech API.
  - Atalho global configurável (`Option + Espaço`, `Ctrl + Shift + V`, `F8`).
- **Adapters (`adapters/`):**
  - Expandido para **16 adapters**: adicionados `antigravity` (`agy`), `grok-build`, `hermes`, `github-copilot`, `gemini-cli`, `aider`, `goose`, `cline`, `windsurf` e `amazon-q`.
- **TUI (`internal/tui/dashboard.go`):**
  - Menu interativo em Bubble Tea + Lip Gloss com abas `[1] Agentes` e `[2] Sessões Ativas`.

## [0.2.0] - 2026-12-23

### Adicionado
- **Resiliência de Transporte (`internal/transport/`):** `ssh_config.go`, `probe.go`, `mosh.go`, `et.go`, `fallback.go`.
- **Motor de Aprovação Atômica (`internal/approval/`):** `hash.go`, `watcher.go`, `resolver.go`.
- **Notificações BYO (`internal/notify/`):** `webhook.go`, `telegram.go`, `discord.go`, `ntfy.go`.
- **CLI (`cmd/agentctl/`, `internal/mux/tmux.go`):** subcomandos `start`, `attach`, `kill` e `KillSession`.
- **Testes:** testes unitários em `transport`, `approval` e `notify`.

## [0.1.0] - 2026-12-23

### Adicionado
- Inicialização do módulo Go (`go.mod`) e estrutura base (`cmd/agentd`, `cmd/agentctl`, `internal/adapter`, `internal/mux`, `adapters/`).
- **Adapters (`internal/adapter/`):** `schema.go`, `loader.go`, `detector.go` e perfis `claude-code.toml`, `codex.toml`, `opencode.toml`.
- **Multiplexer (`internal/mux/tmux.go`):** `SessionName`, `CreateSession`, `ListSessions`, `AttachSession`.
- **CLI (`cmd/agentctl/main.go`):** subcomandos `scan` e `sessions`.
- **Testes:** `loader_test.go` e `detector_test.go`.
