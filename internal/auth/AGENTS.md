# OIDC sign in

OIDC is a second way in beside the own account. It is govue's `oidc` package over the same
owners row. Nothing is built here that govue provides: discovery, PKCE, state, nonce and the
token checks are govue's. The code is `oidc.go`, mounted by `Auth.Mount`.

## Configuration

- `OIDC_ISSUER`, `OIDC_CLIENT_ID` and `OIDC_CLIENT_SECRET` (or `OIDC_CLIENT_SECRET_FILE`) in
  `internal/config`. All three or none: a partial setting stops the start. The secret never
  appears in the config's log value or JSON.
- The chart values are `auth.oidc.issuer`, `auth.oidc.clientId` and `auth.oidc.existingSecret`.
  The secret is mounted as a file. The render fails for a partial setting and for an empty
  `config.siteUrl`.
- The redirect URL is `SITE_URL/api/v1/account/oidc/callback`. The provider needs it and the
  post logout redirect URL `SITE_URL/login` registered.
- Without the three values no OIDC route is mounted, and `GET session` reports
  `oidc_enabled: false`.

## Routes under `/api/v1/account/oidc`

| Route | What it does |
| --- | --- |
| `GET login` | Starts a sign in. 303 to the provider |
| `GET callback` | Ends a sign in or a link, then redirects into the SPA |
| `POST link` | Needs a session and the CSRF token. Answers `{"redirect": url}` |
| `POST logout` | Ends the session. Answers `{"redirect": end session URL or ""}` |

## How an identity maps to an owner

- Table `owner_identities`, primary key (issuer, subject), cascade on the owners row
  (migration `0003`). The pair is the key, so a rename or an email change at the provider
  creates no second owner.
- The email address is never used to match or merge. Linking an identity to an own account
  needs a signed in session of that account.
- An unknown identity creates an owner (subject `oidc:<uuid>`, username `owner-<id>`, empty
  display name and email) only while `REGISTRATION_OPEN` is true. Otherwise the sign in fails.
- A disabled credential row blocks the sign in with the same refusal as an unknown identity.
- The session subject stays `local:<owners id>`, so the owner API cannot tell the ways in
  apart.

## Sign in and link share one callback

- The provider knows one redirect URL. The signed login cookie (govue `session.Codec`, 10
  minutes, SameSite Lax) carries a `Next` marker. `Next == "/lists?oidc=linked"` means a link.
  The sign in handlers take no `next` parameter, so a request cannot set the marker.
- Failures end in the SPA, never in a JSON body: a sign in at `/login?error=oidc`, a link at
  `/lists?oidc=link-failed`. A sign in has one answer for every reason.
- A session from the provider keeps the ID token in its server side data, only to send
  `id_token_hint` to the end session endpoint. It reaches the browser once, at sign out:
  `POST oidc/logout` answers the end session URL, which carries the token as `id_token_hint`,
  and the SPA navigates there. Nothing stores it in the browser.

## Tests

- `cmd/wishlist/oidc_test.go` runs the whole flow against a fake ES256 provider through the
  real handler: sign in, rename, link, taken identity, closed registration, logout, and no
  route without a provider.
- `internal/store/identity_db_test.go` runs the SQL against PostgreSQL. It skips locally
  without `WISHLIST_TEST_DATABASE_URL` and fails in CI without it.
- `internal/config/oidc_test.go` covers the partial setting and the secret.
- `charts/wishlist/tests/oidc_test.yaml` covers the chart wiring and its guards.

## The SPA side

- `GET session` answers `oidc_enabled` and, for a session from the provider, `via_oidc`. The
  login page shows the button only for `oidc_enabled`. The button is a page navigation
  (`leaveTo` in `web/src/navigate.ts`) to `GET login`, never a fetch.
- `web/src/oidcLanding.ts` turns the landing markers (`/login?error=oidc`,
  `/lists?oidc=linked`, `/lists?oidc=link-failed`) into one notice and clears the query. The SPA
  has no `/lists` page: `router.ts` redirects it to the dashboard with the query kept.
- Sign out of a `via_oidc` session posts to `oidc/logout` and follows the returned address only
  when it is an absolute http or https URL (`isWebAddress`). The provider returns the browser to
  `/login`.
- No view starts `POST link` yet. The linked landings exist and nothing in the SPA triggers
  them. An account settings page is a later change.

## Privacy

The login cookie and the provider data flow belong in `web/src/legal/PrivacyTextDe.vue` and
`PrivacyTextEn.vue`, in the same pull request as any change to what is stored or sent.
