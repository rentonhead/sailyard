# Legal documents

> Status: **proposal**. This page describes what we plan to build and how. It doesn't contain any policy text yet, and nothing here is legal advice.

## What it's for

Every app on both stores needs a privacy policy. Apple requires a link in App Store Connect and inside the app ([5.1.1(i)](https://developer.apple.com/app-store/review/guidelines/)). Google requires the same, even for apps that collect no personal data, and the policy has to be on a public page, not a PDF ([User data policy](https://support.google.com/googleplay/android-developer/answer/10144311)). On top of that come the store privacy forms, terms of use, and the notices that local law requires, such as KVKK in Turkey and the GDPR in the EU.

Small teams usually end up in one of three places: an online generator that doesn't know what the app actually does, a copied policy from another app, or nothing. AI agents make this worse, because they add SDKs much faster than anyone updates the policy.

`sailyard legal build` produces these documents from `sailyard.yaml`. They describe the data the app really collects, and they're rebuilt whenever that changes.

## What it produces

| Document | Languages in v0.1 | Notes |
| --- | --- | --- |
| Privacy policy | Turkish, English | One document, with sections added for each market in the manifest |
| Terms of use | Turkish, English | |
| KVKK disclosure notice (aydınlatma metni) | Turkish | When `markets` includes `TR` |
| EU privacy section | English | When `markets` includes the EU. Covers the information the GDPR says users must be given |
| Account deletion page | Turkish, English | The public web page Google Play asks for, explaining how to request deletion without the app |
| App Privacy details worksheet | English | Apple's questions answered from the manifest, to copy into App Store Connect |
| Play Data safety CSV | English | Play Console can import the form from CSV. Importing overwrites existing answers, and the tool warns about that |

Output goes to `./legal` as Markdown and as plain static HTML, so it can be hosted anywhere: GitHub Pages, the app's website, any static host. The UI kit's legal document viewer shows the same text inside the app.

## How the documents are built

Policies aren't written as single templates. They're assembled from **clauses**. A clause is a short piece of text with a condition and a source:

```yaml
id: data.photos.on-device
applies_when: data has type "photos" with leaves_device false
text:
  en: legal/clauses/en/data/photos-on-device.md
  tr: legal/clauses/tr/data/photos-on-device.md
jurisdictions: [base]
reviewed:
  en: null          # not yet reviewed by a lawyer
  tr: null
```

That gives us a few things that a single template can't:

- Only what applies to the app goes in. An app without location data doesn't get a paragraph about location.
- Every sentence can be traced back to a fact in the manifest and to the clause that produced it.
- A clause can be reviewed by a lawyer once and reused across every app that needs it. We can also say exactly which parts of a given document have been reviewed and which haven't.

Facts about SDKs (what they collect, where the vendor processes it, the vendor's privacy page) come from the [SDK catalog](design.md#the-core-idea-one-file-that-describes-the-app). Every entry there has to link the vendor's own documentation.

## What it won't do

- **It won't pretend to be a lawyer.** Every generated document starts with a short summary of what was assumed and a checklist of what a person still has to confirm, such as retention periods, the legal basis for each use, and the company details. Until a clause has been reviewed by a lawyer, the document says so visibly.
- **It won't generate documents for apps aimed at children.** If the manifest's audience includes children, it stops and explains why. The rules for children's apps vary too much between countries for a template to be safe.
- **It won't fill in what it doesn't know.** A missing company address or contact email is an error, not a placeholder.

## Getting it right

Legal text is the part of Sailyard where a mistake costs users the most. So:

- Changes to clause wording go through a proposal and need approval from a maintainer with legal background, once we have one (see [GOVERNANCE.md](../GOVERNANCE.md)).
- Before 1.0, the Turkish and EU clauses will be reviewed by practising lawyers, and the review status is published per clause.
- Every generated document shows the Sailyard version and the date, so an app owner can tell which clauses changed when they update.

## Open questions

- **Explicit consent (açık rıza).** When should the generator also produce consent text and a consent screen, and when is a disclosure notice enough? This depends on the legal basis for each use, which a manifest can't always decide.
- **Transfers abroad.** Many SDK vendors process data outside Turkey and the EU. How much should the catalog say about the transfer mechanism each vendor uses, and who keeps that current?
- **More markets.** US state privacy laws, Brazil and others. A pack per market, maintained by people who know that law?
- **Liability.** What's the right way to word the disclaimer so it's honest without being so loud that nobody uses the tool?
