# internal/guest

The guest API. A guest is whoever holds the share link of a list. The owner side lives in
`internal/webapp/owner` and creates the link there (`PUT` and `DELETE
/api/v1/owner/lists/{id}/share`). Routes, all under `/api/v1/guest/lists/{token}`:

- `GET` the list (`guest.go`).
- `PUT` and `DELETE .../wishes/{id}/reservation`: take (optional `quantity`, default 1, at most
  99, a repeat sets it again) and release (`actions.go`).
- `PUT` and `DELETE .../wishes/{id}/pledge`: pledge to any wish (`amount_cents`, optional
  `name`, a repeat changes it) and withdraw (`actions.go`).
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
- The cookie is in `web/src/legal/PrivacyTextDe.vue` and `PrivacyTextEn.vue`. Change both together.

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
  guest key or id. The one name of another guest is the optional name a guest typed on a pledge
  or comment, which guests of the list see on purpose. `open` and `mine` are derived from the
  key of this guest only.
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
  (list closed for reserving), `has_pledge` (a reservation on a wish that has a pledge),
  `has_reservation` (a pledge on a wish that has a full reservation) and `comment_limit`
  (below). The reasons are listed in `web/src/api/codes.json` (`conflicts`), and
  `owner/codes_test.go` keeps them equal to the `reason*` constants.
- Pledges (owner decision 2026-11-29, changed 2026-11-30): any guest can pledge to any wish, the
  owner marks nothing. Migration 0005 dropped `wishes.group_gift`, and an owner body that still
  sends `group_gift` is a 400 (strict JSON). A pledge is a row of `reservations` with
  `amount_cents`, one per guest and wish (the same unique index). `Pledge` is one upsert after a
  locked read of the wish, so concurrent pledges all succeed and the sum, a window query in
  `GuestWishes`, stays right. The amount is 1 to 1 000 000 000 cents (`store.MaxAmountCents`,
  the owner's price limit, checked by the handler and by the store alike): zero, negative and
  larger is `invalid`, a missing amount `required`. A pledge is made or changed only on an open
  list (`closed` otherwise). The name is optional, trimmed, at most 60 runes (`too_long`).
  Guests see name, amount and a `mine` flag of every pledge (`Wish.Pledges`,
  `Wish.PledgedCents`), never an id or a key. A pledge above `price_cents` is allowed, the SPA
  shows the notice. A pledge does not raise `TakenQuantity`, so `open` of a pledged wish stays
  the wish quantity. Withdraw works on a closed list and answers 404 for a pledge the guest
  does not hold. `Release` deletes only a full reservation and `Withdraw` only a pledge.
- A pledge and a full reservation exclude each other on one wish. `Reserve` and `Pledge` both
  lock the wish row (`for no key update`), so a concurrent pair has one winner and the later one
  sees the committed row of the first. `Reserve` refuses with `ErrHasPledge` when any pledge
  exists, `Pledge` with `ErrHasReservation` when any full reservation exists. That includes the
  guest's own: they release or withdraw first. No database constraint backs this, the lock does.
  `Reserve` takes no amount, so it can never write a pledge row.
  `TestAConcurrentReserveAndPledgeHaveOneWinner` (`internal/store`, PostgreSQL) covers the race.
- The owner sees none of it:
  `TestGuestsPledgeToAWishAndTheOwnerSeesNoPledge` (`cmd/wishlist`) and the walk in
  `blindness_test.go`.
- Comment cap (review of PR 102): a guest key may write `commentLimit` (20) comments per list
  within `commentWindow` (one hour), counted by `GuestStore.CountGuestComments` over the
  comments of that key on that list. Over it the answer is 409 `conflict` with reason
  `comment_limit`, and nothing is stored. The numbers are a first choice and the owner reviews
  them. Known limits: a guest who drops the cookie gets a fresh key, so the general per address
  limit (300 a minute) is the only bound for that case. A deleted comment no longer counts. The
  check and the insert are two statements, so requests in flight at the same moment may pass
  together and overshoot by a few. Reserving and deleting are not capped.
- Field errors are `required`, `too_long` and `invalid` under `details`, never text.
- Bodies are strict JSON, 8 KiB at most, `application/json` only (else 415).
- The owner reads and answers comments (owner decision 2026-11-28). A guest comment is stored
  with visibility `owner`: the owner can read it, and other guests still see every guest comment.
  The guest form shows a warning above the field that the owner can read the comment, in both
  languages. The owner API has `GET /wishes/{id}/comments` and `POST /comments/{id}/reply`
  (`internal/webapp/owner/comments.go`), with their own types `dto.Comment`, `dto.CommentList`
  and `dto.ReplyRequest`. They carry no key, no reservation and no guest identity.
- Who sees an answer: only the guest who wrote the comment it answers, not the other guests of
  the list. That is the smaller exposure of the two the decision allowed. The answer is a
  comment row of the owner with `reply_to` set to the guest's comment (migration 0004, delete
  cascade). `GuestComments` joins the parent and shows an answer only when the parent's
  non empty `guest_key` equals the key of the viewing guest. A guest who deletes the comment
  deletes the answer with it. An answer to a guests only comment, to an answer, or to a foreign
  or missing id is `ErrNotFound`, the same 404 as every foreign row. The guest `Comment` has
  `from_owner` so the SPA can mark the answer.
- No read marker: the owner's act of reading stores nothing, so a guest cannot tell which
  comments the owner read. Do not add one without a decision.
- Blindness test: `cmd/wishlist/guest_test.go`
  `TestGuestsReserveAndCommentAndTheOwnerSeesNoReservation` takes, comments and releases through
  the real handler. It requires the owner's list and wish answers to be byte identical before and
  after, reads the comments through the owner API and requires no reservation trace there, and
  checks that an answer reaches only its author. `internal/webapp/owner/blindness_test.go` is the
  type level half. The comment types needed no `allowedNames` entry, and a `Taken` field on
  `dto.Wish` still fails the walk.
