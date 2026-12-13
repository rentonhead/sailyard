# Landscape

> Checked on 2026-12-13 against each project's own pages. Things in this space change monthly. If something here is out of date, a PR is very welcome.

Most of what Sailyard does already exists somewhere, in pieces. This page lists the pieces we know about, what each does well, and where Sailyard fits. Where a good tool already exists, our plan is to call it, not rebuild it.

## AI app builders

| Tool | What it produces |
| --- | --- |
| [Rork](https://rork.com/) | Native apps: SwiftUI for iPhone, Kotlin and Jetpack Compose for Android, React and Vite for web |
| [a0.dev](https://a0.dev/) | Apps built on Expo, with a web preview through react-native-web. It also handles store builds and upload |
| [Bolt](https://support.bolt.new/integrations/expo) | Uses Expo automatically for mobile apps. You test in Expo Go and build and submit with Expo's services |
| [FlutterFlow](https://flutterflow.io/flutterflow-changelog) | Visual builder for Flutter, with an AI agent and an MCP server for bringing your own coding agent (since May 2026). Its sister product [Dreamflow](https://dreamflow.app/) can export the full Flutter project |

These are complete environments: you build the app inside them. Sailyard works the other way round. It sits in your own project, next to whichever agent you use. The two can be used together: an app started in one of these builders and exported can still use Sailyard for the store check, the legal documents and the release.

## Context for coding agents

| Tool | What it does |
| --- | --- |
| [Expo MCP server](https://docs.expo.dev/eas/ai/mcp/) | Official remote MCP server for Expo projects: Expo docs, guided installs, Expo builds and workflows, TestFlight and Play crash and feedback data, cloud simulators. Needs an Expo account. Some tools need a paid plan or are billed by usage |
| [shadcn/ui MCP](https://ui.shadcn.com/docs/mcp) | Lets assistants browse, search and install components from shadcn registries |
| [AGENTS.md](https://agents.md/) | The shared instruction file most coding agents read. Sailyard writes into it rather than inventing its own format |
| [llms.txt](https://llmstxt.org/) | An informal proposal for a Markdown guide to a site written for LLMs. We'll publish one for our docs |

The Expo MCP server is the closest thing to what Sailyard's MCP server does, and the two don't overlap much. Expo's server knows Expo: its docs, its build service, its crash data. Sailyard's server knows about things that hold for any framework: store rules, privacy, the design system, and the app's manifest. An Expo project could reasonably have both.

## UI

| Project | Platforms | Model | License |
| --- | --- | --- | --- |
| [shadcn/ui](https://ui.shadcn.com/docs) | React (web) | Copied into your project from a registry. Anyone can host a registry | MIT |
| [React Native Reusables](https://github.com/founded-labs/react-native-reusables) | React Native / Expo | shadcn/ui for React Native, copied in. Uses NativeWind or Uniwind | MIT |
| [gluestack-ui](https://gluestack.io/ui/docs/home/overview/introduction) | React, Next.js, React Native | Copied in. Tailwind through NativeWind. Currently v5 | MIT |
| [Tamagui](https://tamagui.dev/) | React web and React Native | Library, style system and optimising compiler | MIT |
| [Expo UI](https://docs.expo.dev/versions/latest/sdk/ui/) | React Native (Expo) | The real SwiftUI and Jetpack Compose components, usable from React Native. Stable since SDK 56 | MIT |
| [shadcn_ui](https://pub.dev/packages/shadcn_ui) | Flutter | A port of shadcn/ui, as a package dependency | MIT |
| [forui](https://pub.dev/packages/forui) | Flutter | Minimal widgets for desktop and touch, as a package dependency | MIT |

None of these covers all four frameworks with one set of tokens, and none comes with full screens tied to store requirements, such as account deletion or permission primers. That gap is what Sailyard's UI kit is for. For React Native in particular, building our recipes on top of one of these (or on Expo UI, for a more native feel) instead of starting from bare primitives is a real option. See the [UI kit open questions](ui-kit.md#open-questions).

## Legal documents

| Tool | What it does |
| --- | --- |
| [Termly](https://termly.io/products/privacy-policy-generator/) | Hosted privacy policy generator, with a mobile app option for iOS, Android, React Native and Flutter |
| [iubenda](https://www.iubenda.com/en/privacy-and-cookie-policy-generator) | Hosted generator with an apps section aimed at store requirements, such as device IDs, push notifications and location |
| [App Privacy Policy Generator](https://github.com/nisrulz/app-privacy-policy-generator) | Free, open-source web app that produces a privacy policy and terms for Android, iOS and web apps. AGPL-3.0, so its code can't be reused in an MIT project |

All three start from a questionnaire someone fills in by hand. Sailyard's generator starts from the manifest and the SDK catalog. The documents live in the repository next to the code and get rebuilt when the code changes. It also covers KVKK, which most generators don't treat as a first-class case.

## Store compliance

| Tool | What it checks |
| --- | --- |
| [fastlane precheck](https://docs.fastlane.tools/actions/precheck/) | App Store Connect metadata only: placeholder text, mentions of other platforms, broken URLs, "free" claims on in-app purchases and the like |
| [Play Policy Insights](https://developer.android.com/studio/publish/insights) | Lint checks in Android Studio with policy guidance and links. Can run in CI. Google says it doesn't cover every policy |
| [Play Console pre-review checks](https://support.google.com/googleplay/android-developer/answer/14807773) | Run inside Play Console on each change before review: declarations, policy, crash rates |
| [Xcode privacy report](https://developer.apple.com/documentation/bundleresources/describing-data-use-in-privacy-manifests) | Combines the privacy manifests of the app and its SDKs into a PDF laid out like the App Store privacy labels. A summary, not a compliance check |

These are good, and they're each tied to one store, one stage or one framework. Sailyard's check runs on the project before anything is uploaded, covers both stores and all four frameworks, and compares what the manifest claims with what the code does. For Compose and other Android projects, running Play Policy Insights' lint as part of `sailyard check` is on the list.

## Build and release

| Tool | Notes |
| --- | --- |
| [Expo Build, Submit and Update](https://docs.expo.dev/eas-to-expo/) | Formerly EAS. The CLI is still `eas`. Hosted. `eas build --local` runs the build on your machine but still needs an Expo login |
| [fastlane](https://github.com/fastlane/fastlane) | MIT. Volunteer-maintained. Moving under the Mobile Native Foundation was approved in 2023 |
| [Codemagic](https://docs.codemagic.io/) | Hosted CI/CD for Flutter, React Native, native iOS and Android and others |
| [Bitrise](https://bitrise.io/pricing) | Hosted CI/CD. Self-hosted runners for macOS and Linux are available |
| [Appcircle](https://appcircle.io/self-hosted) | Mobile CI/CD with a self-hosted edition |
| [Xcode Cloud](https://developer.apple.com/xcode-cloud/) | Apple's own CI for Apple platforms. Developer Program membership includes 25 compute hours a month |
| [Shorebird](https://docs.shorebird.dev/code-push/faq/) | Code push for Flutter. Hosted service with open-source client parts |

Sailyard isn't a CI service and doesn't plan to become one. `sailyard release` is one command across four frameworks. It calls the framework's tools, or Expo's services and fastlane when a project already uses them, and adds the check, the version numbers and the upload.

## So what's actually new?

Taken one at a time, very little. The new part is the connection between them:

- **One manifest** that the UI kit, the legal generator, the store check and the release all read. When the agent adds an SDK, the policy, the store forms and the check all know about it.
- **Four frameworks** in the same tool with the same commands, instead of one tool per ecosystem.
- **Built for agents first**, through MCP and AGENTS.md, with clear limits on what an agent may do. It still works fine without any agent.
- **Open source and local.** MIT licensed, no account, nothing hosted that you have to trust with your keys.
