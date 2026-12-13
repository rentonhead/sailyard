# Contributing to Sailyard

Thanks for taking a look. Sailyard is at an early stage. The store check works, and most of the rest is still design, so the most useful help right now is telling us where the design is wrong, and adding rules and SDKs.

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

## Working on the code

You need [Go](https://go.dev/dl/) 1.26 or newer and nothing else.

```
go build ./...
go test ./...
gofmt -l .        # should print nothing
go vet ./...
```

`SAILYARD_PERF=1 go test -run TestPerformance ./cmd/sailyard` checks the startup and check-time targets.

Where things are:

| Path | What |
| --- | --- |
| `cmd/sailyard` | the CLI |
| `internal/detect` | reads the project: framework, app IDs, permissions, SDKs |
| `internal/manifest` | parses and validates `sailyard.yaml`, and writes the first draft |
| `internal/check` | the rules' logic and the text, JSON and SARIF output |
| `rules/` | one YAML file per rule: title, severity, source and fix |
| `sdk-catalog/sdks.yaml` | the SDKs Sailyard recognises |
| `ui/languages.yaml`, `ui/icons.yaml` | the design languages and the icon map |
| `internal/ui` | colour scales, themes, and the code written for each framework |
| `testdata/projects` | small hand-written projects, a passing and a failing one per framework |

**Adding a rule.** Write `rules/<id>.yaml` with the source page and the date you read it, add a function to `internal/check` and register it under the same id, then make the failing test projects break it and update the expected lists in `internal/check/check_test.go`. The passing projects must stay clean.

**Checking generated code.** `go test ./...` skips the compile checks of the UI kit's output by default. `SAILYARD_SWIFT=1` type-checks the SwiftUI files with Xcode's `swiftc`, and `SAILYARD_NODE_MODULES=/path/to/node_modules` type-checks the React Native files with `tsc` (the folder needs `typescript`, `react-native` and `@types/react`). After changing a template, run `go test ./internal/ui/emit -update` and read the diff of the golden files.

**Adding a design language.** Add an entry to `ui/languages.yaml`; the comment at the top explains each field. The tests build it with its own accent and 300 others and check every text and background pair for contrast in light and dark mode. Run `sailyard ui preview` and look at both modes before you open the PR. [How the colours are built](docs/color.md) explains what the generator does with your choices.

**Adding an icon.** Add a line to `ui/icons.yaml` with the glyph name in every set, and check each name against the set itself. SF Symbols names must exist in iOS 17.

**Adding an SDK.** Add an entry to `sdk-catalog/sdks.yaml` with its package names. If you add what data it collects, link the vendor's page for every claim.

Rules we follow:

- The CLI and MCP server are written in Go. UI recipes are written in each framework's own language and built with its own tooling.
- Any change that adds behaviour comes with tests. A UI recipe comes with light and dark screenshots for every framework it supports.
- Every store check rule links the Apple or Google page it's based on and records the date someone last checked that page.
- An integration with an outside service, such as App Store Connect or Google Play, isn't finished until it has been run against the real service. The PR says how it was tested.
- Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/), so changelogs can be generated from them.

## Code of conduct

Everyone taking part follows the [Code of Conduct](CODE_OF_CONDUCT.md).

## Security issues

Please don't report security problems in public issues. [SECURITY.md](SECURITY.md) explains how to report them privately.
