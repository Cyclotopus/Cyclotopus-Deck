# Changelog

Todas as mudanças notáveis deste projeto serão documentadas neste arquivo, seguindo [Semantic Versioning](https://semver.org/).

## [Não lançado]

### Adicionado
- **Receitas de fluxo:** exportar e importar as etapas em JSON compartilhável.
- **Resumo precisa de você:** decisões pendentes aparecem com esse nome, sem jargão.
- **Primeiro fluxo de um clique:** botão Exemplo Dev → QA monta as etapas com agentes logados e tarefa pronta.
- **Conformidade explícita:** README declara CLIs oficiais, contas próprias, sem revenda de tokens e autônomo opt-in; BENCHMARK atualizado com T3 Code e Herdr.
- **Commit + Push num clique:** botão no Fluxo com mensagem do usuário.
- **Worktree opcional por fluxo:** desligado por padrão, isola a execução numa branch e pasta próprias.
- **Custo estimado no Dashboard:** card em reais a partir dos tokens, marcado como estimado.
- **Estado bloqueado e notificação:** agente aguardando decisão ganha badge amarelo e notificação do navegador com som.
- **SQLite e Relatórios:** cada fluxo vira registro auditável no servidor, com tela de relatórios por execução e etapa.
- **Card do prompt no fluxo:** instrução aparece em azul acima das etapas, como mensagem do usuário num chat.
- **Parar fluxo:** botão durante a execução interrompe o agente atual e não chama as próximas etapas.
- **Sinal sonoro ao concluir o fluxo:** duas notas suaves geradas no navegador, sem arquivo de áudio.
- **Skills do dia a dia:** Dev padrão rápido, Frontend/UI, Correção de Bug e Dados/SQL.
- **Preview de HTML:** aba lista os HTML do projeto e renderiza em iframe isolado, sem servidor.
- **Novo workflow no mesmo projeto:** botão limpa a tela para outro objetivo sem apagar o histórico; etapa rodando ganha spinner animado.
- **Prompt grande e ditado no Chat e no Fluxo:** Expandir abre modal com campo amplo e ditado; microfone direto nos dois campos. MCPs viram página, não modal. Modais todos com blur e fundo escuro.
- **Tokens no Dashboard:** cartões de tokens de entrada e saída somando todos os agentes, marcados como estimado quando o agente não informa contagem exata.
- **Revisão de diff própria:** aba Diff mostra o git diff do projeto ativo com cores e arquivos novos, backend pequeno e auditável sem biblioteca de diff.
- **BENCHMARK.md:** mapa honesto da vizinhança (Agent Teams e subagents do Claude Code, OpenBot, Paperclip e a categoria de terminais multiagente), tese, distâncias, lacunas e como escolher; linkado do README.

## [0.5.0] - 2026-12-28

### Adicionado
- **MCPs listados e skill Operador MCP:** a barra lateral mostra os servidores MCP encontrados nas configurações dos agentes (Claude Code, Codex, OpenCode, Gemini CLI), só nomes, sem ler comandos ou segredos; a nova skill Operador MCP executa a ação no serviço via MCP do agente da etapa, como aplicar uma migration, em vez de parar no arquivo gerado.
- **Stack do projeto:** campo no cabeçalho do projeto (detectada automaticamente por go.mod, package.json, composer.json e afins ao registrar, editável a qualquer momento); entra no prompt de todas as etapas, então arquiteto, CTO e equipe inteira respondem como especialistas daquela stack.
- **Detalhes inspirados no Paperclip, sem virar clone:** pontinho colorido estável por projeto na barra lateral, seção Agentes na lateral com selo "live" em quem está trabalhando, no mesmo espírito do cronômetro do fluxo.

### Corrigido
- **Histórico de voz sem texto encavalado:** card cresce com o conteúdo e o texto mostra duas linhas com reticências, completo no tooltip e no Copiar.
- **Tela de agentes e Monitor não ficam vazios:** catálogo recarrega ao abrir Agentes, sessões recarregam ao abrir o Monitor e sessão retomada aparece mesmo se o filtro do projeto não casar.
- **Toast acima de tudo:** avisos aparecem sobre qualquer modal, nunca atrás do blur.
- **Clone exige pasta escolhida:** botão Clonar só habilita com URL e pasta de destino, com seletor Finder igual ao de abrir projeto; nada clona na pasta do executável.
- **X do modal de projeto cancela de verdade:** fechar sem confirmar não registra nem reabre projeto; sem projeto escolhido volta para a tela inicial.
- **Etapa travada não trava mais o fluxo:** timeout de 5 minutos agora encerra de verdade mesmo com processos filhos segurando a saída, pasta do projeto excluída ou movida durante a execução vira erro claro com próximo passo.
- **Isolamento por projeto:** etapas, resultados e tarefa do fluxo são por projeto; trocar de projeto recarrega o fluxo dele, sem vazar o anterior.

### Alterado
- **Cores em variáveis:** hexadecimais repetidos do CSS viram tokens --c-*; mudar uma cor muda a interface inteira.
- **Passe de design:** tokens de cor, raio e espaçamento, botões, campos e cards consistentes em CSS próprio, sem framework.
- **CSS sem duplicações:** 32 regras idênticas repetidas removidas da folha de estilo, mesmo visual.
- **CSS extraído:** bloco de estilo do index.html vira web/assets/app.css, mesmo visual, organização para manutenção.
- **Pasta do projeto na barra lateral:** caminho do projeto ativo logo abaixo do Work/Code, com reticências quando não cabe e caminho completo no tooltip.
- **Barra lateral:** Agentes e MCPs viram botões (MCPs abre modal com tabela rolável MCP/agente), Configurações fixa sem grupo Sistema, botão de repositório removido do rodapé.
- **i18n completo:** tooltips (title) e mensagens de sessão vazia nos 6 idiomas via data-i18n-title; campo nome do projeto removido do modal, o nome é sempre o da pasta escolhida.
- **i18n e modal de confirmação:** textos novos da tela inicial, barra lateral, stack e MCPs agora passam pelo sistema de idiomas nos 6 idiomas, sem texto hardcoded; excluir projeto usa modal próprio no padrão do app, não o alerta do navegador.
- **Barra lateral, segunda correção:** coluna flexível travada em 100% da largura, botões e campos sem transbordar, textos longos com reticências.
- **Barra lateral sobreposta pelo conteúdo:** largura fixa travada, itens longos de MCPs e agentes com reticências, conteúdo sem invadir o menu.
- **Barra lateral cortada:** largura com box-sizing, sem transbordo horizontal, e recolher agora desloca o conteúdo junto.

### Alterado
- **Avisos em toast:** todos os avisos do app viram toast no canto inferior, empilháveis, com entrada suave, 5 segundos e variante de erro em vermelho.
- **Tela inicial:** imagem splash do Cyclotopus Deck acima da saudação, no lugar do logo.
- **Tela inicial v2:** o app abre numa tela de boas-vindas sem projeto vinculado, como os chats de IA; nada roda fora de um projeto e a pasta do executável nunca é usada. Barra lateral com busca e recolhimento para ícones, abas Work/Code, Dashboard renomeado para Agentes, projetos recentes na abertura e exclusão do registro do projeto sem tocar a pasta no disco.

## [0.4.0] - 2026-12-27

### Corrigido
- **Fluxo:** arrastar para reordenar refeito com pointer events (o drag and drop HTML5 não iniciava a partir da alça em alguns navegadores); agora a etapa segue o ponteiro com destaque no alvo e solta na nova posição.

### Adicionado
- **UX centrada em projeto (fase 2):** conversas do Chat e sessões do Monitor pertencem ao projeto ativo; trocar de projeto troca a lista de conversas e os terminais visíveis. Conversas antigas sem dono continuam visíveis até ganharem projeto.
- **UX centrada em projeto (fase 1):** projetos registrados no servidor (`~/.agent-room/projects.json`), lista de projetos na barra lateral com o ativo marcado, cabeçalho com nome e caminho do projeto aberto, tela de boas-vindas na primeira abertura, clone do GitHub com pasta de destino escolhida, e o último projeto reabre sozinho. A pasta atual migra como primeiro projeto sem perder nada.
- **Fluxo com sinal de vida:** cronômetro ao vivo da etapa em execução e do total, estado por etapa (trabalhando, concluída com duração, falhou), instrução fixada no topo durante e depois da execução, e resumo final com tempo total, agentes e etapas. Cada execução é salva no histórico do projeto (data, tarefa, tempos, falhas) e aparece em cartões abaixo do fluxo; o botão Limpar saiu do topo, histórico não se apaga por acidente.
- **Exportar Chat e Fluxo** em Markdown ou JSON pelos botões no topo de cada tela, no mesmo espírito da exportação do histórico de voz.
- **Barra lateral agrupada:** seções Trabalho, Histórico e Sistema com cabeçalhos colapsáveis.

### Alterado
- **Fluxo:** etapas reordenáveis arrastando pela alça ⠿ no topo do cartão, sem biblioteca; a nova ordem salva na hora e é a ordem de execução.
- **UX do cockpit:** navegação unificada numa barra lateral esquerda (logo, Dashboard, Monitor, Chat, Fluxo, Voz, Configurações e pasta do projeto embaixo), liberando a largura para o trabalho; caixa de prompt estilo chat de IA no Chat e no Fluxo, textarea que cresce até 12 linhas, Enter envia e Shift+Enter quebra a linha, botão Expandir, contador de caracteres e interruptores alinhados à esquerda. CSS próprio, sem framework, sem CDN.

### Corrigido
- **Fluxo não para mais na primeira etapa que falha:** novo interruptor "Continuar se etapa falhar" (ligado por padrão) registra o erro no histórico que as próximas etapas recebem e segue; erros comuns do agente (chave com limite zerado/estourado, rate limit, não autenticado) ganham uma explicação em linguagem simples com o próximo passo antes da mensagem original.

### Adicionado
- **ROADMAP:** fase opcional pós-lançamento "modo empresa" com três itens em ordem (histórico de execuções com cara de ticket, custo por agente com orçamento e heartbeat simples para fluxo agendado), deixando explícito o que fica fora: organograma com delegação autônoma, multi-empresa e dashboard hospedado.
- **Chat limpo, skills e pipeline:** chat headless em texto puro ao lado dos terminais (`/api/chat`, `chat_args` em 11 adapters), presets de skill editáveis e persistidos (`/api/skills`, 9 skills padrão: engenheiro, CTO, QA, revisor, organizador, changelog, segurança, documentação e DevOps) e pipeline em camadas (`/api/pipeline`) em que cada etapa recebe o resultado das anteriores, com o agente e a skill escolhidos por etapa. Detecção de agente autenticado no catálogo.
- **Modo autônomo opt-in:** flags que pulam a permissão do agente (`--dangerously-skip-permissions`, `--allow-all-tools`, `--yolo`, `--yes`) saíram do padrão dos adapters e viraram `autonomous_args`, aplicadas só com o interruptor "Autônomo" ligado no chat ou no fluxo.

- **Superfície de confiança do lançamento open source:** `LICENSE` (MIT), `CONTRIBUTING.md` com guia de adapter em 5 passos, `SECURITY.md` com modelo de ameaça em linguagem simples e templates de issue (bug e pedido de adapter). O `ROADMAP.md` marca esses itens como feitos.
- **`ROADMAP.md`:** roadmap público do produto atual (prontidão de lançamento, skills/pipeline/chat limpo, custo e receitas), substituindo o `TASKS.md` das fases antigas (SSH, licenciamento, PWA), removido.

### Corrigido
- **`.gitignore`:** os padrões `agentd` e `agentctl` sem barra casavam com os diretórios `cmd/agentd/` e `cmd/agentctl/` em qualquer nível, então os entrypoints nunca foram versionados e o repositório não compilava os binários a partir do código-fonte. Padrões ancorados na raiz (`/agentd`, `/agentctl`, `/cyclotopus-deck`).
- **`cmd/agentd/` e `cmd/agentctl/`:** entrypoints versionados. `agentd` sobe o Web Cockpit local (`-addr`, `-no-open`, `-adapters`, `-web`, `-version`, abertura automática do navegador e shutdown gracioso); `agentctl` abre a TUI sem argumentos e oferece `scan`, `sessions`, `start`, `attach`, `kill` e `version`, com fallback para os adapters embutidos.
- **`AGENTS.md`:** reescrito para o produto atual (cockpit local multi-provedor, um olho e muitos braços); a versão anterior descrevia o projeto original de acesso via SSH/celular, que mudou de direção.
- **`makefile`:** `-ldflags` injeta `main.Version`/`main.BuildDate` (o pacote `internal/license` citado antes não existe no repositório) e `make cross-build` gera os assets `cyclotopus-deck-<os>-<arch>` que o README promete nas releases, incluindo Windows.

## [0.3.2] - 2026-12-25

### Adicionado
- **`web/vendor/fonts/prompt/` & `web/index.html`:** baixados localmente todos os 18 pesos/estilos da fonte **Prompt** (Thin 100 até Black 900 Italic) e aplicados globalmente (`body`, `input`, `select`, `modal`, botões com peso `300`, títulos de seção da Home com peso `300`, títulos de cards com peso `600`, e ID da sessão no Monitor Ativo em `PT Mono`).
- **`web/vendor/fonts/PTMono-Regular.ttf` & `web/index.html`:** adicionada localmente a fonte **PT Mono** via `@font-face` para os caminhos/repositórios no histórico de sessões e para o `@<agente>` nos cards de agentes.
- **`web/index.html`:** adicionado botão **Selecionar Todas** (`toggleSelectAllVoice()`) no Histórico de Voz para marcar/desmarcar todas as conversas de uma vez antes de exportar ou apagar.

### Corrigido
- **`web/index.html`:** quando há múltiplas sessões ativas do mesmo agente, o seletor do Maestro (`#maestroTarget`) exibe `@<agente> (<session_id>)` e envia `@<session_id>`, permitindo direcionar ordens individualmente para cada janela.
- **`web/index.html`:** detecção automática de disponibilidade de voz (`detectVoiceCapabilities` e `isVoiceAvailable`): oculta a opção `Web Speech API (Online)` no seletor quando offline ou em navegadores sem suporte (Brave/Arc), faz fallback para `parakeet` e oculta os botões de microfone/ditado no Maestro e nos cards de sessão quando nenhum motor de voz estiver disponível.
- **`web/index.html`:** tratado erro `network` e `not-allowed` na Web Speech API (`recognition.onerror`), resetando o estado do botão e orientando o uso do motor **Parakeet Ultra (Offline)** nas Configurações.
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
