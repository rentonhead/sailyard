# Sailyard

**Build once. Ship everywhere.**

Sailyard is an open-source toolkit for the parts of mobile app development that AI coding agents usually get wrong: consistent UI, privacy policies and store forms, store review rules, and the release process. It's meant to work the same way whether the app is written in React Native, Flutter, SwiftUI or Jetpack Compose.

> [!IMPORTANT]
> **Early days.** Two pieces work. `sailyard init` and `sailyard check` read React Native (including Expo), Flutter, SwiftUI and Jetpack Compose projects and run 16 checks. `sailyard ui init` writes a theme in one of five design languages, with buttons in five variants, text fields, list rows, tags and a tab bar. The other components, the legal documents, releasing and the MCP server are still design documents. Nothing has been released yet, so for now you build it from source.

## Why

Agents like Claude Code, Codex and Grok Build (formerly Cursor) can now write a decent mobile screen in a minute. The trouble is everything around the screen:

- After twenty generated screens, the app has twenty slightly different button styles.
- The agent adds an analytics SDK and Google sign-in, and the privacy policy (if there is one) still says the app collects nothing.
- The store rejects the build a week before launch: a missing camera permission description, no way to delete an account, a Data safety form that doesn't match the code.
- Releasing means working out signing, build numbers and upload keys again for each framework.

None of these problems is hard on its own. What's hard is keeping them all in step while code changes several times an hour. Sailyard puts the facts about the app into one file and builds everything else from it.

## How it works

At the root of the project sits `sailyard.yaml`. It says what data the app collects, which permissions it asks for and why, how people sign in, and where the app is sold. People and agents both keep it up to date, and `sailyard init` drafts the first version by reading the project.

Everything else reads from that file:

| Part | What you get |
| --- | --- |
| **UI kit** | Design tokens, components, tab bars, an icon set, free font pairings, detailed illustrations and complete screens (onboarding, sign-in, settings, account deletion, paywall…) for all four frameworks. All of it is copied into your project so the agent can read and change it, plus instruction files that teach the agent to use it. [More](docs/ui-kit.md) |
| **Legal** | Privacy policy, terms of use, the KVKK disclosure notice and an EU privacy section in Turkish and English, the App Store privacy details and a Google Play Data safety CSV, all generated from the manifest. A starting point for review, not legal advice. [More](docs/legal.md) |
| **Store check** | `sailyard check` catches the common App Store and Google Play rejection causes before you submit. Every rule links the Apple or Google page it comes from. [More](docs/store-check.md) |
| **Release** | One `sailyard release` command for all four frameworks: version numbers, signing, building with the framework's own tools, and uploading to TestFlight or a Play track. [More](docs/release.md) |
| **Launch guide** | Everything between "the app works" and "the app is live": developer accounts, testing tracks, store forms, ads and consent, promotion, staged rollout. [More](docs/launch-guide.md) |

AI agents reach all of this through an MCP server (`sailyard mcp`) or by running the CLI. Agents can read anything and edit the manifest, the legal files and the UI code. They can't upload builds or change store settings. Those actions need a person.

The CLI is written in Go and ships as a single binary, because agents call it constantly and every millisecond of startup is paid again and again. On a laptop it starts in about 10 ms and checks a project in well under a second. See [docs/design.md](docs/design.md#performance).

## Try it

You need [Go](https://go.dev/dl/) 1.26 or newer.

```
git clone https://github.com/rentonhead/sailyard
cd sailyard
go build -o sailyard ./cmd/sailyard

./sailyard init path/to/your/app     # drafts sailyard.yaml from the project
./sailyard check path/to/your/app    # runs the checks
```

`init` never overwrites an existing `sailyard.yaml`. It fills in what it can find (app IDs, permissions and their texts, known SDKs) and leaves the rest empty for you, so the first `check` points at what's missing. Part of a run on a React Native project:

```
error play.target-api-level
  targetSdk is 35. Google Play needs 36 or higher.
  at android/build.gradle:3
  Fix: Set targetSdk to 36 or higher and test the app against the behaviour changes of each Android version in between.
  Target API level requirements for Google Play apps, https://support.google.com/googleplay/android-developer/answer/11926878 (checked 2026-12-13)

warning manifest.sdk-undeclared
  Mixpanel, from mixpanel-react-native, collects data, but no data entry has via: mixpanel.
  at package.json
  Fix: Record what the SDK does in sailyard.yaml, so the privacy policy and store forms include it.
```

Other useful commands:

- `sailyard check --format json` for scripts and agents, `--format sarif` for GitHub code scanning. The exit code is 1 when there are errors.
- `sailyard check --rules` lists every rule with the Apple or Google page it's based on and the date that page was last checked.
- `sailyard doctor` shows what Sailyard found in a project, which helps when a result looks wrong.
- `sailyard ui languages` lists the design languages, `sailyard ui preview > preview.html` shows them side by side, and `sailyard ui init` writes the theme into the project. See [the UI kit](docs/ui-kit.md#whats-built).

In a monorepo, point it at the app's folder. If you point it at the root, it lists the folders that look like apps.

## Frameworks

React Native (including Expo), Flutter, SwiftUI and Jetpack Compose, all four from the first version. The [roadmap](ROADMAP.md) explains why we're not doing them one at a time, and how we keep that manageable.

## Reading order

1. [Design](docs/design.md): the manifest, the CLI, the MCP server, performance
2. [UI kit](docs/ui-kit.md) and [how the colours are built](docs/color.md)
3. [Legal](docs/legal.md)
4. [Store check](docs/store-check.md)
5. [Release](docs/release.md)
6. [Launch guide](docs/launch-guide.md)
7. [Landscape](docs/landscape.md): what already exists and how this differs
8. [Roadmap](ROADMAP.md)

## Getting involved

Right now the most useful thing is an opinion, especially from someone who has shipped mobile apps:

- Has a store rejected your app for something a tool could have caught? Tell us what it was.
- Do you know one of the four frameworks well enough to own its part of the UI kit?
- Are you a lawyer who works on KVKK or GDPR and would review a handful of clauses?

Start a thread in [Discussions](../../discussions), or read [CONTRIBUTING.md](CONTRIBUTING.md) first.

## Package names

The CLI is planned as `sailyard` on npm and Homebrew. **Nothing has been published yet**, so don't install anything under that name until this README says it has been released. The UI kit is copied into your project by the CLI, so it won't need packages of its own.

## License

[MIT No Attribution](LICENSE). Use any of it however you like, in any app, commercial or not, without mentioning Sailyard.
