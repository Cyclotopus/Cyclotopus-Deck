# Contributing

Thanks for helping Cyclotopus Deck grow. The project is local-first, belongs
to no provider, and ships in weekly public updates. Contributions of every
size are welcome, and the easiest first one is a new agent adapter.

## Add a new agent adapter (5 steps)

Adapters are declarative TOML files in `adapters/`. Adding an agent does not
require writing Go.

1. Copy the adapter closest to your agent, for example
   `adapters/claude-code.toml`, to `adapters/<your-agent>.toml`.
2. Set `[agent]`: a unique kebab-case `id`, the display `name`, the
   `binary` name as it appears on the `PATH`, any default `args`, and the
   environment variables the agent needs in `env_passthrough`.
3. Set `[detection] prompt_patterns` to the exact texts the agent prints
   when it waits for approval, and `error_patterns` for its common errors.
   Copy the real strings from a terminal session; do not guess them.
4. Run the cockpit with `go run ./cmd/agentd` and confirm your agent shows
   up as installed, opens a session in a test folder, and that the approval
   state triggers when the agent asks for permission.
5. Open a pull request with the single TOML file, the agent's version you
   tested (`<binary> --version`), and your operating system.

Do not add flags that skip the agent's own permission prompts
(`--dangerously-skip-permissions`, `--yolo`, `--yes`, and friends) to a
default adapter. Autonomous mode is an explicit opt-in the user turns on,
never a shipped default.

## Code contributions

- Go, standard library first. The web UI is vanilla JavaScript, no build
  step, no CDN, everything embedded in the binary.
- Local-first is not negotiable: no account, no telemetry, nothing leaves
  the machine.
- Approval stays atomic: raw PTY input is blocked while a session waits for
  approval, until validated with `approval_id`, `prompt_hash`, and TTL.
- Every change gets a `CHANGELOG.md` entry under "Não lançado", following
  Semantic Versioning.
- Before opening a pull request, run:

  ```sh
  go build ./...
  go vet ./...
  go test ./...
  ```

- Test as the end user, not only with green checks: run the binary outside
  the repository, open the cockpit, and exercise the flow you changed.

## Bug reports

Use the bug report template and include the agent, the operating system,
the Cyclotopus Deck version (`agentd -version`), and the exact command or
step that failed. A report with those four things is usually fixable in one
round.

## Security

Please do not open a public issue for a vulnerability. See `SECURITY.md`.
