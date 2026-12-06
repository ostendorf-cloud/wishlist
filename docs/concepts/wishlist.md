# wishlist

The rewrite of `old_wishlist` as a Go API behind a Vue SPA on govue.

## Problem

- `old_wishlist` renders HTML from Go templates; every other `ostendorf-cloud` application is a
  Go API behind a Vue SPA on govue, so this one no longer matches how the organisation builds,
  deploys and operates its services.
- The owner of a list must never learn what a guest reserved. `old_wishlist` kept that promise by
  never putting reservation data into any page the owner's browser could load, a property of its
  queries and its template data, proven by tests on both. A rewrite that talks JSON instead of
  rendering HTML removes the mechanism that test relied on without removing the requirement.
- Adding a wish from a shop link costs the owner a title, a picture and a price typed or copied by
  hand; `old_wishlist`'s own form never pulled any of the three off the page automatically.

## Goals

- The feature set of `old_wishlist` works unchanged in meaning: owner sign in, lists, wishes,
  images in an object store, share tokens, guests reserving and releasing, comments, two
  languages, link previews when adding a wish.
- The owner signs in with an own account first: an email address, a password and TOTP, through
  govue's `account` package over this service's own tables, with a cookie session and a CSRF
  token. OIDC comes later as a second way in to the same owner row. Passkeys are a later
  second factor next to TOTP, so no account assumes exactly one.
- A reservation stays blind to the owner, and that guarantee has its own test in this repository,
  not only a review, the same way `old_wishlist`'s `blind_test.go` and `blindness_test.go` did.
- A guest reaches a shared list and can reserve, release and comment without creating an account or
  logging in. The owner reads the comments and can answer one, and the guest form warns about
  that. An answer reaches only the guest who wrote the comment. Decided on 2026-11-28 in issue 8.
- Importing a wish from a product link yields a usable title, picture and price for a large shop,
  which `old_wishlist`'s own form never did.
- The service matches this repository's existing scaffold: Go API, Vue SPA, health, readiness and
  metrics on govue's metrics port, one Helm chart, one CI.

## Non goals

- A new database or object store. PostgreSQL through pgx stays as it is. The service runs no
  identity provider of its own: the owner accounts are local credentials, and OIDC, when it
  comes, is a second way in to the same owner row.
- Any capability `old_wishlist` does not have, including any view that gives the owner reservation
  data for support or debugging.
- The exact JSON shape of every endpoint; that is implementation, not this concept.
- A new guest capability such as an account, a notification, or a wishlist the guest keeps.

## Approach

- One Go process serves two HTTP surfaces on the public listener, as `old_wishlist` served two
  route groups: an owner API behind govue's account, session and CSRF packages (own accounts,
  OIDC later as a second way in), and a guest API
  reached only by share token, never by login. Health, readiness and metrics stay on govue's
  metrics port, as the scaffold already has them.
- The store layer keeps `old_wishlist`'s split: the guest-only queries, including reservations,
  live in one file; every other store file is checked, the same way, for a SQL string naming the
  reservations table.
- The handler layer keeps `old_wishlist`'s second check in a new shape: no owner API response type
  may reach a type that carries a reservation, checked by a test over the Go types the JSON
  encoder serialises, in place of the old reflection test over Go template page data. See
  ADR 0001.
- A guest's own identity is a random, unsigned key in an HttpOnly cookie of its own, minted on the
  first visit to a share link; the store sees only its SHA-256 value. It is what lets a guest
  release their own reservation or delete their own comment on a later visit. Decided in issue 7,
  see `internal/guest/AGENTS.md`: a signature adds a key to deploy and rotate and gives nothing a
  random key does not.
- Link import stays an owner-only action, as `old_wishlist`'s `handlePreview` already was: the
  fetch keeps `old_wishlist`'s SSRF guard unchanged in meaning — scheme check, redirect
  re-validation, DNS-resolved address class check against private, loopback, link-local, CGNAT and
  documentation ranges, and a bounded size, time and content type.
- The API returns data and stable keys, not rendered text. The Vue SPA carries the locale catalog
  and the fallback chain `old_wishlist` ran server side: explicit choice, then cookie, then
  Accept-Language, then a default.
- The imprint and the privacy page name the operator without a script. The prerender writes
  govue's `operator.Fill` tokens into the text, and the server fills them at start from the
  `OPERATOR_*` variables, so no operator fact sits in the repository or the build. The page
  script renders the same lines from a meta tag. See "Legal pages" in `AGENTS.md`.
- Images, share tokens, reserving, releasing and comments carry over in meaning, as API endpoints
  in place of form posts.

## Group gifts

Decided on 2026-11-29 in issue 8, changed on 2026-11-30. The first decision let the owner mark a
wish as a group gift. The owner no longer marks anything: any guest can pool money for any wish.

- A pledge and a full reservation exclude each other on one wish. Once a guest reserved it, a
  pledge is refused (`has_reservation`). Once a pledge exists, a reservation is refused
  (`has_pledge`). A guest releases or withdraws their own first to switch.
- A guest pledges a free amount in whole cents. The amounts of all guests add up against the
  wish's price, the target. A guest may change or withdraw their own pledge, and nobody else's.
- Guests see the optional name (at most 60 characters) and the amount of every pledge, so they can
  tell what is still open. The pledge of the viewer is marked.
- A pledge above the open rest is allowed. The guest sees a notice, nothing is refused. A wish
  without a price has no target and no notice. The sum is a query over the pledges of the wish,
  so concurrent pledges cannot lose one.
- The store takes the lock of the wish row for a reservation and for a pledge, so a reservation
  and a pledge that arrive together have one winner. The database has no constraint for it.
- The column `wishes.group_gift` is dropped by migration 0005. A wish that carried the flag is a
  normal wish now. No pledge existed when it went.
- The owner sees nothing of it: no name, amount, sum or fact that a pledge exists. A pledge is a
  reservation row, so ADR 0001 covers it without a new mechanism. The reflection test and the
  query file test cover the new types and queries.
- A guest can withdraw a pledge on a closed list, because withdrawing only gives back.

## Metrics

The metrics port serves `/metrics` for Grafana. The names follow
`<app>_<noun>_<verb>_total` with the prefix `wishlist`. No metric has a label, so no account, list,
wish, share token, mail address, address or path can reach a series.

- `wishlist_lists_created_total`: lists created.
- `wishlist_wishes_created_total`: wishes created, through the owner API and the MCP endpoint.
- `wishlist_wishes_deleted_total`: wishes deleted, through the owner API and the MCP endpoint.
- `wishlist_share_tokens_set_total`: share links set or rotated. Turning a link off is not counted.
- `wishlist_wishes_reserved_total`: reservations written by guests. A changed reservation counts too.
- `wishlist_accounts_created_total`: local accounts created by a signup.
- `wishlist_mcp_tokens_created_total`: MCP tokens created.
- `http_requests_total`, `http_request_duration_seconds` and `http_requests_in_flight`: govue's
  request metrics, labelled by method, route pattern and status, never by path.

A counter moves only after the write succeeded. `internal/usage` wraps the interfaces of the
store and counts there, so the store and the handlers import no Prometheus. The counters of the
MCP audit queue (`mcp_refusal_audits_*`) and of the page views (`analytics_views_dropped_total`)
are older and unchanged.

## Alternatives

- Render HTML server side and add a JSON API alongside it for interactivity: dropped, it keeps two
  rendering paths to hold blind instead of one, and it does not reach parity with the other
  `ostendorf-cloud` applications, which is the reason for this rewrite.
- A privileged endpoint that lets the owner's dashboard read a reservation for support purposes:
  dropped, it reopens exactly the leak the blindness property forbids; `old_wishlist` never had one
  either.
- An account for every guest, by magic link or password: dropped, `old_wishlist` works without one,
  and an account adds a login surface to a feature, reserving a gift, that works better anonymous.

- The owner's account is the owner row. The session keys on the row id, never on an email
  address or a provider subject, so a second way in (OIDC, passkeys) maps to the same id.
  Sessions live in the memory of one process until a shared session store exists, which is why
  the chart allows one replica.

## Open questions

- Whether an imported price is written to the wish only once the owner saves the form, matching
  `old_wishlist`, or earlier — decide in the link-import implementation issue.
- What the SPA shows when a shop blocks or times out the import fetch: empty fields for the owner
  to fill by hand, matching `old_wishlist`, or an explicit error — decide in the same issue.
- The locale negotiation contract between the SPA and the API: header, query parameter or cookie,
  and which side owns the decision — decide before the i18n implementation issue.

## Related decisions

- [ADR 0001](../adr/0001-blind-reservations.md): a reservation is blind by construction, not by an
  authorization check.

## License

Apache-2.0, like the other `ostendorf-cloud` applications.
