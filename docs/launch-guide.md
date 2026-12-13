# Launch guide

> Every store requirement on this page was checked against Apple's and Google's own pages (and the IAB Tech Lab spec for app-ads.txt) on **2026-12-13**, and each section links its sources. The general advice in between is ours. Store rules change several times a year. If you find something out of date, please open a PR with the new source.

This is everything between "the app works on my phone" and "the app is live in both stores". It's written as a guide for people, and it doubles as the spec for `sailyard check --launch`, which will print the checklist at the end of this page with the automated items already filled in.

The order matters. Some steps take days or weeks and block everything after them, so start those first.

## 1. Developer accounts (start here: some steps take weeks)

### Apple

- **Organisations need a D-U-N-S number** registered to the legal entity. Trade names, DBAs and branches aren't accepted. Allow up to 5 business days for D&B to issue the number, then up to 2 for Apple to receive it. Individuals don't need one. [Source](https://developer.apple.com/support/D-U-N-S/)
- **Declare trader status for the EU** (Digital Services Act). Every developer has to declare whether they're a trader, even if they don't distribute in the EU. Traders provide an address, phone, email and payment account details, and upload a document confirming the business name and address. These details appear on the EU product page. Since 17 February 2025, apps without a verified status have been removed from the EU App Store. [Source](https://developer.apple.com/help/app-store-connect/manage-compliance-information/manage-european-union-digital-services-act-trader-requirements)
- **Paid apps and in-app purchases need the Paid Apps Agreement**, plus tax and banking information. Only the Account Holder can accept the agreement, and it must be active before in-app purchases can even be tested in the sandbox. [Source](https://developer.apple.com/help/app-store-connect/manage-agreements/sign-and-update-agreements)

### Google Play

- **Verify the developer account** before you can submit anything. The documents must match the payments profile exactly. Personal accounts need a government ID and contact verification, and new personal accounts must also show they have access to a real Android device. Organisations need a D-U-N-S number, an official organisation document and a verified email and phone. [Source](https://support.google.com/googleplay/android-developer/answer/10841920)
- **New personal accounts must run a closed test first.** For personal accounts created after 13 November 2023, at least 12 testers must stay opted in to a closed test for at least 14 days in a row before you can apply for production access. Plan for this. It's the step that surprises people most. [Source](https://support.google.com/googleplay/android-developer/answer/14151465)
- **Apps distributed outside Play** need developer verification too. It started on 30 September 2026 for certified devices in Brazil, Indonesia, Singapore and Thailand, and expands worldwide in 2027. [Source](https://developer.android.com/developer-verification)

## 2. Before the first build

Most of these are covered by `sailyard check`. See [store-check.md](store-check.md) for the rules and their sources.

- Final app identifiers (bundle ID, application ID) in `sailyard.yaml`.
- A public privacy policy URL, linked inside the app as well. Both stores require it, and Google doesn't accept a PDF. `sailyard legal build` generates the policy.
- An in-app way to delete the account, if users can create one. Google also asks for a web page where users can request deletion without the app.
- Usage descriptions for every permission, in every language the app ships in.
- `PrivacyInfo.xcprivacy` with reasons for required-reason APIs (iOS).
- `targetSdkVersion` 36 or higher (Android).
- **Export compliance (iOS).** Set `ITSAppUsesNonExemptEncryption` in `Info.plist`. `NO` means the app (including its libraries) uses no encryption, or only exempt encryption. Without the key, App Store Connect asks the export compliance questions on every upload. [Source](https://developer.apple.com/documentation/bundleresources/information-property-list/itsappusesnonexemptencryption)

## 3. Testing

### TestFlight

- Internal testers: up to 100 App Store Connect users with access to the app.
- External testers: up to 10,000. The first build added to an external group goes to App Review. Later builds may not need a full review.
- Builds can be tested for up to 90 days.

[Source](https://developer.apple.com/help/app-store-connect/test-a-beta-version/testflight-overview) · `sailyard release ios --testflight`

### Google Play testing tracks

- **Internal testing:** up to 100 testers per app. Google says internal tests "might not be" subject to its standard reviews. Don't count on skipping review.
- **Closed testing:** tester lists (up to 2,000 testers per list), or Google Groups with no size limit. This is the track for the 12-tester requirement above.
- **Open testing:** anyone can join, either without limit or up to a number you set (at least 1,000).

[Source](https://support.google.com/googleplay/android-developer/answer/9845334) · `sailyard release android --track internal`

Every bundle you upload also gets a **pre-launch report**: Google runs the app on real devices in Firebase Test Lab, explores it automatically for a few minutes, and reports crashes, compatibility, performance and accessibility problems with screenshots. Read it, because it often finds the crash you didn't. [Source](https://support.google.com/googleplay/android-developer/answer/9842757)

## 4. Store listing

### App Store

- 1 to 10 screenshots per device size, JPEG or PNG without transparency.
- If the app runs on iPad, at least one set of 13-inch iPad screenshots.
- Which iPhone size is required: Apple's specification page currently names the "iPhone with Dynamic Island (medium display)" class (1179×2556 or 1206×2622), but an older row on the same page contradicts it. Check the Media Manager in App Store Connect for your app before you produce screenshots.
- From April 2027, apps built with the iOS 27.1 SDK or later will also need iPhone Duo screenshots.

[Source](https://developer.apple.com/help/app-store-connect/reference/app-information/screenshot-specifications)

### Google Play

- App icon: 512×512, 32-bit PNG with transparency, up to 1024 KB.
- Feature graphic: 1024×500, JPEG or 24-bit PNG without transparency.
- Screenshots: JPEG or 24-bit PNG without transparency. Each side is 320 to 3840 px, and the long side can be at most 2.3 times the short side. At least 2 in total to publish, up to 8 per device type.
- Tablets and Chromebooks have their own requirements. See the source.

[Source](https://support.google.com/googleplay/android-developer/answer/9866151)

## 5. Forms and declarations

### App Store Connect

- **App Privacy details.** Required for new apps and updates, and must include data collected by third-party SDKs. They can be changed without a new build. `sailyard legal forms` produces the answers from the manifest. [Source](https://developer.apple.com/app-store/app-privacy-details/)
- **Age rating questionnaire.** Apple added the 13+, 16+ and 18+ ratings and new required questions in July 2025, and added more questions in July 2026. The new "Shared Location" and "Dating and Relationships" descriptors (November 2026) are required with any update, and for all apps by **12 January 2027**. [Source](https://developer.apple.com/help/app-store-connect/reference/app-information/age-ratings-values-and-definitions/) · [Release notes](https://developer.apple.com/help/app-store-connect/release-notes/)
- **App Review information.** If the app has a login, give the reviewer a working demo account, with the backend turned on. If legal or security reasons rule that out, a built-in demo mode is allowed with Apple's prior approval. Include anything else the reviewer needs, such as a sample QR code. [Guideline 2.1(a)](https://developer.apple.com/app-store/review/guidelines/#2.1)

### Play Console: App content

Under *Monitor and improve › Policy and programs › App content*. The declarations include:

| Declaration | Notes |
| --- | --- |
| Privacy policy | Public URL, linked in the app too |
| Ads | Whether the app contains ads. See section 6 |
| Sign-in details | Formerly "App access": credentials or instructions for reviewers |
| Target audience and content | If children are a target audience, the Families policy applies |
| Content rating | The IARC questionnaire. Apps without a rating are removed from the store |
| Data safety | Required for closed, open and production tracks. `sailyard legal forms` produces a CSV you can import. Importing overwrites existing answers |
| Permissions | For sensitive permissions |
| Financial features | Every developer has to complete it, even if the app has no financial features |
| Health apps | Every developer has to complete it, even if the app has nothing to do with health |
| Advertising ID, government apps, news apps, child safety standards | When they apply |

Sources: [Play Console help](https://support.google.com/googleplay/android-developer/answer/9859455), [policy declarations](https://developers.google.com/android-publisher/app-store-review/policy-declarations), [Data safety](https://support.google.com/googleplay/android-developer/answer/10787469), [Families](https://support.google.com/googleplay/android-developer/answer/9893335)

`sailyard check --launch` will print the answers it can work out from the manifest. Whether the app has ads, for instance, follows from the manifest's `ads` section and the SDKs it found.

## 6. Ads inside your app

If the app shows ads, a few extra things apply. Most of them are easy to miss until the ads stop earning or the app gets flagged.

- **Declare it on Google Play.** "Contains ads" covers ads from third-party SDKs and house ads for your own other apps. The label is shown on the store listing. A small "More apps" menu item can be declared as no ads. [Source](https://support.google.com/googleplay/android-developer/answer/9859455)
- **Follow Play's Ads policy.** Ads count as part of the app. Disruptive ads aren't allowed. That includes full-screen interstitials that appear unexpectedly, interstitials that can't be closed after 15 seconds (opt-in rewarded ads excepted), video interstitials before the splash screen, and forcing a click. [Source](https://support.google.com/googleplay/android-developer/answer/9857753)
- **Children.** If children are a target audience, ads may only come from Families self-certified ads SDK versions, and mixed-audience apps need an age screen. [Source](https://support.google.com/googleplay/android-developer/answer/9893335)
- **Consent in the EEA, UK and Switzerland.** To serve *personalised* ads there through AdMob, Ad Manager or AdSense, you need a Google-certified consent management platform that integrates with the IAB TCF. This applies since 16 January 2024 in the EEA and UK and since 31 July 2024 in Switzerland. Google's own User Messaging Platform SDK is one certified option. Without one, you may still get non-personalised or limited ads. [Source](https://support.google.com/admob/answer/13554116) · [UMP SDK](https://developers.google.com/admob/android/privacy)
- **App Tracking Transparency on iOS.** To track users or read the advertising identifier on iOS 14.5 and later, the app must ask first, with a `NSUserTrackingUsageDescription`. Without permission, the identifier comes back as zeros. You can't lock features behind consent or offer an incentive for it. [Source](https://developer.apple.com/app-store/user-privacy-and-data-use/)
- **app-ads.txt.** A file at the root of the developer website linked from your store listing. It lists who's allowed to sell your ad inventory ([IAB Tech Lab spec](https://iabtechlab.com/ads-txt/)). AdMob **requires** it for new apps set up since January 2025, and until it's verified those apps can't fully serve ads. [Source](https://support.google.com/admob/answer/14538460)
- **Privacy forms.** Ad SDKs collect data. That has to show up in the manifest, the privacy policy, App Privacy details and Data safety. Sailyard's SDK catalog fills this in for the ad SDKs it knows.

## 7. Promoting your app

- **Apple Ads** (called Apple Search Ads until 14 April 2025) promotes apps on the App Store. [Source](https://ads.apple.com/news)
- **Google App campaigns** promote apps across Search, Google Play, YouTube, AdMob, Discover and the Display Network. You provide the assets and a goal, and Google builds the ads and handles bidding. [Source](https://developers.google.com/google-ads/api/docs/app-campaigns/overview)
- **Measuring installs.** Apple's [AdAttributionKit](https://developer.apple.com/documentation/adattributionkit) attributes installs to ads without needing tracking permission. It's the successor that Apple now points to over SKAdNetwork. If your attribution setup instead links your app's data with other companies' data for ad measurement, Apple counts that as tracking, and the ATT rules above apply.

Get the listing right before you spend money: screenshots, the first lines of the description, ratings. Paid traffic sent to a weak listing is mostly wasted.

## 8. Releasing and after

- **Google Play staged rollouts** (updates only, not the first release): you choose a percentage of users. It doesn't increase on its own. Halting it stops new users from getting the update, and users who already have it keep it. Once a rollout starts, you can't remove countries. [Source](https://support.google.com/googleplay/android-developer/answer/6346149)
- **App Store phased release:** 7 days, going 1%, 2%, 5%, 10%, 20%, 50%, 100% of users with automatic updates on. Anyone can still update manually. You can pause for up to 30 days in total, or release to everyone at any point. [Source](https://developer.apple.com/help/app-store-connect/update-your-app/release-a-version-update-in-phases)
- Google raises the target API level every year, and Apple adds requirements through the year. `sailyard check` warns about known upcoming deadlines once its rules include them.

## The checklist

`sailyard check --launch` prints this list. ✔ marks items it can check on its own. Everything else is a question for you.

| | Item | Automated |
| --- | --- | --- |
| **Accounts** | Apple: D-U-N-S (organisations), EU trader status, Paid Apps Agreement + tax + banking if selling | |
| | Google: account verified; closed test with 12 testers for 14 days (new personal accounts) | |
| **Project** | Privacy policy URL set and linked in the app | ✔ |
| | Account deletion in the app (+ web page for Google) | ✔ |
| | Usage descriptions for every permission and language | ✔ |
| | Privacy manifest and required-reason APIs | ✔ |
| | Target API level | ✔ |
| | `ITSAppUsesNonExemptEncryption` set | ✔ |
| | Version and build numbers consistent and new | ✔ |
| | No key files tracked by git | ✔ |
| **Testing** | TestFlight build tested by someone other than you | |
| | Pre-launch report read, crashes fixed | |
| **Listing** | Screenshots for the required sizes, icon, feature graphic | |
| **Forms** | App Privacy details match the manifest | ✔ (answers generated) |
| | Data safety CSV imported | ✔ (CSV generated) |
| | Age rating and IARC questionnaires done | |
| | Reviewer demo account or sign-in details | |
| | Play App content declarations | partly |
| **Ads** | "Contains ads" declared, certified CMP for EEA/UK/CH, ATT prompt, app-ads.txt verified | partly |
| **Release** | Staged / phased rollout chosen | |
