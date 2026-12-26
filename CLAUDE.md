# wishlist

A Go API (`cmd/server`, `internal/`) and a Nuxt app (`apps/app`) for wish lists that guests can take wishes from. The rules of the checks, the commits and the skills are in the plugin `ostendorf-cloud-skills` (`.claude/settings.json`). This file holds only what is specific to this repository.

## The owner never sees a reservation or a pledge

- The owner API, the owner queries and the owner views must not read or send what a guest took. Only `internal/db/queries/guest.sql` may name the tables `reservations` and `pledges`, and only `internal/guest` may use its queries.
- `internal/blindness` holds four guards and their broken fixtures. A change that breaks the rule fails `task check:go-test`. Do not loosen a guard to make a change pass. A new operation is an owner operation unless its tag in `api/openapi.yaml` is `guest`.
- Guest wishes carry `available`, `mine`, `pledges` and `pledged_cents`. Owner wishes never do.
- Owner queries never read `guest_key_hash`, and comments never join `reservations` or `pledges`. The owner sees the name a guest typed for a comment, nothing else about the author. The guard checks both.

## Layout

- `api/openapi.yaml` is the contract. `internal/api/gen` and `packages/api-client/src/schema.d.ts` are generated from it: `task generate`.
- `internal/db/migrations` (goose) and `internal/db/queries` (sqlc, output in `internal/db/sqlcgen`). A new migration is named `YYYYMMDDHHMMSS_name.sql` (UTC), existing files keep their names. Migrations are applied out of order, so a new one must not rely on an unmerged one.
- `internal/objectstore` is the S3 client for the wish pictures, `internal/picture` checks an upload from its bytes and decides the answer for a picture request. Neither may reach the database or name a reservation. The picture of a shared wish comes from the wish and its list alone.
- `internal/auth` sign-up (closed unless `WISHLIST_SIGNUP_ENABLED` is set), login, sign-in through OIDC, sessions, CSRF. `internal/owner`, `internal/guest` the two sides. `internal/mcp` the MCP endpoint `/api/mcp` behind API tokens (owner side, calls `internal/owner`). `internal/httpserver` the middleware and the routing.
- TOTP secrets are encrypted with `WISHLIST_TOTP_KEY` (AES-256-GCM) and recovery codes are stored only as hashes.
- `apps/docs` is the Nuxt site of the user documentation (duxt), `docs/` holds its pages in English and `docs/de/` in German, and `build/docs` is its image. The API reference is built from `api/openapi.yaml`. `task check:docs-*` are its checks.
- `apps/landing` is the public landing page of my-wishes, a prerendered Nuxt site, and `build/landing` is its image on static-server. Its locales are `en-US` and `de-DE`. It sets no cookie and keeps a chosen language under `ui-locale` in the local storage. Besides the start page it has the pages `imprint` and `privacy`. Its own legal text is in `apps/landing/app/legal`: a change of what the app stores, shows or deletes changes that text in both languages. It links to the app and knows no path of it: `/s/<token>` answers 404 there. Its pictures in `public/screenshots` and `public/og` are made by `task landing:screenshots` and `task landing:og-images`.
- `charts/wishlist` is the Helm chart of the API, the app and, when enabled, the docs (`docs.enabled`) and the landing page (`landing.enabled`, on its own host). Its `README.md` is generated: `task generate` runs helm-docs. The checks are `task check:chart-lint`, `check:chart-unittest`, `check:chart-kubeconform`, `check:chart-docs` and `check:chart-install` (a k3s cluster in a container, with the images from `task image`). `task release:chart` packages and publishes it with the images.
- Cookies are `__Host-wishlist_session`, `__Host-wishlist_csrf`, `__Host-wishlist_guest` and `__Host-wishlist_oidc`. Only hashes of tokens are stored.
- Go tests run against real PostgreSQL. Set `WISHLIST_TEST_POSTGRES_URL` to use one that is already running, otherwise Compose starts one.
- The app has the locales `de-DE` and `en-US`, and so has the landing page. Every text is a message key in `apps/app/i18n/locales` or `apps/landing/i18n/locales`. Colors live in `apps/app/app/assets/css/app.css` and, for the landing page, `apps/landing/app/assets/css/landing.css` only.

## Commands

- `task dev` runs PostgreSQL and SeaweedFS (the object store of the pictures), the API with reload, the app with reload and the landing page with reload (`task dev:landing`). `task up` runs the built images.
- `task check` runs every check, `task check:<name>` one.
