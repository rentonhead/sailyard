# Contributing to Sailyard

Thanks for taking a look. Sailyard is still at the design stage, so contributing here doesn't look like it will in a year. There's no code to fix yet. What we need right now is people telling us where the design is wrong.

## What helps most right now

**Review the design docs.** Start with [docs/design.md](docs/design.md). If something looks wrong, open a thread in [Discussions](../../discussions). The most useful comments are concrete, along the lines of "this breaks when X, we ran into it at work". Disagreeing is fine and expected.

**Send pull requests against the docs.** Wrong facts, unclear explanations, alternatives we didn't consider, typos. Keep PRs small. Three small PRs get merged faster than one large one.

**Tell us how you do it today.** Did a store reject your app for something you didn't know about? Did an AI agent make a mess of your UI? Have you worked out how to write a privacy policy for an app with five SDKs in it? Those stories are what this project should be built around. A Discussion post describing your case is a real contribution.

**Bring your specialism.** We need people who know one of the four frameworks well: React Native, Flutter, SwiftUI or Jetpack Compose. We also need people who know App Store or Google Play review, and lawyers who work on privacy law. The legal templates especially can't be done well without them.

## Proposing larger changes

Some changes need a short written proposal before anyone writes code or rewrites a doc:

- changes to the app manifest format (`sailyard.yaml`)
- a new store check rule, or a change to an existing one
- any change to the wording of a legal template
- anything that touches credentials, signing, or what the MCP server is allowed to do

How it works:

1. If the idea is still rough, start a Discussion. Once it's concrete, open an issue with the **Proposal** template.
2. Explain the problem, what you'd do about it, and which alternatives you looked at and dropped.
3. Once there's rough agreement, send the change as a PR to the relevant doc. Accepted decisions get a short record under `docs/decisions/`. That folder will be created with the first accepted decision.

A week of arguing in an issue is cheaper than a month spent undoing code.

## When code starts landing

This section will grow as the code does. The rules we plan to follow:

- The CLI and MCP server are written in Go. UI recipes are written in each framework's own language and built with its own tooling.
- Any change that adds behaviour comes with tests. A UI recipe comes with light and dark screenshots for every framework it supports.
- Every store check rule links the Apple or Google page it's based on and records the date someone last checked that page.
- An integration with an outside service, such as App Store Connect or Google Play, isn't finished until it has been run against the real service. The PR says how it was tested.
- Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/), so changelogs can be generated from them.
- Versioning follows [Semantic Versioning](https://semver.org/). Until 1.0, minor versions may break things, and the changelog will say when they do.

## Sign-off (DCO)

We use the [Developer Certificate of Origin](https://developercertificate.org/) instead of a CLA. Sign your commits with `git commit -s`. This adds a `Signed-off-by` line, which says you have the right to submit the change under the project's license.

## Code of conduct

Everyone taking part follows the [Code of Conduct](CODE_OF_CONDUCT.md).

## Security issues

Please don't report security problems in public issues. [SECURITY.md](SECURITY.md) explains how to report them privately.
