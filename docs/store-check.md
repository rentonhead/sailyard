# Store check

> Status: **partly built**. The rules below were checked against Apple's and Google's own pages on 2026-12-13. They'll go out of date. Each rule records its source so it can be checked again. Which rules exist so far is listed [below](#whats-built).

`sailyard check` looks for the problems that most often get an app rejected or pulled from a store, and reports them before you submit. It reads `sailyard.yaml` and the native project files, then compares the two.

It can't promise your app will be approved. Reviewers use judgement, and a lot of what they look at can't be seen in a project folder. What it can do is catch the mechanical problems: a missing description, a missing link, a form that doesn't match the code. Those are the rejections that waste the most time, because they're easy to fix once you know about them.

## Rules are data

Each rule is a file in `rules/` with a fixed shape:

```yaml
id: apple.account-deletion
platforms: [ios]
severity: error                       # error | warning | info
title: Apps that let people create an account must let them delete it inside the app
source:
  title: App Store Review Guidelines
  url: https://developer.apple.com/app-store/review/guidelines/
  section: "5.1.1(v)"
  checked: "2026-12-13"
fix: Add a way to delete the account and its data inside the app, then set accounts.deletion to in_app.
note: Sailyard reads this from sailyard.yaml. It can't yet see whether the screen exists.
```

The file says what the rule is about and where it comes from, so it can be reviewed and re-checked without reading any Go. The check itself is a Go function in `internal/check`, registered under the rule's id. A test fails if a rule has metadata but no function, or the other way round.

Every rule needs:

- a link to the Apple or Google page it's based on, and the date someone last read that page
- a test project that passes and one that fails, for every framework it applies to
- a fix written as something you can do, not just a description of the problem

A rule whose `checked` date is more than six months old shows up as stale in `sailyard check --rules`. A scheduled CI job that opens an issue for it is planned.

## First rules

These are the rules planned for v0.1, all checked against their sources on 2026-12-13.

### Apple

| Rule | What it checks | Source |
| --- | --- | --- |
| `apple.account-deletion` | If the app supports account creation, users can delete the account from within the app | [Review Guidelines 5.1.1(v)](https://developer.apple.com/app-store/review/guidelines/) |
| `apple.login-equivalent-option` | If a third-party or social login sets up the user's main account, an equivalent option that collects only name and email, lets users keep their email private and doesn't collect interactions for ads without consent is also offered. The guideline lists exceptions, and the rule respects them | [Review Guidelines 4.8](https://developer.apple.com/app-store/review/guidelines/) |
| `apple.privacy-policy-link` | A privacy policy URL is set, and the app links to the policy inside the app | [Review Guidelines 5.1.1(i)](https://developer.apple.com/app-store/review/guidelines/) |
| `apple.purpose-strings` | Every protected resource the code uses (camera, photos, location, contacts, …) has a usage description, in every language the manifest lists. Without one, access fails and the app may crash | [Requesting access to protected resources](https://developer.apple.com/documentation/uikit/requesting-access-to-protected-resources), [5.1.1(ii)](https://developer.apple.com/app-store/review/guidelines/) |
| `apple.privacy-manifest` | `PrivacyInfo.xcprivacy` exists and declares an approved reason for every required-reason API the app uses. Since 1 May 2024 App Store Connect rejects apps that don't | [Privacy manifest files](https://developer.apple.com/documentation/bundleresources/privacy-manifest-files), [Required reason API](https://developer.apple.com/documentation/bundleresources/describing-use-of-required-reason-api) |
| `apple.sdk-privacy-manifests` | SDKs on Apple's list of commonly used SDKs include their own privacy manifest, and a signature if they're binary dependencies | [Third-party SDK requirements](https://developer.apple.com/support/third-party-SDK-requirements/) |
| `apple.tracking-transparency` | If the manifest or a detected SDK says the app tracks users, the app asks through App Tracking Transparency first and has a tracking usage description | [5.1.2(i)](https://developer.apple.com/app-store/review/guidelines/), [User privacy and data use](https://developer.apple.com/app-store/user-privacy-and-data-use/) |
| `apple.export-compliance-key` | `ITSAppUsesNonExemptEncryption` is set in `Info.plist`, so App Store Connect doesn't ask the export compliance questions on every upload. Reported as `info`, because the right value depends on the app | [ITSAppUsesNonExemptEncryption](https://developer.apple.com/documentation/bundleresources/information-property-list/itsappusesnonexemptencryption) |
| `apple.privacy-details-match` | The App Privacy details worksheet produced by `sailyard legal forms` covers every data type in the manifest, including data collected by SDKs | [App privacy details](https://developer.apple.com/app-store/app-privacy-details/) |

### Google Play

| Rule | What it checks | Source |
| --- | --- | --- |
| `play.target-api-level` | `targetSdkVersion` is at least 36 (Android 16). That's required for new apps and updates on phones and tablets since 31 August 2026 | [Target API level requirements](https://support.google.com/googleplay/android-developer/answer/11926878) |
| `play.account-deletion` | If users can create an account, there's an in-app way to delete it and its data, and the manifest has the URL of a web page where users can ask for deletion without the app | [Account deletion requirements](https://support.google.com/googleplay/android-developer/answer/13327111) |
| `play.privacy-policy` | A privacy policy URL is set and linked inside the app. The URL is public and not a PDF | [User data policy](https://support.google.com/googleplay/android-developer/answer/10144311) |
| `play.photo-video-permissions` | `READ_MEDIA_IMAGES` / `READ_MEDIA_VIDEO` are only requested when the manifest says broad access is the app's core function. Otherwise the fix is the system photo picker | [Photo and video permissions](https://support.google.com/googleplay/android-developer/answer/14115180) |
| `play.data-safety-match` | The Data safety answers produced by `sailyard legal forms` cover every data type in the manifest. Play Console can import the form from CSV, so we generate one | [Data safety section](https://support.google.com/googleplay/android-developer/answer/10787469) |
| `play.ads-consent` | If the manifest says the app shows personalised ads and sells in the EEA, UK or Switzerland, a Google-certified consent platform (such as Google's UMP SDK) is present | [AdMob: certified CMP requirement](https://support.google.com/admob/answer/13554116) |
| `ads.app-ads-txt` | If AdMob is present, the manifest has a developer website and `app-ads.txt` is reachable at its root | [AdMob: app-ads.txt](https://support.google.com/admob/answer/14538460) |

### Sailyard's own rules

| Rule | What it checks |
| --- | --- |
| `manifest.sdk-undeclared` | An SDK found in the dependency files is missing from `sailyard.yaml` |
| `manifest.permission-undeclared` | A permission found in the native project is missing from `sailyard.yaml`, or has no reason text |
| `manifest.code-disagrees` | The manifest says something the code contradicts, such as `tracking: false` while an advertising SDK is present |
| `secrets.tracked` | A key file (`.p8`, `.jks`, `.keystore`, a service account JSON) is tracked by git |
| `version.consistent` | Version and build numbers agree across every native file |

## Where it looks, per framework

| | Permissions and plist keys | Dependencies |
| --- | --- | --- |
| **Expo** | `app.json`, including the permission options of Expo's own config plugins, or the native folders when they exist. `app.config.js` and `.ts` are code and aren't run. Resolving them with `npx expo config --json` is planned, as an opt-in, because it runs project code | `package.json` |
| **React Native (bare)** | `ios/*/Info.plist`, `android/app/src/main/AndroidManifest.xml` | `package.json`, lockfile, `Podfile.lock` |
| **Flutter** | `ios/Runner/Info.plist`, `android/app/src/main/AndroidManifest.xml` | `pubspec.lock`, `Podfile.lock` |
| **SwiftUI** | `Info.plist`, or `INFOPLIST_KEY_*` build settings in `project.pbxproj` when Xcode generates the plist | `Package.resolved`, `Podfile.lock` |
| **Compose** | `AndroidManifest.xml`, and the merged manifest when there's a build, since libraries can add permissions of their own | Gradle files, `libs.versions.toml` |

The Android manifest merger is worth highlighting. A library can add a permission your own `AndroidManifest.xml` never mentions. When a build output exists, the check reads the merged manifest. When it doesn't, the report says so.

## What's built

These rules work today: `apple.account-deletion`, `apple.privacy-policy-link`, `apple.purpose-strings`, `apple.privacy-manifest`, `apple.tracking-transparency`, `apple.export-compliance-key`, `play.target-api-level`, `play.account-deletion`, `play.privacy-policy`, `play.photo-video-permissions`, `manifest.schema` (values in `sailyard.yaml` that Sailyard doesn't understand), `manifest.permission-undeclared`, `manifest.sdk-undeclared`, `manifest.code-disagrees`, `secrets.tracked` and `project.readable` (fails when Sailyard couldn't read the project's iOS or Android configuration, so a project it can't see never passes by accident).

Limits worth knowing:

- Account deletion and the in-app privacy policy link are read from `sailyard.yaml`. The check can't see the screens yet.
- Usage descriptions are checked in the base language only.
- The privacy manifest check looks for the file. It doesn't yet look at which required reason APIs the code calls.
- The SDK catalog says what an SDK is (analytics, ads, sign-in…), not yet what data it collects.

## Output

- **Text** for people, grouped by severity, with the fix next to each problem.
- **JSON** for agents and scripts. The MCP tool returns the same structure.
- **SARIF** for GitHub code scanning, so findings show up on pull requests.

The exit code is non-zero when there are errors, so CI can block on it.

## Not automated

Some things can only be checked by a person or in the store console, such as screenshots, the age rating questionnaire and a demo account for reviewers. The [launch guide](launch-guide.md) has a checklist for those. `sailyard check --launch` prints the checklist with the automated results filled in.

## Open questions

- Should the check also call the store APIs, for example to compare the App Privacy details already entered in App Store Connect with the manifest? That's useful, but it means the check needs credentials.
- How should we handle rules that are about judgement rather than mechanics, like the purpose string being "clear"? Our current lean is to report them as `info` with an example of a good one.
- A rule for every country-specific requirement, or a pack system (`rules/tr`, `rules/eu`) that the manifest's `markets` switches on?
