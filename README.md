# wishlist

Shared wish lists with reservations the owner never sees.

## What it does

A Go service serves a Vue 3 single page application built on the organisation's own `govue`
framework. This is a rewrite of an earlier, server-rendered wishlist application; see
`AGENTS.md` for the feature set that rewrite carries forward and what this milestone leaves
out.

## Install

```sh
task setup
```

Installs the pinned toolchain (Go, Node, pnpm, and the lint and release tooling) through
`mise`.

## Use

```sh
task web:build   # builds the SPA into cmd/wishlist/dist
task build        # compiles the wishlist binary into bin/wishlist
bin/wishlist
```

The binary reads its configuration from the environment; see the Configuration table below.
`/healthz`, `/readyz` and `/metrics` answer on a second listener, the metrics port
(`METRICS_ADDR`), never on the public one.

## Configuration

| Variable | Purpose | Default |
| --- | --- | --- |
| `ADDR` | Address the public HTTP server listens on | `:8080` |
| `METRICS_ADDR` | Address the metrics port listens on: `/healthz`, `/readyz` and `/metrics` | `:8081` |
| `LOG_LEVEL` | `debug`, `info`, `warn` or `error` | `info` |
| `DB_HOST` | PostgreSQL host | required |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_NAME` | Database name | required |
| `DB_USER` | Database role | required |
| `DB_PASSWORD` or `DB_PASSWORD_FILE` | The role's password, directly or from a file. Never both | required |
| `DB_SSLMODE` | `disable`, `allow`, `prefer`, `require`, `verify-ca` or `verify-full` | `require` |
| `DB_SSLROOTCERT` | Path of a PEM file with the root certificate that signed the server's certificate. Required for `verify-ca` and `verify-full`, optional for `require` (which then checks the chain like `verify-ca`), refused for `disable`, `allow` and `prefer` | unset |
| `DB_MAX_CONNS` | Pool size per pod, 1 to 100 | `10` |
| `DB_CONNECT_TIMEOUT` | One attempt to open a connection, 1s to 1m | `5s` |
| `OPERATOR_NAME`, `OPERATOR_STREET`, `OPERATOR_POSTAL_CODE`, `OPERATOR_CITY`, `OPERATOR_EMAIL` | The operator of the site, shown on the imprint and the privacy page. Required: the service does not start without them | none |
| `OPERATOR_COUNTRY`, `OPERATOR_PHONE`, `OPERATOR_REPRESENTATIVE`, `OPERATOR_REGISTER`, `OPERATOR_VAT_ID`, `OPERATOR_CONTENT_RESPONSIBLE`, `OPERATOR_DATA_PROTECTION` | Optional facts of the operator, left out of the pages when unset | unset |
| `SITE_URL` | Public origin of the site; its bare host is sent to Umami as the hostname | `https://my-wishes.de` |
| `TRUSTED_PROXIES` | Comma separated addresses or CIDRs of the proxies in front of the service, whose `X-Forwarded-For` is believed. Behind a proxy without it no view is counted | unset |
| `UMAMI_URL` | Base URL of a Umami instance; page views are reported to it from the server | unset |
| `UMAMI_WEBSITE_ID` | Umami website id (a UUID) | unset |
| `UMAMI_TIMEOUT`, `UMAMI_QUEUE_SIZE` | Optional govue settings: post timeout and queue size | `5s`, `256` |
| `OIDC_ISSUER`, `OIDC_CLIENT_ID` | OIDC provider and client. Off unless these and the client secret are all set; a partial setting stops the start | unset |
| `OIDC_CLIENT_SECRET` or `OIDC_CLIENT_SECRET_FILE` | The client secret, directly or from a file. Never both | unset |
| `OBJECT_STORE_ENDPOINT` | S3 compatible gateway (SeaweedFS) with a scheme and no bucket, for example `http://seaweedfs-s3:8333`. Unset turns the picture upload off. When any `OBJECT_STORE_` variable is set, all five are required | unset |
| `OBJECT_STORE_REGION`, `OBJECT_STORE_BUCKET` | Signing region and the existing bucket | unset |
| `OBJECT_STORE_ACCESS_KEY` or `OBJECT_STORE_ACCESS_KEY_FILE`, `OBJECT_STORE_SECRET_KEY` or `OBJECT_STORE_SECRET_KEY_FILE` | The gateway's keys, directly or from a file. Never both | unset |

A deployment should use `DB_SSLMODE=verify-full` with `DB_SSLROOTCERT`: the service then checks
that the server's certificate is signed by that root and names the host it connects to. `require`
encrypts the connection and checks nothing, so anybody on the path can pose as the database.
`verify-ca` checks the signature and not the host name. `DB_SSLROOTCERT` is read once at start,
and a file that is missing or holds no PEM certificate stops the start with the variable named.
Client certificates are not supported.

Every secret-shaped variable has a `_FILE` twin. The schema is applied at startup, and
`/readyz` stays unready until the database is reachable and the schema is applied.
`WISHLIST_TEST_DATABASE_URL` is read by the tests only, see `AGENTS.md`. Everything else
`AGENTS.md`'s "Scope of this milestone" lists stays out of scope.

## Operator on the legal pages

The imprint and the privacy page name the operator from the `OPERATOR_*` variables above.

- The facts are in the served HTML, so a visitor without JavaScript, a crawler and a saved page
  read them. The build holds only tokens, and the server fills them when it starts.
- The same facts also reach the page script through a meta tag, which renders the same lines
  with a `mailto:` and a `tel:` link.
- An optional fact that is unset leaves its whole line out.
- A required fact that is missing, or a build without the tokens, stops the start.
- The imprint section "Editorially responsible" shows the address in the HTML even when
  `OPERATOR_CONTENT_RESPONSIBLE` is set. The script then shows that person only.

## OIDC sign in

OIDC is a second way in beside the own account. Without `OIDC_ISSUER`, `OIDC_CLIENT_ID` and a
client secret the login page offers the own account only.

- Register `SITE_URL/api/v1/account/oidc/callback` as the redirect URL at the provider.
- Register `SITE_URL/login` as the post logout redirect URL.
- The owner row is matched by the issuer and the subject, never by the email address.
- A signed in owner can link an identity through the API (`POST oidc/link`) only. No page starts
  it until the account settings page exists. Two accounts never merge by email.
- An unknown identity creates a new owner only while `REGISTRATION_OPEN` is `true`.

## Guests

A guest opens the share link of a list, needs no account and can reserve a wish, release it
again, and comment on it.

- A guest is a random key in the cookie `__Host-guest`. The database holds only its SHA-256 value.
- Routes: `PUT` and `DELETE /api/v1/guest/lists/{token}/wishes/{id}/reservation`, `POST
  /api/v1/guest/lists/{token}/wishes/{id}/comments` and `DELETE
  /api/v1/guest/lists/{token}/comments/{id}`.
- A taken wish shows as taken to other guests. Two guests cannot hold the same wish: a unique
  index in the database enforces it.
- Any guest can pool money for any wish: `PUT` and `DELETE
  /api/v1/guest/lists/{token}/wishes/{id}/pledge`. A pledge and a full reservation exclude each
  other on one wish, and the owner sees neither.
- The owner never learns that a wish is reserved or who reserved it, and the owner API sends no
  reservation.
- The owner can read the comments on a wish and answer one: `GET
  /api/v1/owner/wishes/{id}/comments` and `POST /api/v1/owner/comments/{id}/reply`. The guest
  form says so in a warning above the comment field. Other guests of the list see the guest
  comments. An answer is shown only to the guest who wrote the comment it answers. The guest
  sees no sign of which comments the owner read.
- The privacy text names what a reservation and a comment store, see `PrivacyTextDe.vue` and `PrivacyTextEn.vue`.

## Wish pictures

The owner can upload one picture per wish, kept in an S3 compatible object store (the SeaweedFS
gateway) and served from this origin.

- Off unless `OBJECT_STORE_ENDPOINT` is set. The bucket must exist, the service never creates it.
- PNG, JPEG, GIF and WebP, 5 MiB at most, 6000 pixels a side at most. The server checks the
  bytes, never the file name or the browser's content type.
- `PUT` and `DELETE /api/v1/owner/wishes/{id}/picture`, and `GET` on the same path for the owner.
  An upload replaces the wish's `image_url`.
- The picture is stored unchanged, so metadata inside it, such as EXIF, stays.
- `GET /api/v1/guest/lists/{token}/wishes/{id}/picture` serves the picture to a guest of a shared
  list. It sets no cookie and writes nothing. A guest wish carries `has_picture`.
- The wish form offers the file input once the wish is saved. Without an object store the
  upload answers 404 and a picture that does not load leaves no slot on the card.

## MCP server

An assistant can read and change the owner's own wish lists through an MCP endpoint, behind an
API token. The decision is in `docs/adr/0002-mcp-server.md`, the guide for the assistant in
`skills/wishlist-mcp/SKILL.md`.

- Endpoint: `POST /mcp` with `Authorization: Bearer <token>`, `Content-Type: application/json`
  and an `Accept` header naming both `application/json` and `text/event-stream`. The protocol
  layer is the official Go SDK, stateless, with JSON answers. No stream, no session, no batch.
- Tools: `list_wishlists`, `list_items`, `add_item`, `change_item`, `remove_item`. A token has
  the scope `read` or `write`, and `write` includes `read`.
- The owner mints a token with `POST /api/v1/owner/mcp-tokens` and revokes one with `DELETE
  /api/v1/owner/mcp-tokens/{id}`. `GET /api/v1/owner/mcp-tokens` lists the live tokens with id,
  name, scope and expiry. The secret is shown once, at the mint. An owner holds up to 10 live
  tokens, one per client. A mint revokes none of them, and the 11th is refused with 409 and the
  reason `token_limit`. A token lives 90 days unless the request says otherwise.
- The database holds the SHA-256 value of the token only.
- The settings page at `/settings`, linked in the header of a signed in owner, lists the tokens
  and mints and revokes them. A mint offers a lifetime of 30, 90 or 365 days, starting on 90,
  sent as `expires_in_days`. The secret is shown once with a copy action and is never read
  again. An expired token still holds a slot until it is revoked, so the page lists it apart
  and revokes it after a question. A signed in owner calls the routes with the session cookie
  and the CSRF token.
- No tool returns a reservation, a pledge, a comment or the name of a guest.
- A tool checks an item with the same rules as the owner API, so both refuse the same input.
- Every call writes a row to `mcp_audit` (token, tool, id, outcome, time). It holds no client
  address and no wish content. A request with a revoked or expired token leaves one row too,
  without the secret.
- Limits: 60 calls per minute per token, 10 failed attempts per 15 minutes per client address.
  A client address with no failed attempts left is refused with 429 before the token is read,
  so a valid token from it is refused too until the budget refills.
- The privacy text names what the token and the audit store, see `PrivacyTextDe.vue` and
  `PrivacyTextEn.vue`.

## Page view counting

Counting is off unless `UMAMI_URL` and `UMAMI_WEBSITE_ID` are both set. Setting only one stops
the start.

- With counting on, the server reports one page view to Umami after it served the page.
  Counting needs no script in the browser, sets no cookie and stores nothing on the device.
- Reported: the page as the route pattern, never the path, an id, a share token or a query
  string, the origin of the referring site, the browser language, the user agent and the client
  address shortened to its first three bytes (IPv4) or six (IPv6).
- Not counted: a visitor who sends Do Not Track or Global Privacy Control, prefetch, the API,
  assets, health and metrics routes, and anything that is not a successful HTML page.
- A guest's reservation and share routes are never reported by id or token: only the pattern is.
- The privacy text states the operator's facts, which the code cannot show: Umami and the site
  run on the owner's own hardware in Germany, access logs are kept 30 days, Umami data 14
  months, the legal basis is Art. 6(1)(f) GDPR (accounts: Art. 6(1)(b)). Change them in
  `operator.ts`, the privacy texts and `legalTexts.test.ts` together.
- The text lives in `web/src/legal/PrivacyTextDe.vue` and `PrivacyTextEn.vue`.

## Metrics

`/metrics` on the metrics port serves the Go runtime, the HTTP requests and the business events.
No metric has a label for an account, list, wish, share token, mail address, address or path.

| Metric | Counts |
| --- | --- |
| `wishlist_lists_created_total` | Lists created |
| `wishlist_wishes_created_total` | Wishes created, owner API and MCP endpoint |
| `wishlist_wishes_deleted_total` | Wishes deleted, owner API and MCP endpoint |
| `wishlist_share_tokens_set_total` | Share links set or rotated, not turned off |
| `wishlist_wishes_reserved_total` | Reservations written by guests, changes included |
| `wishlist_accounts_created_total` | Local accounts created by a signup |
| `wishlist_mcp_tokens_created_total` | MCP tokens created |
| `http_requests_total` | Requests by method, route pattern and status |
| `http_request_duration_seconds` | Request time by method, route pattern and status |
| `http_requests_in_flight` | Requests being handled |

A counter moves only after the write succeeded. The scrape rule is a separate chart issue.

## Container

```sh
docker compose up --build
```

Builds the multi-stage `Dockerfile` (frontend, static Go binary, then a minimal non-root
runtime stage with no shell) and serves the site at `http://localhost:8080`.
The published image targets `linux/amd64` and `linux/arm64` through one manifest list.
`docker-compose.yaml` is for local development only; see `charts/wishlist/README.md` for a
cluster installation.

## Development

```sh
task setup
task check
```

`task check` runs every lint, build and test target one after another; `task --list` shows
them individually. `task web:build` has to run before `task build` or `task test:go` can
compile `cmd/wishlist`, since it embeds the built frontend; both already declare that
dependency, so running either one through Task is enough.

Releases are driven by [release-me](https://github.com/ostendorf-cloud/release-me):
Conventional Commits decide the version, and merging the release pull request it maintains
cuts the release. `CHANGELOG.md` is generated, never hand edited.

## License

[Apache-2.0](LICENSE).
