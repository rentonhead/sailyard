# Release

> Status: **proposal**.

Sailyard doesn't build apps itself and doesn't run build servers. Each framework already has good build tools, and there are good hosted services for teams that want them. What's missing is a single command that works the same way for all four frameworks and handles the tedious parts around the build: version numbers, signing, uploading, and checking before you upload.

## What `sailyard release` does

```
sailyard release android --track internal
sailyard release ios --testflight
```

1. Runs `sailyard check`. An error stops the release. A warning is printed and the release continues.
2. Makes sure the version and build numbers are set and consistent (see below).
3. Calls the framework's own build:

   | Framework | Android | iOS |
   | --- | --- | --- |
   | React Native (Expo) | Expo Build (`eas build`) if the project already uses it, otherwise `expo prebuild` and then Gradle | Expo Build, or `expo prebuild` and then `xcodebuild` |
   | React Native (bare) | `./gradlew bundleRelease` | `xcodebuild archive` and `-exportArchive` |
   | Flutter | `flutter build appbundle` | `flutter build ipa` |
   | SwiftUI | none | `xcodebuild archive` and `-exportArchive` |
   | Compose | `./gradlew bundleRelease` | none |

4. Uploads the result. Android App Bundles go to a Google Play track through the [Play Developer API](https://developers.google.com/android-publisher/api-ref/rest/v3/edits.bundles/upload): the bundle is uploaded into an edit, assigned to a track and committed. iOS builds go to App Store Connect through the API's [Build Uploads](https://developer.apple.com/documentation/appstoreconnectapi/build-uploads) resource, so no separate upload tool is needed.
5. Prints what was uploaded, where it went, and what to do next in the store console.

If the project already uses Expo's services or fastlane, Sailyard calls them instead of replacing them. The aim is one way to release from any of the four frameworks, not a competitor to those tools.

iOS builds need macOS and Xcode, and nothing gets around that. On Linux, `sailyard release ios` stops with a clear message. In CI, the iOS job runs on a macOS runner.

## Version numbers

Each framework keeps its version in a different place, and AI agents regularly update one of them and forget the others. `sailyard version bump` updates all of them at once:

- `app.json` / `app.config.*` (Expo)
- `pubspec.yaml` (Flutter, `1.2.0+42`)
- `MARKETING_VERSION` and `CURRENT_PROJECT_VERSION` in the Xcode project
- `versionName` and `versionCode` in Gradle

It reads the build numbers already used on the stores, where the APIs allow it, so a duplicate build number never makes it as far as an upload.

## Credentials

Releases need secrets: an App Store Connect API key, a Google Play service account, and an Android upload key. AI agents are now working in the same folders as those secrets, so we're strict about this:

- Secrets are read from environment variables or the system keychain at the moment they're needed. They're never stored in `sailyard.yaml` and never written into generated files.
- The MCP server has no tools that touch credentials, and none of its outputs include them.
- Logs show which key was used (its ID), never the key itself.
- `sailyard check` has a rule that fails if key files (`.p8`, `.jks`, `.keystore`, service account JSON) are tracked by git. Our `.gitignore` additions cover them too.

## Signing

- **Android:** we recommend Play App Signing, where Google holds the app signing key and you only keep an upload key. A lost upload key can then be reset, while a lost signing key can't. `sailyard release android` signs with the upload key.
- **iOS:** in CI, `xcodebuild` can sign in with an App Store Connect API key (`-authenticationKeyPath`, `-authenticationKeyID`, `-authenticationKeyIssuerID`, together with `-allowProvisioningUpdates`) and manage certificates and profiles for automatically signed targets. Then nothing has to be copied around by hand. Cloud-managed signing needs a key with enough access (Admin by default), and we'll document the failure cases people run into. Teams with an existing setup, such as fastlane match, keep it.

## CI templates

`sailyard init --ci github` adds GitHub Actions workflows. The Android job runs on Linux and the iOS job on macOS. Both run `sailyard check` on every pull request and `sailyard release` on tags. Other CI systems can call the same commands. The templates are just a starting point.

## Not in the first version

- **Over-the-air updates.** For React Native, JavaScript and asset updates through `expo-updates` already work well, and the [Expo Updates protocol](https://docs.expo.dev/technical-specs/expo-updates-1/) is published for anyone who wants to run their own server. For Flutter, code push needs a modified engine, which Shorebird provides. For SwiftUI and Compose, native code changes go through store review. We won't pretend otherwise.
- **Store listing metadata and screenshots.** fastlane's `deliver` and `supply` already do this well.
- **Running build servers.** Use your own machines, GitHub Actions, or a hosted service.

## Open questions

- Do we write our own App Store Connect and Play API clients in Go, or wrap fastlane for uploads? Our own clients mean no Ruby dependency and a single binary, while fastlane has years of edge cases already handled.
- Should `sailyard release` be able to create the app record in the store the first time, or is that always a manual step?
- How should the release command behave when an AI agent runs it in a non-interactive terminal? The current answer is to refuse unless a `--yes` flag is given, and to keep that flag out of the agent instructions.
