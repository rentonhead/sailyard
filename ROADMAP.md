# Roadmap

> Status: **proposal**. No dates yet. We'd rather publish dates once there are a few contributors and we know how fast things actually move.
>
> Some of weeks 1 and 2 below started early: the Go module, the performance tests, a first draft of the manifest format, detection for all four frameworks, the check engine with its first 16 rules, and the start of the UI kit: five design languages, generated themes for all four frameworks, buttons, a tab bar and an icon map. The sample apps made with each framework's own generator don't exist yet. The tests use small hand-written projects instead.

## Scope of the first version

v0.1 covers **all four parts** (UI kit, legal, store check, release) for **all four frameworks** (React Native/Expo, Flutter, SwiftUI, Jetpack Compose) from the start. That's a deliberate choice. Supporting one framework first and the rest later sounds safer, but it usually means the design quietly takes on the shape of the first framework, and the others never fit properly.

To make that workable, v0.1 is **wide and shallow**: every part works on every framework, but each part does fewer things than it eventually will. Breadth comes first and depth comes later.

## Phases

| Phase | What comes out of it |
| --- | --- |
| 0. Design review (now) | These docs, argued over in public. Framework maintainers found. |
| 1. Foundation | Monorepo and CI. Sample apps for all four frameworks. `sailyard.yaml` schema. `sailyard init` and `doctor`. |
| 2. v0.1 | The scope below. |
| 3. Depth | More rules, more screens, more legal jurisdictions and languages, store API checks, the illustration set completed. |
| 4. Public beta | Docs site, real apps using it, a stable manifest format. |
| 1.0 | Stable manifest format and CLI. |

## v0.1 and how we'll know it's done

Each item has a check that someone other than its author can run.

**Manifest and init**
- `sailyard init` detects the framework correctly in all four sample apps and in at least 10 open-source apps per framework, with no false detections.
- It finds at least 90% of the permissions and SDKs in a set of hand-labelled test projects.

**Store check**
- At least 25 rules. Each one links its Apple or Google source page, records the date that page was last checked, and has a passing and a failing test project for every framework it applies to.
- It finishes in under 2 seconds on the sample apps and under 10 seconds on the largest test project. Its output can be read as text, JSON or SARIF.
- The CLI starts cold in under 20 ms. The performance targets in [docs/design.md](docs/design.md#performance) are checked by the test suite.

**Legal**
- It generates a privacy policy, terms of use and a KVKK notice in Turkish and English, plus an EU (GDPR) privacy section. Every data type listed in the manifest appears in the generated policy, and a test checks this.
- Until a lawyer has reviewed a template, its output carries a visible "not reviewed by a lawyer" notice.

**UI kit**
- Tokens turn into a theme for all four frameworks.
- For every framework: 12 components, navigation (tab bar, header, segmented control), an icon map of about 120 names, 3 font pairings with automatic subsetting and licence notices, and 9 screens. Each has light and dark screenshots in CI and passes the accessibility checks (labels, touch target size, Dynamic Type / font scale).
- At least 12 illustrations in the shared style. They're recoloured from the tokens, have dark-mode versions, convert cleanly to every platform and stay within their size budgets.
- `sailyard agents` writes instruction files for the agent tools listed in [docs/ui-kit.md](docs/ui-kit.md#agent-instructions).
- The agent evaluation set is run and its results are published.

**Release**
- `sailyard release android --track internal` uploads from the React Native, Flutter and Compose sample apps to a test app on Google Play.
- `sailyard release ios --testflight` uploads from the React Native, Flutter and SwiftUI sample apps to TestFlight.
- Both run from the GitHub Actions templates.
- `sailyard version bump` keeps every version field in step for all four frameworks.

**Launch guide**
- The [launch guide](docs/launch-guide.md) covers App Store and Google Play from developer account to staged rollout, including ads and consent. Every statement links its source and shows the date it was checked.

**MCP**
- `sailyard mcp` works in at least three MCP clients.
- No MCP tool can upload a build or change store settings. A test checks this.

## First 30 days after the design review

**Week 1.** Close the design review: record decisions and update the docs. Set up the repo (Go module, linting, CI for macOS, Linux and Windows, performance benchmarks). Create the four sample apps with each framework's own generator. First draft of the manifest schema.

**Week 2.** `sailyard init` detection for all four frameworks. Check engine with SARIF output and the first 8 rules. First draft of the mapping from our data types to Apple's and Google's privacy categories, posted for review.

**Week 3.** Token generator for all four platforms. `Button`, `Text`, `TextField` and the tab bar in all four frameworks. Icon pipeline. Agent instruction templates. MCP server skeleton (official Go SDK) with the manifest and check tools.

**Week 4.** Legal template engine with the Turkish and English privacy policy and the KVKK notice (marked unreviewed). `release android` on the internal track. A public write-up of what worked and what didn't. Ask for maintainers for each framework.

## Risks

| Risk | Why it matters | What we do about it |
| --- | --- | --- |
| Too much scope: four parts across four frameworks is sixteen pieces of work | Big projects stall when every part is half-finished | Wide and shallow v0.1, copied-in recipes instead of four libraries to maintain, one maintainer per framework, and an explicit list of what's out of scope |
| Legal output is wrong, or treated as legal advice | People publish these documents as their own | Templates are built from clauses with sources, each clause records whether a lawyer has reviewed it, every output says what was assumed, and every document states clearly that it's a starting point |
| Store rules change | A rule that's out of date is worse than no rule | Every rule records its source and when it was last checked, re-checking is scheduled, and stale rules are flagged automatically |
| Agent tools change fast | Instruction file formats and MCP clients keep shifting | Instruction files are generated from one template, with a small adapter for each tool |
| The SDK catalog is inaccurate | It feeds the privacy policy and the store forms | Every entry must link the vendor's own documentation, and entries are re-checked |
| Too few maintainers | One person can't review Swift, Kotlin, Dart and TypeScript well | Invite maintainers by framework |
| The name | Someone else could take it on npm, GitHub or as a domain first | Reserve the GitHub organisation, the npm package name and a domain before the first release |
