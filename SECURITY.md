# Security Policy

## Reporting a vulnerability

Please report vulnerabilities privately through GitHub's private
vulnerability reporting on this repository (Security tab → "Report a
vulnerability"). Do not open a public issue for a security problem.

You can expect an acknowledgement within a few days. Please include the
version (`agentd -version`), your operating system, and steps to reproduce.

## Threat model, in plain language

Cyclotopus Deck runs AI coding agents **on your machine, with your user's
permissions**, the same way running those agent CLIs in your own terminal
does. That is the model of every tool in this category, and it deserves to
be stated plainly:

- Agents can read and write files and run commands as you. Only run agents
  and prompts you trust, in folders you choose.
- Everything is local: no account, no cloud relay, no telemetry, no CDN.
  The cockpit binds to `127.0.0.1` by default and the API rejects requests
  from foreign origins.
- Approvals are atomic: while a session waits for approval, raw terminal
  input is blocked (`409 Conflict`) until the approval is validated with
  `approval_id`, `prompt_hash`, and a TTL, so an approval cannot be replayed
  against a different prompt.
- Flags that skip an agent's own permission prompts are never a default.
  Autonomous mode, when used, is an explicit opt-in.
- Voice dictation is offline; audio does not leave the machine.

## Supported versions

Only the latest release receives security fixes. Please update before
reporting, and check whether the problem still exists on the newest version.
