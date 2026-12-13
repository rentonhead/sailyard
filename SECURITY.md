# Security policy

Sailyard will run on developers' machines and in CI, with access to App Store Connect keys, Google Play service accounts and Android signing keys. It also sits next to AI coding agents that can read files and run commands. We take security reports seriously, including reports about the design before there's code.

## Reporting a vulnerability

Please use GitHub's private vulnerability reporting:

1. Open the **Security** tab of this repository.
2. Click **Report a vulnerability**.

Please don't open a public issue or post details in Discussions.

A useful report includes:

- what you found and where (a file and line, or a section of a design doc)
- how to reproduce it, if you can
- what you think an attacker could do with it

We'll reply within five working days. If the report holds up, we'll agree a disclosure date with you. Unless you'd rather stay anonymous, we'll credit you in the advisory.

## Things we especially care about

- Store credentials or signing keys ending up somewhere they shouldn't: logs, generated files, git history, or an AI agent's context.
- The MCP server letting an agent do something a person didn't approve, such as uploading a build or changing store settings.
- Templates or downloaded recipes being used to slip code into someone's app.

How we plan to handle credentials is described in [docs/release.md](docs/release.md#credentials) and [docs/design.md](docs/design.md#what-the-agent-is-allowed-to-do). If you see a hole there, report it the same way. If it's a disagreement about the approach rather than something exploitable, a public Discussion is fine.

## Supported versions

Nothing has been released yet. Once releases start, security fixes will go to the latest minor version, and this section will list which versions are supported.
