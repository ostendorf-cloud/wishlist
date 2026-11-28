# internal/guest

The guest API. A guest is whoever holds the share link of a list. The owner side lives in
`internal/webapp/owner` and creates the link there (`PUT` and `DELETE
/api/v1/owner/lists/{id}/share`). Routes, all under `/api/v1/guest/lists/{token}`:

- `GET` the list (`guest.go`).
- `PUT` and `DELETE .../wishes/{id}/reservation`: take (optional `quantity`, default 1, at most
  99, a repeat sets it again) and release (`actions.go`).
- `POST .../wishes/{id}/comments` (`body` up to 2000, optional `author` up to 60) and `DELETE
  .../comments/{id}`.
- `GET .../wishes/{id}/picture` (`PicturePattern`, `picture.go`).

## Guest identity (decision, issue 7)

A guest is a random 256 bit key in the cookie `__Host-guest`. The server holds no state for it
and signs nothing.

Why: no signing key has to be deployed or rotated, the value stays out of script reach
(HttpOnly), and a restart or a second replica recognises a guest the same. A signed token would
add a key and nothing a random key does not already give.

- Not signed, not govue's session codec. This departs from the wording of
  `docs/concepts/wishlist.md` before issue 7, which the concept now follows.
- The store sees `SHA-256(cookie value)` as hex, never the cookie value. `keyHash` in
  `identity.go` is the only place that makes it.
- Cookie: HttpOnly, SameSite Lax, Path `/`, 365 days, renewed on every successful visit.
  Secure and the `__Host-` prefix are dropped for `WISHLIST_ALLOW_PLAIN_HTTP` (cookie `guest`).
- A cookie of the wrong shape is replaced, never trusted.
- The SPA never sees the cookie. It learns only `returning` from the response.
- The cookie is in `web/src/legal/PrivacyPage.vue` in both languages. Change both together.

## Rules

- One answer for every refusal: unknown, revoked, archived and malformed token, and the own
  list of a signed in owner (below). One shared `refusal` value, status 404, no `Set-Cookie`.
  The token shape is checked (`internal/sharetoken`) before the store is asked, so timing and
  store errors tell nothing. `TestUnknownRevokedAndMalformedTokensAnswerIdentically` compares
  status, body, headers and whether the store was asked.
  `TestTheOwnRefusalIsTheAnswerOfAnUnknownToken` does the same for the own list.
- The token in the path is the only way in. The one exception: the session is read only to
  refuse the owner of the list on its own link (`Config.Owner`), because the owner testing their
  own link is the likeliest way the blindness would be lost. Any other owner is a guest.
- The check runs after the list is found and before a key is made, so the refusal reads no wish
  and sets no cookie. `webapp.Handler` mounts the guest route in the owner API's route chain
  (rate limit, origin check, session), and `internal/webapp/guests_test.go` proves the session
  middleware runs there.
- The package may not import `internal/auth`, `internal/accounts`, `internal/webapp` or govue's
  session, account and csrf packages, and may name no owner side store type.
  `boundary_test.go` checks it. It sits outside `internal/webapp` because the owner handler
  layer may not reach `GuestStore` (see the root file, "The owner API").
- Responses are explicit copies (`response.go`): no owner id, no share token, no login and no
  name of another guest. `open` and `mine` are derived from the key of this guest only.
- The picture route (`picture.go`) takes the same way in and the same single `refusal`: token
  shape, list by token, owner refusal, then the wish must be on that list. A wish of another list,
  an unknown id and a wish without a picture are that same answer. It reads, makes and sets no
  guest key, writes nothing and logs the route pattern only. The bytes come from
  `picture.Register`, which answers 304 before the store is read.
  `TestAPictureViewLeavesNoGuestKey` pins that `picture.go` names no key or cookie helper.
- A new route needs an entry in `boundary_test.go` (`Pattern*`, pinned by
  `TestEveryGuestRouteHasAMethodAndATokenPath`) and a handler test that includes the refusals.

## Writes (issue 8)

- Every write goes through `enter`, so a bad, unknown or own token is the one 404 `refusal`
  and writes nothing. The wish must belong to the list of the token, else the same refusal.
- A reservation or comment the guest does not hold is a 404, never a 403, so a guest cannot
  probe what another guest holds. `release` and `uncomment` act on the key hash of this guest.
- Conflicts carry `details.reason`: `taken` (the database, a unique index on `(wish_id,
  guest_key)` plus `for no key update` on the wish row, decides, not the handler), `closed`
  (list closed for reserving) and `group_gift` (the pledge flow is not built, so a group gift
  cannot be taken). The reasons are listed in `web/src/api/codes.json` (`conflicts`), and
  `owner/codes_test.go` keeps them equal to the `reason*` constants.
- Field errors are `required`, `too_long` and `invalid` under `details`, never text.
- Bodies are strict JSON, 8 KiB at most, `application/json` only (else 415).
- Comments are stored with visibility `guests`. The owner API has no route that reads them and
  no type that carries them. Whether the owner may read comments and reply is an open owner
  decision: it needs new `dto` types and routes and a review of the blindness allow list.
- Blindness test: `cmd/wishlist/guest_test.go`
  `TestGuestsReserveAndCommentAndTheOwnerSeesNothing` takes, comments and releases through the
  real handler and requires the owner's answers to be byte identical before and after.
  `internal/webapp/owner/blindness_test.go` is the type level half.
