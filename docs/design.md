# Design

> Status: **proposal, partly built**. Project detection, `sailyard.yaml` parsing, the store check and the first part of the UI kit work today (`sailyard init`, `check`, `doctor` and `ui init`). Everything else on this page is still a plan. The questions we haven't answered are at the end. Comments are welcome in Discussions or as PRs to this file.

## The problem

AI coding agents are now good at writing the code for a mobile app screen. What they're bad at is everything around the code that a store reviewer, a lawyer or a user actually notices:

- **The UI drifts.** Every screen the agent writes picks its own colours, spacing and button styles. After twenty screens the app looks like twenty apps.
- **The legal side gets skipped.** The agent adds an analytics SDK, a camera feature and Google sign-in, and nobody updates the privacy policy. Often there wasn't one to begin with.
- **Store rules come up at review time.** Missing permission descriptions, no way to delete an account, a privacy form that doesn't match what the app does. You find out from a rejection email a week before launch.
- **Shipping is its own project.** Signing, version numbers, build numbers and upload keys have to be set up again for every framework.

These problems look the same whether the app is written in React Native, Flutter, SwiftUI or Jetpack Compose. Sailyard is one toolkit for all four.

## The core idea: one file that describes the app

Most of the problems above come from a single gap. The facts about an app (what data it collects, which permissions it asks for, how people sign in, where it's sold) live only in the code, spread across a dozen files. The privacy policy, the store forms, the permission texts and the review checklist each need those same facts, and none of them get updated when the code changes.

So the centre of Sailyard is a plain YAML file at the root of the project, `sailyard.yaml`. It records those facts in one place. People and AI agents both edit it. Everything else reads from it.

```yaml
# sailyard.yaml (format is a draft)
app:
  name: Pocket Garden
  framework: flutter                 # react-native | flutter | swiftui | compose
  ids:
    ios: com.example.pocketgarden
    android: com.example.pocketgarden
  publisher:
    name: Example Studio Ltd.
    country: TR
    privacy_contact: privacy@example.com
  links:
    website: https://example.com
    privacy_policy: https://example.com/privacy
    account_deletion: https://example.com/delete-account
  markets: [TR, EU, US]
  languages: [tr, en]
  audience:
    min_age: 13

accounts:
  sign_in: [email, google, apple]
  deletion: in_app

data:
  - type: email_address
    purposes: [account_management]
    linked_to_user: true
  - type: photos
    purposes: [app_functionality]
    leaves_device: false
  - type: crash_data
    purposes: [diagnostics]
    via: sentry

permissions:
  camera:
    reason:
      en: Take a photo of your plant so the app can identify it.
      tr: Uygulamanın bitkini tanıyabilmesi için fotoğrafını çek.

payments:
  in_app_purchases: true
  subscriptions: true

ads:
  networks: [admob]
  personalized: true      # needs a certified consent platform in the EEA, UK and Switzerland

tracking: false

ui:
  language: friendly      # one of the design languages in ui/languages.yaml
  accent: "#cf432c"        # optional: the brand colour the scales are built from
```

The data types will have their own vocabulary, mapped to the categories Apple uses for App Privacy details and the ones Google uses for the Play Data safety form. The two stores don't use the same categories, and keeping the mapping right is one of the main jobs of this project.

You won't have to write the file by hand. `sailyard init` reads the project and drafts it. It looks at dependency files (`package.json`, `pubspec.yaml`, `Podfile.lock`, `Package.resolved`, Gradle files) to find SDKs, and at `Info.plist`, `AndroidManifest.xml` and `app.json` to find permissions. An **SDK catalog** in this repository records which data well-known SDKs collect, with a link to the vendor's own documentation for every entry. Keeping that catalog accurate is a place where the community can help a lot.

## The four parts

| Part | What it gives you | Doc |
| --- | --- | --- |
| UI kit | Design tokens, fonts, icons, tab bars, illustrations, components and complete screens for all four frameworks, plus instruction files that teach AI agents to use them | [ui-kit.md](ui-kit.md) |
| Legal | Privacy policy, terms of use, KVKK and GDPR notices, and answers for the store privacy forms, all generated from the manifest | [legal.md](legal.md) |
| Store check | Catches the common causes of App Store and Google Play rejections before you submit | [store-check.md](store-check.md) |
| Release | Builds, signs, numbers and uploads, using each framework's own tools | [release.md](release.md) |

Next to these sits the [launch guide](launch-guide.md), which covers what can't be automated: developer accounts, testing tracks, store forms, ads and consent, and rollout. `sailyard check --launch` will turn it into a checklist for the project.

The parts are tied together through the manifest. Some examples:

- You add a camera feature. `sailyard check` notices the camera permission in the native project, sees that the manifest has no reason text for it, and tells you. Once you add the reason, the same text goes into `Info.plist`, into the permission primer screen from the UI kit, and into the privacy policy.
- The manifest says users can sign in. The check then expects an account deletion path, and the UI kit has a ready-made delete-account screen that satisfies it.
- `sailyard release` runs the check first and stops if there's an error.

## How you use it

There are two ways in: a CLI for people and CI, and an MCP server for AI agents. Both run the same code.

### CLI

```
sailyard init                 detect the framework and draft sailyard.yaml
sailyard check                run store-readiness rules (text, JSON or SARIF output)
sailyard legal build          generate legal documents into ./legal
sailyard legal forms          answers for App Store privacy details and Play Data safety
sailyard ui init              add design tokens, a theme, buttons, a tab bar and icons
sailyard ui add <name>        copy a component or screen into the project
sailyard ui diff              compare copied components with the current upstream version
sailyard agents               write or refresh AGENTS.md and the other instruction files
sailyard version bump         update version and build numbers in every native file at once
sailyard release ios|android  build, sign and upload
sailyard doctor               check the local toolchain
sailyard mcp                  start the MCP server (stdio)
```

Today `init`, `check`, `doctor`, `ui init`, `ui languages` and `ui preview` work. The rest are planned.

The CLI is written in Go and ships as a single binary with no runtime to install: through Homebrew, as a direct download, and through npm (as platform-specific binaries, the way esbuild is distributed), so `npx sailyard` also works. See [Performance](#performance) for why.

### MCP server

`sailyard mcp` exposes the same functions as tools to any agent that supports the [Model Context Protocol](https://modelcontextprotocol.io/). Claude Code, Codex, Grok Build, VS Code with Copilot, Devin Desktop and Antigravity all do. It's built on the official Go SDK. The tools cover: read and update the manifest, run the check, generate legal documents, list and add UI components. The design tokens, the component docs and the rule descriptions are also exposed as resources, so the agent can read them before it writes a screen.

Agents can also just run the CLI in a terminal. The MCP server exists so that agents get structured results instead of having to parse terminal output, and so that what an agent may do is decided by us, not guessed.

### What the agent is allowed to do

AI agents will be calling Sailyard, so the line has to be clear:

- Through MCP, agents can **read** everything and **write** to the manifest, to generated legal files and to UI files in the project.
- Agents **cannot** upload builds, submit for review, or change anything in App Store Connect or Google Play through MCP. Those commands exist only in the CLI, and when it's run interactively it asks for confirmation.
- Store credentials and signing keys never go through the MCP server and never appear in its output. The CLI reads them from environment variables or the system keychain at the moment it needs them (see [release.md](release.md#credentials)).

## What's in this repository

```
cmd/sailyard              the CLI and MCP server (Go)
internal/manifest         sailyard.yaml schema (JSON Schema) and parser
internal/check            the rule engine
internal/detect           framework, permission and SDK detection
rules/                    store check rules, one file per rule
sdk-catalog/              known SDKs and the data they collect, with sources
legal/                    templates, per jurisdiction and language
ui/tokens                 design tokens and the generators for each platform
ui/react-native  ui/flutter  ui/swiftui  ui/compose
agents/                   templates for AGENTS.md and the pointers other agent tools need
examples/                 one sample app per framework, created with each framework's own generator
testdata/projects/        small hand-written projects, a passing and a failing one per framework, for tests
docs/
```

Directories are created when there's something to put in them.

## Performance

Speed matters in two very different places, and we treat them separately.

**The tool itself.** AI agents will call `sailyard` many times in one session, after almost every change. A command that takes a second to start is a second the agent and the person both wait, again and again. So the CLI and the MCP server are written in **Go**:

- Startup takes milliseconds. A Node CLI spends noticeably longer loading its runtime and modules before it does any work.
- It ships as one static binary. A Flutter or Swift developer doesn't need to install Node to use it.
- It can be built for macOS, Linux and Windows from any machine.
- It's easier to contribute to than Rust. Rust might be a little faster, but for this work (reading a few hundred small files, parsing them, applying rules) nobody would notice the difference, and fewer people could help.

Most contributions won't touch Go at all. Rules, the SDK catalog, legal clauses and UI recipes are data files or code in each framework's own language.

Targets. The startup and sample-app times are checked today by `SAILYARD_PERF=1 go test -run TestPerformance ./cmd/sailyard`:

| What | Target |
| --- | --- |
| `sailyard --version`, cold | under 20 ms |
| `sailyard check` on the sample apps | under 2 s |
| `sailyard check` on the largest test project | under 10 s |
| MCP server memory when idle | under 50 MB |

Detection never descends into `node_modules`, `Pods`, `build`, `.dart_tool` or `.gradle`. Lockfiles are read instead.

**What ends up in your app.** UI recipes are written in each framework's own language (TypeScript, Dart, Swift, Kotlin), because nothing else can run there. Their speed depends on how they're written, so every recipe has a budget that's measured in CI:

- **React Native:** animations and gestures run on the UI thread (Reanimated), long lists are virtualised, a component doesn't re-render when unrelated state changes, and tab bars use native tabs where the platform offers them.
- **Flutter:** no dropped frames in profile mode on a mid-range Android device, and `const` constructors wherever possible.
- **SwiftUI and Compose:** no heavy work on the main thread. In Compose, parameters are stable so recomposition can be skipped.
- **Assets:** icons are vectors, fonts are subset to the scripts the app's languages need (Latin Extended covers Turkish), and every illustration has a file-size limit. CI reports how much each recipe adds to the app's size.

## Licensing

Everything in the repository is under [MIT No Attribution](../LICENSE) (MIT-0): code, docs, UI recipes, illustrations and legal templates alike. Anyone can use, copy, change and ship any of it, without having to mention Sailyard anywhere, including inside their app or on their privacy policy page.

Third-party material that the tool fetches for you, such as fonts and icon sets, keeps its own licence. The [UI kit](ui-kit.md) lists those licences.

## Open questions

- **Manifest format.** YAML is easy to read and easy for agents to edit. Is it worth also accepting TypeScript or JSON, as `app.config.ts` does in Expo?
- **Where the manifest's facts come from.** How much should `sailyard check` trust the manifest, and how much should it trust what it finds in the code? Our current answer: the code wins, and any disagreement is reported.
- **Offline use.** Recipes, rules and templates are embedded in the binary so everything works offline. Is that enough, or do we need a registry that can be updated between releases?
