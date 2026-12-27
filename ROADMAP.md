# Roadmap

Cyclotopus Deck is the cyclops-octopus: **one eye, many arms**. A local-first
cockpit, in a single Go binary that opens in your browser, to command every AI
coding agent you already have installed — from different providers and CLIs —
side by side, in the same project folder, by voice or by text.

This roadmap is public on purpose. It is updated as things ship, and the
weekly build-in-public updates follow it. Dates are intentions, not promises;
order can change when the community finds something more important.

## Shipped (0.3.x)

- Dashboard with a catalog of 16 agent adapters (declarative TOML), installed
  detection, search, session history with resume, and a repository/folder
  picker (local folder or GitHub clone).
- Active Monitor with real side-by-side PTY terminals (xterm.js, 5,000-line
  scrollback, buffer replay on reload, drag-and-drop, resize synced to the PTY).
- Maestro command bar: one command to `@all`, to `@<agent>`, or to a single
  session when the same agent runs more than once.
- Offline voice dictation (Parakeet Ultra v3, 17 languages, resumable
  download) with Web Speech API fallback and a configurable shortcut.
- Atomic approval: raw PTY input is blocked with `409 Conflict` while a
  session waits for approval, until validated with `approval_id`,
  `prompt_hash`, and TTL.
- Voice and prompt history with clean-response capture and export to
  Markdown, TXT, and JSON.
- Settings with a PATH re-scan, 6 interface languages, and a Danger Zone with
  typed confirmations.
- Single binary per platform (macOS, Linux, Windows) with all assets embedded:
  no CDN, no telemetry, nothing leaves your machine.

## Now — launch readiness

The goal of this phase is a repository a stranger can trust, install, and
contribute to.

- [x] `LICENSE` and a clear open-source statement.
- [ ] CI (GitHub Actions): build, vet, and tests on every push and pull
      request; cross-build release artifacts with checksums.
- [x] `CONTRIBUTING.md` with a 5-step guide to add a new agent adapter.
- [x] `SECURITY.md` and an explicit autonomous mode: skip-permissions flags
      become opt-in, never the default.
- [ ] Reconcile the 0.3.2 UI polish branch (Maestro bar, translated install
      instructions) into `main`.
- [ ] Honest platform support statement, verified per operating system.
- [ ] Demo video (20 seconds): three agents from different providers in one
      folder, one voice command shared between them.

## Next — skills, pipeline, and clean chat

Open a project folder and let agents deliver in layers. Each agent enters
with a predefined **skill** (software engineer, QA/tester, CTO with business
vision, code reviewer, security auditor, documentation, DevOps). You choose
**which agent** runs **which skill** — the skill is the role, the agent is
the provider, and the two are independent.

- [x] Skill presets, editable and persisted locally.
- [x] Pipeline: ordered steps (agent + skill) where each step receives the
      previous steps' results, with live progress per step.
- [x] Clean headless chat beside the terminals: plain-text answers without
      the CLI logo, status bar, and terminal noise, while other agents keep
      working.
- [ ] Visible handoff: send one agent's result to another agent in the same
      folder, with the handoff recorded in history.
- [ ] Approval notifications (browser/sound) so you do not have to watch
      every card.

## Later — isolation and community recipes

- [ ] Direct API connections (for example OpenRouter) for agents that run
      better through an API than through a CLI.
- [ ] Optional git worktree per agent, with diff review before merge, for
      when agents should work in parallel without stepping on each other.
- [ ] Shareable pipeline recipes: export and import an agent + skill flow as
      a file, so the community can publish its own.
- [ ] Adapter health checks in CI, so a changed CLI flag breaks a test here
      before it breaks your session.

## After launch — company mode (optional)

Tools like Paperclip run a whole company of agents: org charts, goals,
tickets, budgets, agents waking on schedule. Cyclotopus Deck is not becoming
that. It stays the neutral local cockpit you command by voice. But three of
those ideas fit the cockpit, as an optional mode you turn on, in this order:

- [ ] **Run history with a ticket face:** every pipeline run becomes a
      record you can reopen later — task, folder, each step's agent and
      skill, output, error, duration, and whether autonomous mode was on.
      History first, because cost and scheduling both need something to
      attach to.
- [ ] **Cost per agent, with a budget:** token and cost tracking per session
      and per agent, in your currency, starting with what each CLI exposes
      and then with direct API usage; a monthly budget per agent that warns
      before the limit and stops the agent at the limit, so a runaway flow
      cannot quietly spend your money.
- [ ] **Simple heartbeat:** schedule a saved flow to run on its own — wake
      at the set time, run the steps in the chosen folder, record the run,
      and notify you. One schedule per flow, local only, autonomous mode
      still an explicit choice per flow.

Explicitly out of this mode: org charts with agent bosses delegating on
their own, multi-company isolation, and a hosted dashboard. If you want a
company of agents, use a company tool; if you want every agent you already
pay for in one cockpit, that is this one.

## Not planned

- No cloud account, no hosted relay, no telemetry. Local-first is the product.
- No single-provider lock-in. Cyclotopus Deck belongs to no provider; that
  neutrality is the point.
- No remote access layer. The cockpit runs on your machine, for your agents.

## Contributing

The easiest first contribution is a new adapter: one TOML file in `adapters/`.
See `CONTRIBUTING.md` once it lands, or open an issue describing the agent you
want supported. Bug reports with the agent, the operating system, and the
exact command that failed are gold.
