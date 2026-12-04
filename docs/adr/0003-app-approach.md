# Android and iOS app approach

## Status

Proposed on 2026-12-03 for issue 22. The owner decided that the work starts only after the owner
has accepted the web page. This record writes no app code.

## Context

- Issue 22 asks for an Android app and an iOS app for owners and for guests. It follows the web
  product and adds no feature of its own. Push to the owner is out of scope, because it would
  reveal reservations.
- A guest reserves and releases a wish through a share link `/s/:token`. The owner's view must
  show nothing about it. [ADR 0001](0001-blind-reservations.md) holds for the app as for the web.
- An owner signs in as on the web: email, password and TOTP, with OIDC later onto the same owner
  row. The web owner session is the cookie `__Host-session` plus a CSRF token. A guest is a
  random 256 bit key in the cookie `__Host-guest`. See `AGENTS.md` and `internal/guest/AGENTS.md`.
- The guest API sits under `/api/v1/guest/lists/{token}`, the owner API under `/api/v1/owner`.
  Both answer JSON with stable keys and no text.
- The guest route refuses the owner of a list on its own link by reading the owner session.
  Without that check the owner could see the guest view of their own list.
- The project has one maintainer. No Apple Developer account exists yet, so the iOS part waits.
  Android and the server part do not.

## Decision Drivers

- **One maintainer:** the effort of one person, including the release tooling.
- **Blindness:** the owner can never learn what was taken, in every client.
- **One UI:** one UI code base with the theme, the i18n catalogues and the error codes.
- **Shared account:** the owner signs in with the same account as on the web.
- **Share link:** a share link opens the app when it is installed.
- **Release path:** a signed release path to both stores that CI can run.

## Decision

The app is the existing Vue SPA in a Capacitor shell with a bundled build. One app per product
serves owners and guests. Native code stays small and appears only where a store rule or the
blindness guarantee needs it. The owner named Capacitor in the plan comment on issue 22. This
record gives the alternatives and the reasons, so the owner can confirm or change it.

- The UI is govue's Vue package, the theme, the catalogues and the API client, as on the web.
- The app signs in with a revocable device token from govue's token sessions (govue issue 117),
  not with a cookie. The own link refusal also reads the bearer token, so an owner signed in to
  the app cannot see the guest view of their own list.
- The app generates the guest key, keeps it in the Keychain or the Keystore and sends it in a
  header. The key has at least 256 bits from the platform's secure random source, the same
  strength as the cookie key today. The server hashes it as it does the cookie value. The server
  refuses a key of the wrong shape with the guest refusal. It never replaces it and never
  trusts it. A short or chosen key could be guessed, and its holder could release the
  reservation of another guest.
- Only `/s/*` opens the app, through universal links on iOS and app links on Android.
- The app requests no push permission and no push entitlement. A CI check fails the build when
  one appears. The app has no analytics and no crash reporter that sends URLs.
- Distribution uses Apple's App Store and TestFlight, Google Play and a macOS CI runner. All
  are US services. The reason is that issue 22 asks for store apps and that Xcode runs on macOS
  only. No EU option was weighed: alternative iOS marketplaces under the DMA, F-Droid or a
  direct APK on Android, and a Mac of the owner as CI runner are not researched. This is open.

### Dependence on the open store choice

Issue 22 leaves open whether the apps go to public stores or only to TestFlight and the Play
internal track. Capacitor with a bundled build holds under both answers. Four points change:

- **4.2 risk:** App Review applies to a public release and to external TestFlight builds. It
  does not cover internal testing (unverified), so the risk is real only for the public answer.
- **Reach and limits:** internal testers on TestFlight are up to 100 App Store Connect users
  and a build lasts 90 days. Guests would then mostly stay on the web (inference). The Play
  12 tester rule applies only to a public release by a personal account.
- **PWA and `server.url`:** the PWA stays a fallback, and under internal only it is a closer
  option. `server.url` stays rejected, because Capacitor's docs say it is not for production.
- **Listing and privacy declaration:** a public listing needs a declaration that matches the
  privacy text. Whether an internal only build needs one was not checked.

## Consequences

- Positive: owner and guest screens, the language switch and the error codes exist once, and
  the blindness walk of the owner API covers every response the app reads.
- Positive: Android and the server part can start before an Apple account exists.
- Negative: Apple may reject a thin wrapper under guideline 4.2, see the dependence above. The
  fallback is native screens for this product, or another stack. The risk is not measurable
  before a review.
- Negative: a bundled build runs at `capacitor://localhost` on iOS and `https://localhost` on
  Android, so calls to the product domain are cross site. The app needs its own CSP, and the
  server needs a CORS allow list for both origins and the bearer path. The boundary tests grow.
- Negative: an app version stays on a phone after the server moves on. `/api/v1` needs a stated
  compatibility rule before the first store release.
- Negative: the app and the browser hold different guest keys. A guest releases a reservation
  in the place where it was made. The iOS build needs a Mac, with Xcode 27 and Node 24 named by
  Capacitor's docs. The Apple fee is yearly and the Google fee is once, see "Cost and effort".

## Alternatives

Each option is judged against the drivers above.

### Native Swift and Kotlin

- Pro: best fit for guideline 4.2, full control of Keychain, Keystore and link handling.
- Con: two new code bases in two languages next to the SPA, and three UIs hold the blindness
  rule. The theme, the catalogues and the error codes need a copy in each.
- Rejected: it fails **One UI** and **One maintainer**, and the product has no native feature
  need.

### Cross platform with a new UI (Flutter, React Native, Compose Multiplatform)

- Pro: one app code base for both stores. Compose Multiplatform for iOS is stable since 1.8.0
  (May 2025).
- Con: the UI is still a second one beside the Vue SPA, and the Vue package is of no use there.
  A new stack with its own release tooling comes with it.
- Rejected: it fails **One UI** and **One maintainer**. Flutter and React Native were not
  researched. The rejection rests on this driver alone.

### Wrapped web app, loaded from the live site

- Capacitor with `server.url` pointing at the product domain. Same origin, so cookies, CSRF and
  CSP work unchanged.
- Con: Capacitor's docs say `server.url` is not intended for production. It needs a connection,
  and it is the closest thing to a repackaged website, so the 4.2 risk is highest.
- Rejected: the owner decided on a bundled build, and the docs advise against it.

### PWA only

- Pro: no store accounts, no fee, no signing, one code base.
- Con: iOS does not open an installed PWA from a link. A source marks link capturing as
  unsupported and says only a push message opens it. This fails **Share link**.
- Con: no push is wanted anyway, so the main extra of an installed PWA is unused.
- Kept: the PWA stays the web fallback. It does not give an app in a store or a test channel,
  which is what issue 22 asks for, and the store choice is open.

### Trusted Web Activity on Android, PWA on iOS

- Pro: Android wraps the live site, so cookies and session stay. Links open the app through
  Digital Asset Links, with a Custom Tab as fallback.
- Con: iOS still needs a store app, so this solves half of the issue with a second stack.
- Rejected: it fails **One maintainer**. Two mechanisms cost more than one shell on both.

## Cost and effort

- Apple Developer Program: 99 USD a year. An individual enrolls with their legal name, which is
  shown as the seller name.
- Google Play Console: 25 USD once, with identity verification.
- A personal Play account created after 13 November 2023 needs a closed test with at least 12
  testers opted in for 14 days before production access. Organization accounts: not stated on
  Google's page, so unverified.
- In the EU, an individual who is a trader gives an address, phone and email to Apple. Apple
  shows them on the product page. Google's matching rule was not checked.
- Effort: one UI code base plus a Capacitor project under `app/`. The server work is the token
  and CORS paths, the guest key header and the two association files.
- An iOS physical device and a Mac are needed. Cost of a macOS CI runner: unverified.

## Release path (proposal)

The owner holds both store accounts and the Account Holder role. CI builds and signs. The owner
approves each store release. A release tag from the repository's release tool starts the build
jobs. No key, profile or token is written into a file of the repository, a log or an issue.

Android:

- Play App Signing holds the app signing key. Google manages it.
- The upload key is a keystore the project holds, RSA 2048 bits or more. A lost upload key can
  be reset through Play Console.
- The keystore and the upload service account live in the secret store of the repository,
  managed as code. The owner keeps an offline backup of the keystore.
- The release job uploads a signed bundle to the internal track first.
- `assetlinks.json` lists the fingerprint of the app signing certificate from Play Console.

iOS:

- The Apple Distribution certificate signs the app. Only the Account Holder or an Admin can
  create it, which is the owner.
- The certificate with its private key, the provisioning profile and an App Store Connect API
  key live in the secret store. The owner keeps a backup of the certificate key.
- The release job uploads to TestFlight first. External testers are up to 10 000 and their
  first build goes through review.
- The app ID of the team and the bundle ID go into `apple-app-site-association`.
- Each store listing needs a privacy declaration that matches the privacy text. A change to what
  the app stores changes both in one pull request.

## Open decisions for the owner

- Confirm Capacitor, a bundled build and one app for owners and guests.
- Public stores, or TestFlight and the Play internal track only. See "Dependence on the open
  store choice".
- Whether US services are acceptable, or an EU option is to be researched for distribution and
  for the macOS CI runner.
- Individual or organization accounts for both stores. It decides the seller name, the public
  trader address in the EU and whether the Google closed test rule applies.
- The guest key in the app. The proposal is a header key kept in the Keychain or Keystore, with
  no sharing between browser and app. The alternative is a transfer step, which adds a path.
- How long a phone stays signed in. This sets the device token lifetime.
- Who holds the Account Holder role, the offline key backups and the secret store access.
- A physical iOS device and a Mac for the first build and tests.
- The fallback if Apple rejects the wrapper: native screens for this product, or another stack.
- OIDC in the app later. A third party login there triggers Apple guideline 4.8, which asks for
  an equivalent login service. Own account setup alone is exempt.

## Sources

Read on 2026-12-03 unless marked unverified.

- Apple App Review Guidelines, 4.2, 4.2.2 and 4.8: <https://developer.apple.com/app-store/review/guidelines/>
- Apple membership fee and individual enrollment: <https://developer.apple.com/programs/enroll/>
- Apple trader requirements:
  <https://developer.apple.com/help/app-store-connect/manage-compliance-information/manage-european-union-digital-services-act-trader-requirements/>
- Apple distribution certificates:
  <https://developer.apple.com/help/account/certificates/certificates-overview>
- TestFlight limits: <https://developer.apple.com/help/app-store-connect/test-a-beta-version/testflight-overview>
- Google Play registration fee: <https://support.google.com/googleplay/android-developer/answer/6112435>
- Google Play closed test rule: <https://support.google.com/googleplay/android-developer/answer/14151465>
- Play App Signing: <https://support.google.com/googleplay/android-developer/answer/9842756>
- Android App Links: <https://developer.android.com/training/app-links/verify-android-applinks>
- Trusted Web Activity: <https://developer.chrome.com/docs/android/trusted-web-activity/android-for-web-devs>
- Capacitor config, cookies, deep links and setup:
  <https://capacitorjs.com/docs/config>, <https://capacitorjs.com/docs/apis/cookies>,
  <https://capacitorjs.com/docs/guides/deep-links>,
  <https://capacitorjs.com/docs/getting-started/environment-setup>
- iOS PWA link capturing: <https://firt.dev/notes/pwa-ios/>
- Compose Multiplatform iOS stable:
  <https://blog.jetbrains.com/kotlin/2025/05/compose-multiplatform-1-8-0-released-compose-multiplatform-for-ios-is-stable-and-production-ready/>
- govue issue 117, closed 2026-11-19: <https://github.com/ostendorf-cloud/govue/issues/117>

Unverified:

- Whether the govue version in `go.mod` (v0.15.0) contains the token sessions and the association
  file helper. Issue 117 is closed without a linked pull request.
- Whether a Play organization account is exempt from the closed test rule. Third party pages
  say so. Google's page does not.
- The exact `apple-app-site-association` rules (hosting path, no redirect, content type) and that
  a link typed into the Safari address bar stays in Safari. The Apple page did not load.
- The App Store Connect API key rules and cloud managed signing.
- That cookies of a bundled Capacitor origin fail on the product domain on each OS version.
  Capacitor's cookie page says only that iOS 14 blocks third party cookies by default.
  govue issue 117 calls them unreliable.
- Whether Google shows a trader address as Apple does, and the cost of a macOS CI runner.
- EU options for distribution and CI, and whether an internal only build needs a privacy
  declaration. Not researched.
- Flutter and React Native were not researched.

## Related

- [ADR 0001: Blind reservations by construction](0001-blind-reservations.md)
- [ADR 0002: MCP server for the owner's own wish lists](0002-mcp-server.md)
- [Concept: wishlist](../concepts/wishlist.md)
