# Benchmark: where Cyclotopus Deck sits

An honest map of the neighbourhood, written by the maintainer. Last reviewed
2026-12-28. This space moves weekly; if something here is stale, open an
issue and we will correct it. The point is not to claim we invented running
several agents side by side. We did not. The point is to show the specific
combination Cyclotopus Deck bets on, and where the alternatives are stronger.

## The thesis

Cyclotopus Deck is the neutral local cockpit, in a single binary, to command
by voice all the agents you already pay for, each with its skill, inside the
same project folder. One eye, many arms: you decide the layers, you assign
which agent runs which role, and nothing runs outside a project you opened.

What that combination means in practice:

- **Provider-neutral.** Claude Code, Codex, Copilot, OpenCode, Gemini,
  Antigravity and friends side by side, plus Ollama. New agents enter as a
  declarative TOML adapter anyone can contribute without compiling Go.
- **One binary, no Electron, no Node.** A Go binary opens the cockpit in your
  browser. Local-first, no CDN, no telemetry, works offline.
- **Shared offline voice.** One dictation command for every agent, on-device
  (Parakeet), instead of typing long prompts into each terminal.
- **Pipeline with skills.** The task hands from agent to agent in layers,
  each step with a role you assigned (software engineer, QA, CTO, MCP
  operator), a per-step timer, pinned instruction, end-of-run summary and
  per-project history that is not easily deleted.
- **Project stack.** Detected from the folder and injected into every step,
  so the whole team answers as specialists in that stack.
- **Approval stays yours.** Atomic PTY approval; skip-permissions flags are
  an explicit opt-in autonomous mode, never a shipped default.
- **MIT, fully open source**, six interface languages.

## The neighbours

### Claude Code subagents and Agent Teams (Anthropic)

Subagents are focused workers inside one Claude Code session that return a
summary. Agent Teams (experimental, off by default at the time of writing)
are several Claude Code sessions with a shared task list, messaging each
other, coordinated by a lead session.

Distance: this is orchestration inside a single provider, and the lead agent
delegates. Cyclotopus is neutral across providers and you delegate. They do
not really compete; a Claude Code user can run Claude, teams included,
inside this cockpit. Where they are stronger: deep native integration with
one model family, teammates that argue and coordinate on their own.

### OpenBot (nightly-labs)

The closest neighbour. A local-first desktop workspace where Codex, Claude
Code, Gemini, Grok and other CLIs become persistent teammates, each with its
own workspace, queue and conversation, delegating to each other, with an
embedded browser agents can control. Real traction and fast releases.

Distance: OpenBot is an Electron app organised around persistent agents with
their own workspaces; Cyclotopus is one Go binary organised around your
project folder and a layered flow. OpenBot runs agents with full access and
no per-action approval by default; Cyclotopus keeps approval atomic and
autonomous mode opt-in. OpenBot is PolyForm Noncommercial (commercial use
needs a paid licence); Cyclotopus is MIT. OpenBot has no shared offline
voice command, no project-stack injection and no per-step skill pipeline.
Where it is stronger: persistent teammates with queues, agent-to-agent
delegation, embedded browser, mobile and self-hosted server options.

### Paperclip (paperclipai)

The company layer over agents: org chart with bosses, goal alignment from
mission to task, tickets with an immutable audit log, monthly per-agent
budgets that stop the agent at the limit, heartbeats that wake agents on a
schedule, and human governance as the board.

Distance: Paperclip's thesis is "if the agent is the employee, Paperclip is
the company". Ours is the opposite direction: one person, one eye, many
arms, no hierarchy pretending agents manage each other. We deliberately do
not ship an org chart. What we borrow, as an optional post-launch phase in
the ROADMAP: run history with a ticket face (already partly here), cost per
agent with a budget, and a simple scheduled heartbeat for saved flows.
Where it is stronger: autonomy at company scale, budgets, audit, governance.

### Claude Squad, Vibe Kanban, Conductor, trix, Hive, Caprock and friends

The multi-agent terminal category is crowded and good. Most of these run
several agents in parallel, usually isolated in git worktrees, with a board
or diff review to merge the results. If parallel isolated attempts at the
same task are your workflow, they are built exactly for that, and worktree
isolation plus diff review are category table stakes we are still closing
(diff review is next on our list, built small and auditable, no library).

Distance: Cyclotopus bets on sequential layers in one shared folder, roles
assigned by you, voice as the shared command, and a single dependency-free
binary. Where they are stronger today: worktree isolation, mature diff
review, larger communities.

## Honest gaps

- Diff review shipped (own small implementation, no library), plus HTML preview, SQLite run reports, blocked-agent state with notification, estimated cost, optional worktree per flow and one-click commit + push.
- Windows is experimental until tested on real hardware (PTY sessions are
  the risk); macOS binaries are unsigned, with a documented Gatekeeper
  workaround.
- Token and money cost per agent waits on each CLI exposing consumption;
  time per step, per project and across the platform is already tracked.
- Adapter flags churn weekly as providers ship; the CONTRIBUTING guide is
  the survival strategy, and adapter contributions are the easiest first PR.

## How to choose

- You live inside one provider and want it to delegate for you: use that
  provider's native subagents or teams.
- You want persistent autonomous teammates with full access and queues:
  look at OpenBot. You want agents as a company: look at Paperclip.
- You want parallel isolated attempts with worktrees: look at the terminal
  category above.
- You pay for several agents, want them in one project folder, in layers
  you control, commanded by voice, in one MIT binary that asks before it
  acts: that is the seat Cyclotopus Deck was built for.

## T3 Code and Herdr (added 2027-01-01)

T3 Code is a multi-surface control plane (desktop, web, mobile) with worktrees per thread, per-turn diff checkpoints, one-click PRs and usage pages. Herdr is an agent-aware terminal multiplexer: panes know working/blocked/done/idle, with notifications and persistent sessions. Where they are stronger today: remote/mobile access (T3), terminal-native persistence (Herdr), per-turn checkpoints (T3). Where Cyclotopus differs: one Go binary opening in the browser, offline shared voice dictation, layered flow with per-step skills across providers, declarative TOML adapters, MIT, and no relay, no SSH, no account pooling.
