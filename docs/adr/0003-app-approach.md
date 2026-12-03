# Android and iOS app approach

## Status

Proposed on 2026-12-03 for issue 22. The owner decided that the work starts only after the owner
has accepted the web page. This record writes no app code.

## Context

- Issue 22 asks for an Android app and an iOS app for owners and for guests. It follows the web
  product and adds no feature of its own.
- A guest reserves and releases a wish through a share link. The owner's view must show nothing
  about it. [ADR 0001](0001-blind-reservations.md) holds for the app as it does for the web.
- An owner signs in with the same account as on the web: email, password and TOTP. OIDC comes
  later as a second way in to the same owner row.
- The web owner session is the cookie `__Host-session` (Secure, HttpOnly, SameSite Lax) plus a
  CSRF token. A guest is a random key in the cookie `__Host-guest`.
  See `AGENTS.md` and `internal/guest/AGENTS.md`.
- The share link is `/s/:token` on the product domain. A phone opens the app when it is
  installed and the web page otherwise.
- The guest API sits under `/api/v1/guest/lists/{token}`. The owner API sits under
  `/api/v1/owner`. Both answer JSON with stable keys and no text.
- The guest route refuses the owner of a list on its own link by reading the owner session.
  Without that check the owner could see the guest view of their own list.
- Push notifications to the owner are out of scope, because they would reveal reservations.
- The project has one maintainer. No Apple Developer account exists yet, so the iOS part waits.
  Android and the server part do not.

## Decision

The app is the existing Vue SPA in a Capacitor shell with a bundled build. One app per product
serves owners and guests. Native code stays small and appears only where a store rule or the
blindness guarantee needs it.

- One UI code base stays: govue's Vue package, the theme, the i18n catalogues and the API
  client. A second UI would have to repeat the blindness work.
- The app signs in with a revocable device token from govue's token sessions (govue issue 117),
  not with a cookie. The web session stays unchanged.
- The app carries the guest key itself. It generates the random key, keeps it in the Keychain or
  the Keystore and sends it in a header. The server hashes it as it does the cookie value today.
- The own link refusal also reads the bearer token, so an owner signed in to the app cannot see
  the guest view of their own list.
- Only `/s/*` opens the app, through universal links on iOS and app links on Android. Every
  other path stays on the web.
- The app requests no push permission and no push entitlement. A CI check fails the build when
  one appears. The app has no analytics and no crash reporter that sends URLs.
- The release path is below. Keys never enter the repository.
- The owner named Capacitor in the plan comment on issue 22. This record gives the alternatives
  and the reasons, so the owner can confirm or change it.

## Consequences

- Positive: the owner and guest screens, the language switch and the error codes exist once.
- Positive: the type based blindness walk of the owner API already covers every response the
  app reads.
- Positive: Android and the server part can start before an Apple account exists.
- Negative: Apple may reject a thin wrapper under guideline 4.2. The fallback is native screens
  for this product, or another stack. The risk is real and not measurable before a review.
- Negative: a bundled build runs at the origin `capacitor://localhost` on iOS and
  `https://localhost` on Android. Calls to the product domain are cross site. The server's
  CSP, cookie and CSRF settings do not protect the bundled copy, so the app needs its own CSP.
- Negative: the server needs a CORS allow list for those two origins and the bearer path.
  Each change touches code the boundary tests guard, so the tests grow with it.
- Negative: an app version stays on a phone after the server moves on. `/api/v1` needs a stated
  compatibility rule before the first store release.
- Negative: a guest who reserved in the browser holds another key than the app. That guest
  releases the reservation in the browser where it was made.
- Negative: the iOS build needs a Mac. Current Capacitor docs name Xcode 27 and Node 24.
- Negative: a yearly Apple fee and a one time Google fee, see "Cost".

## Alternatives

Each option is judged on the owner and guest flows, blindness, the shared account, shared links,
the release path and the effort of one person.

### Native Swift and Kotlin

- Pro: best fit for guideline 4.2, full control of Keychain, Keystore and link handling.
- Pro: no webview, so no cross site cookie question.
- Con: two new code bases in two languages next to the SPA. Three UIs hold the blindness rule.
- Con: the theme, the i18n catalogues and the error codes need a copy in each.
- Rejected: the effort is too large for one person, and the product has no native feature need.

### Cross platform with a new UI (Flutter, React Native, Compose Multiplatform)

- Pro: one app code base for both stores, and a native feel.
- Pro: Compose Multiplatform for iOS is stable since 1.8.0 (May 2025).
- Con: the UI is still a second one beside the Vue SPA. The Vue package is of no use there.
- Con: Dart or Kotlin or React as a new stack for one person, plus its own release tooling.
- Rejected: it repeats the cost of native with half the control. Flutter and React Native were
  not researched in depth.

### Wrapped web app, loaded from the live site

- Capacitor with `server.url` pointing at the product domain.
- Pro: same origin, so the existing cookies, CSRF and CSP work unchanged.
- Con: Capacitor's docs say `server.url` is not intended for production.
- Con: it is the closest thing to a repackaged website, so the 4.2 risk is highest. It also
  needs a connection.
- Rejected: the owner decided on a bundled build, and the risk is higher.

### PWA only

- Pro: no store accounts, no fee, no signing, one code base.
- Con: the issue asks for apps in two stores and a release path for both.
- Con: iOS does not open an installed PWA from a link. A source marks link capturing as
  unsupported and says only a push message opens it.
- Con: no push is wanted anyway, so the main extra of an installed PWA is unused.
- Kept: the PWA stays the web fallback. It is not the answer to issue 22.

### Trusted Web Activity on Android, PWA on iOS

- Pro: Android wraps the live site, so the cookies and the session stay as they are.
- Pro: links open the app through Digital Asset Links. It falls back to a Custom Tab if the
  check fails.
- Con: iOS still needs a store app, so this solves half of the issue with a second stack.
- Rejected: two different mechanisms cost more than one shell on both.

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
approves each store release.

Android:

- Play App Signing holds the app signing key. Google manages it.
- The upload key is a keystore the project holds. It must be RSA 2048 bits or more.
  A lost upload key can be reset through Play Console.
- The keystore and the upload service account live in the secret store of the repository,
  managed as code. The owner keeps an offline backup of the keystore.
- The release job uploads a signed bundle to the internal track first.
- `assetlinks.json` lists the fingerprint of the app signing certificate from Play Console.

iOS:

- The Apple Distribution certificate signs the app. Only the Account Holder or an Admin can
  create it, which is the owner.
- The certificate with its private key, the provisioning profile and an App Store Connect API
  key live in the secret store. The owner keeps a backup of the certificate key.
- The release job uploads to TestFlight first. Internal testers are up to 100 App Store Connect
  users, external ones up to 10 000 and their first build goes through review. A build is
  testable for 90 days.
- The app ID of the team and the bundle ID go into `apple-app-site-association`.

Both:

- A release tag from the repository's release tool starts the build jobs.
- No key, profile or token is written into a file of the repository, a log or an issue.
- Each store listing needs a privacy declaration that matches the privacy text. A change to what
  the app stores changes both in one pull request.

## Open decisions for the owner

- Confirm Capacitor, a bundled build and one app for owners and guests.
- Individual or organization accounts for both stores. It decides the seller name, the public
  trader address in the EU and whether the Google closed test rule applies.
- Public stores, or TestFlight and the Play internal track only. The 12 tester rule applies only
  to a public Play release.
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
- Flutter and React Native were not researched.

## Related

- [ADR 0001: Blind reservations by construction](0001-blind-reservations.md)
- [ADR 0002: MCP server for the owner's own wish lists](0002-mcp-server.md)
- [Concept: wishlist](../concepts/wishlist.md)
