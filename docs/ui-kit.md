# UI kit

> Status: **proposal**.

The goal isn't one more component library. It's to make an AI agent produce screens that look like they belong to the same app, in whichever of the four frameworks the app uses, without anyone pasting colour codes into prompts.

What's in it:

1. **Design tokens**: colours, type, spacing and so on, defined once.
2. **Fonts**: a few tested pairings of free, openly licensed fonts, or the system font.
3. **Icons**: one icon vocabulary that maps to the right glyphs on each platform.
4. **Components**: building blocks for each framework, including navigation (tab bar, header, segmented control), styled by the tokens.
5. **Illustrations**: a detailed, consistent set for onboarding, empty states, errors and permission prompts, recoloured from the tokens.
6. **Screens**: complete, working screens for the flows almost every app needs.
7. **Agent instructions**: short files that tell the agent what exists and what the rules are.

## Copied into your project, not installed

Components and screens are copied into the project as source code, the way shadcn/ui works on the web, instead of being pulled in as a package dependency:

```
sailyard ui add button
sailyard ui add delete-account-screen
```

We think this suits AI-assisted development better than a library:

- The agent can open the code it's using. It doesn't have to guess at a package's API from its training data, which may be out of date.
- When a screen needs to look slightly different, the agent changes the copy. No forking, no wrapper components.
- There's no runtime dependency whose version has to be kept in step across four ecosystems.

The cost is that updates don't arrive automatically. `sailyard ui diff` shows what changed upstream since you copied a file, and the agent or the person decides what to take.

## Design tokens

Tokens are written in the [Design Tokens Community Group format](https://www.designtokens.org/tr/2025.10/), whose first stable version (2025.10) came out in October 2025, and stored in `ui/tokens/`. There are three tiers:

| Tier | Example | Who uses it |
| --- | --- | --- |
| Base | `color.green.600`, `space.4` | only the semantic tier |
| Semantic | `color.surface.default`, `color.text.muted`, `color.action.primary` | components and screens |
| Component | `button.primary.background` | a single component, rarely needed |

Components and screens only reference the semantic tier. Changing a brand colour then means changing a single base token.

Categories: colour (with light and dark values for every semantic token), typography, spacing, corner radius, elevation and shadow, motion (duration and easing), opacity, and state layers for pressed, focused and disabled. There are also accessibility tokens: minimum touch target, focus ring, and the contrast pairs the generator checks.

```json
{
  "color": {
    "text": {
      "default": {
        "$type": "color",
        "$value": "{color.neutral.900}"
      }
    }
  },
  "space": {
    "4": { "$type": "dimension", "$value": { "value": 16, "unit": "px" } }
  }
}
```

Dark values live in a separate token set, and the format's Resolver module describes which set applies in which mode. High contrast and brand variants can be added the same way.

The generator turns the tokens into what each platform expects:

| Platform | Output |
| --- | --- |
| React Native | a typed TypeScript theme object and a `useTheme()` hook |
| Flutter | `ThemeData` plus a `ThemeExtension` for tokens Material doesn't have |
| SwiftUI | `Color` and `Font` extensions, asset catalog colours for light and dark mode, and an environment value for spacing |
| Compose | a `MaterialTheme` colour scheme and typography, plus a `CompositionLocal` for the rest |

One rule for the generator: **values are shared, behaviour is not**. Spacing and colour are the same everywhere. Elevation, motion curves and press feedback follow each platform. A button on iOS dims when pressed, and on Android it shows a ripple. Making both behave the same would make both feel wrong.

## Fonts

**The default is the system font.** It's what makes an iOS app feel like iOS and an Android app feel like Android, and it adds nothing to the app's size. On Apple platforms that means using the system font APIs (`Font.system` in SwiftUI). Apple's licence only allows the downloadable SF Pro files to be used for design mock-ups, so they can't be bundled into an app or used on Android or the web ([Apple fonts](https://developer.apple.com/fonts/)).

For apps that want their own voice, the kit offers pairings of free fonts. Every font below is under the [SIL Open Font License 1.1](https://openfontlicense.org/open-font-license-official-text/), and Google Fonts lists Turkish among its supported languages (checked 2026-12-13):

| Pairing | Headings | Body | Feels |
| --- | --- | --- | --- |
| Neutral | Inter | Inter | clean, gets out of the way |
| Modern | Plus Jakarta Sans | Inter | a bit of character in the headings |
| Friendly | Nunito | Figtree | rounded, warm |
| Editorial | Lora | Source Sans 3 | reading apps, journals |
| Technical | IBM Plex Sans | IBM Plex Sans + JetBrains Mono for numbers and code | dashboards, developer tools |

Other fonts in the catalog: Manrope, DM Sans, Rubik, Work Sans, Outfit, and Noto Sans for apps that need many scripts.

`sailyard ui fonts add <name>` does the tedious parts:

- It copies only the weights the theme actually uses.
- It subsets the files to the scripts needed by the languages in `sailyard.yaml`. Latin Extended covers Turkish.
- It wires the font into the theme with Dynamic Type and Android font scaling still working.
- It adds the font's copyright notice and the OFL text to the app's open-source licenses screen. The OFL allows bundling fonts in commercial apps, but every copy has to carry the notice and the licence text, and the [OFL FAQ](https://openfontlicense.org/ofl-faq/) (1.20) recommends listing them on an about or licenses screen in mobile apps.
- It reads each font's `OFL.txt` first. If a font declares a Reserved Font Name, a modified version has to be renamed (OFL condition 3), so the tool won't subset that font without renaming it.

## Icons

Screens never name an icon from a specific set. They use a **semantic name** (`icon.settings`, `icon.delete`, `icon.share`, `icon.camera`…), and an icon map turns it into the right glyph for the project. v0.1 aims for about 120 names, covering what most apps need.

The default glyphs per framework:

| Framework | Default | Why |
| --- | --- | --- |
| SwiftUI | SF Symbols | Native, and they match the size and weight of the text around them |
| Compose | Material Symbols | Android's docs now recommend downloading Material Symbols as vector drawables instead of the old Compose icon library, which is no longer maintained and can slow builds ([source](https://developer.android.com/develop/ui/compose/graphics/images/material)) |
| React Native, Flutter | Phosphor | One open set that looks the same on both platforms, with six weights |

A project can switch the set in `sailyard.yaml`. The options we plan to support:

| Set | Icons | Licence | Notes |
| --- | --- | --- | --- |
| [Phosphor](https://phosphoricons.com/) | 1,512 in each of six weights | MIT | Official Flutter and Swift packages |
| [Lucide](https://lucide.dev/) | about 2,180 | ISC (icons from Feather stay MIT) | Official React Native package |
| [Tabler](https://tabler.io/icons) | about 6,950 (outline and filled) | MIT | |
| [Material Symbols](https://developers.google.com/fonts/docs/material_symbols) | three styles, variable fill, weight, grade and size | Apache-2.0 | |
| SF Symbols | | Apple's licence | Only for apps on Apple platforms, and never in app icons or logos ([Xcode and Apple SDKs Agreement](https://www.apple.com/legal/sla/docs/xcode.pdf), 2.10) |

We don't install a whole icon package or icon font. `sailyard ui add` copies only the icons the project's screens use, as vector code or drawables. That keeps the app small, and an agent can see in one file exactly which icons exist.

## Navigation

Tab bars are where "native" shows most, so the rule here is simple: **use the platform's own tab bar wherever one exists**, and don't draw our own.

| Framework | Tab bar | What you get |
| --- | --- | --- |
| SwiftUI | the system `TabView` | Built with the iOS 26 SDK, it gets Liquid Glass automatically: the bar floats above the content, can shrink on scroll, and has a search tab role. The compatibility switch that kept the old look is ignored for apps built for iOS 27 or later ([Apple](https://developer.apple.com/documentation/technologyoverviews/adopting-liquid-glass)) |
| Compose | Material 3 `NavigationBar`, or `NavigationSuiteScaffold` | `NavigationSuiteScaffold` switches between a bar and a rail based on window size, which matters on tablets and foldables ([Android](https://developer.android.com/develop/ui/compose/layouts/adaptive/build-adaptive-navigation)) |
| React Native (Expo Router) | `NativeTabs` | The platform's own tab bar, including Liquid Glass on iOS 26+. Stable since SDK 58. At most five tabs on Android, no nested native tabs, and tabs can't be added or removed at runtime ([Expo](https://docs.expo.dev/router/advanced/native-tabs/)) |
| React Native (React Navigation) | [react-native-bottom-tabs](https://oss.callstack.com/react-native-bottom-tabs/) | Real native tabs as a drop-in replacement for JavaScript tabs. No web support |
| Flutter | `NavigationBar` on Android, `CupertinoTabBar` on iOS | Flutter draws its own widgets, so it doesn't pick up Liquid Glass by itself. Whether the recipe should imitate it is an open question below |

Besides the tab bar, the navigation set for v0.1 includes a header (navigation bar / top app bar) and a segmented control, built the same way. Tab icons come from the icon map, and every tab has an accessibility label and badge support.

## Illustrations

AI-built apps tend to have the same two empty states: a grey icon, or nothing. The kit includes a set of **detailed illustrations** in one consistent style, which can be recoloured with the app's tokens.

**What's in the set.** About 24 scenes are planned, and v0.1 has at least 12:

| Group | Scenes |
| --- | --- |
| Onboarding | welcome, working together, staying notified |
| Empty states | no items yet, no search results, no messages, no notifications, empty cart |
| Errors | offline, something went wrong, not found, update required, maintenance |
| Success | all done, payment complete |
| Permission primers | camera, photos, location, notifications, contacts |
| Account | welcome back, account deleted |

**Style.** Detailed flat vector. Each scene has a foreground, middle and background, with small props and plenty to look at, but no raster texture. Light always comes from the same side, each colour has two or three shades, and people come in a range of skin tones and body types. There's **no text inside the artwork**, so every scene works in every language.

**Colour comes from the tokens.** Every fill uses a named role (`brand`, `brand-soft`, `accent`, `neutral-100` to `neutral-900`, `skin-1` to `skin-5`) instead of a fixed colour. The generator recolours the scenes for the app's theme, produces the dark-mode version and checks contrast against the background tokens. Change the brand colour, and every illustration follows.

**One source, every platform.** The source files are SVG, kept to the subset that Android's VectorDrawable can represent ([Android docs](https://developer.android.com/studio/write/vector-asset-studio)):

- no filter effects (shadows and blur are drawn as shapes)
- no text, no pattern fills, no blend modes, no dashed strokes
- strokes centred on the path
- no general masks, only one clip path per group
- gradients are fine

The same file then becomes a component in React Native and Flutter, a vector asset in the SwiftUI asset catalog, and a VectorDrawable in Compose. Google recommends keeping vector drawables at 200×200 dp or smaller, so large illustrations on Android are rendered to WebP at build time from the same source. Every file must stay within a size and path-count budget, which CI checks.

**Motion.** A few scenes, such as onboarding and success, also get Lottie versions. The players are open source on every platform: lottie-ios, lottie-android (including Compose) and lottie-react-native are Apache-2.0, and Flutter's `lottie` package is MIT. We'll ship them in the [dotLottie](https://dotlottie.io/) format, which can carry themes, so the animated versions can follow the tokens as well.

**Licence.** Like the rest of the repository, the illustrations are MIT-0: free to use in any app, with no attribution. Material from other sets can only come in if its licence allows the same. Open Peeps and Humaaans are CC0, so they would. unDraw is free to use, but its licence doesn't allow its assets to be redistributed as a collection or built into a similar service ([licence](https://undraw.co/license)), so it can't be a source.

**Who draws them.** For the style to hold together, the core set should come from one illustrator, working from a written style guide and a template file with the layer and colour-role names already set up. After that, contributions follow the guide and are reviewed by a design maintainer. Every new scene needs a light and a dark render.

## Components

The first set is deliberately small:

`Button` · `Text` (type scale) · `TextField` · `Card` · `ListRow` · `SwitchRow` · `Sheet` · `Dialog` · `Toast` · `Avatar` · `EmptyState` · `Skeleton`

Each one has a short behaviour spec in `ui/specs/`: its states, its accessibility role and label rules, its minimum size, and how it differs by platform. Every framework's version is tested against the same spec. The visual check is a light and dark screenshot for each state. The behaviour checks cover the accessibility role, the touch target size and what happens when it's disabled. We don't compare pixels across platforms, because they're supposed to differ.

## Screens

This is the part that probably saves the most time. Each screen is complete and working, connected to the manifest where that matters:

| Screen | Why it's here |
| --- | --- |
| Onboarding | Almost every app has one, and AI-generated ones are usually three slides of filler text |
| Sign in / sign up | Email plus the social providers listed in the manifest |
| Settings | Grouped list, links to the legal documents, app version |
| Delete account | The stores expect a way to delete your account if the app lets you create one. See [store-check.md](store-check.md) |
| Permission primer | Explains why the app needs a permission before the system dialog appears, using the reason text from the manifest |
| Paywall | Subscription options with the required details shown clearly |
| Legal document viewer | Shows the privacy policy and terms generated by `sailyard legal build` inside the app |
| Empty, error and offline states | So that agents stop leaving them out. They use the illustration set |
| Open-source licenses | Lists the licences of bundled fonts and libraries, which the OFL and most open-source licences ask for |

## Agent instructions

`sailyard agents` writes a short block of rules into the files the project's AI tools read. It only ever touches its own block, which is marked with comments, and leaves the rest of each file alone.

The main file is **AGENTS.md**. It's an open format now stewarded by the Agentic AI Foundation under the Linux Foundation, and most coding agents read it directly: Codex, GitHub Copilot's cloud agent, Grok Build (formerly Cursor), Devin Desktop (formerly Windsurf), Antigravity and others ([agents.md](https://agents.md/)). For the tools that don't read it, or read something else first, we add a pointer rather than a second copy:

| Tool | What `sailyard agents` does |
| --- | --- |
| Claude Code | Claude Code reads `AGENTS.md` only when there's no `CLAUDE.md`. If there is one, we add an `@AGENTS.md` import line to it ([docs](https://code.claude.com/docs/en/memory)) |
| GitHub Copilot | The cloud agent, the CLI and code review read `AGENTS.md`. Some chat surfaces only read `.github/copilot-instructions.md`, so we write a short copy there ([docs](https://docs.github.com/en/copilot/reference/custom-instructions-support)) |
| Gemini CLI | It reads `GEMINI.md` by default, so we print the one-line setting that makes it read `AGENTS.md` too. Its successor, Antigravity CLI, reads `AGENTS.md` directly |

The rules themselves, roughly:

- Components live in this folder. Use them instead of writing new buttons and fields.
- Never write colours, font sizes or spacing as literal values. Use the theme. Icons come from the icon map, not from a new icon package.
- Every screen handles its loading, empty and error states.
- When you add a permission, an SDK or a new kind of user data, update `sailyard.yaml` and run `sailyard check`.

The block is short on purpose. Long instruction files get ignored by agents and by people.

The full docs go to agents in two other forms: as MCP resources, and as an [llms.txt](https://llmstxt.org/) file on the docs site for tools that read that.

## Performance budgets

Each recipe has to meet the per-framework budget described in [design.md](design.md#performance), and CI measures it. A recipe that looks right but drops frames, or adds a megabyte to the app, isn't finished.

## How we'll know it works

Screenshots show that a component looks right. They don't show that an agent will use it. So the kit gets an evaluation set: a handful of real tasks such as "add a settings screen with account deletion" or "add a profile photo picker". Each task is run by several coding agents on the sample apps, with and without the kit. We measure two things: whether `sailyard check` passes, and how many hard-coded colour and size values end up in the result.

## Open questions

- Should React Native recipes assume a styling approach (StyleSheet, NativeWind, Tamagui, Unistyles), or ship plain `StyleSheet` versions only? Plain is the most portable. NativeWind is what many agents already reach for.
- For Expo projects, should some recipes use [Expo UI](https://docs.expo.dev/versions/latest/sdk/ui/), which renders the real SwiftUI and Compose components, instead of drawing them in React Native?
- Flutter: Material widgets with Cupertino adjustments, or fully adaptive widgets? A mix of both has burned teams before.
- Flutter on iOS 26+: should the tab bar and sheets imitate Liquid Glass? Blur is expensive, and an imitation that's slightly off can look worse than an honest Cupertino bar.
- Illustrations: commission the core set (which needs funding or a sponsor), or start from CC0 material and redraw it in our style?
- SwiftUI and Compose are already native. Is a thin layer of styles and modifiers enough there, rather than full components?
- How much should screens assume about navigation and state management, given that each framework has several popular choices?
