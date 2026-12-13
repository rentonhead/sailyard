# Security policy

Sailyard will run on developers' machines and in CI, next to App Store Connect keys, Google Play service accounts and Android signing keys. It will also run next to AI coding agents that can read files and run commands.

## Reporting a vulnerability

Please report security problems privately through GitHub:

1. Open the **Security** tab of this repository.
2. Click **Report a vulnerability**.

Please don't open a public issue or post details in Discussions.

A useful report includes:

- what you found and where (a file and line, or a section of a design doc)
- how to reproduce it, if you can
- what you think an attacker could do with it

## What matters most here

- Store credentials or signing keys ending up somewhere they shouldn't: logs, generated files, git history, or an AI agent's context.
- The MCP server letting an agent do something a person didn't approve, such as uploading a build or changing store settings.
- Templates or downloaded recipes being used to slip code into someone's app.

How credentials are meant to be handled is described in [docs/release.md](docs/release.md#credentials) and [docs/design.md](docs/design.md#what-the-agent-is-allowed-to-do). If you see a hole there, report it the same way. If it's a disagreement about the approach rather than something exploitable, a public Discussion is fine.

## Supported versions

Nothing has been released yet.
