-- SPDX-License-Identifier: Apache-2.0

-- The guest side. This is the only query file that names the tables reservations and pledges, which
-- hold what guests took and pledged. The owner of a list never learns either, and a test fails when
-- another file names them.

-- name: GetSharedList :one
SELECT id, title, occasion, event_date, greeting, reserve_open
FROM lists
WHERE share_token = @share_token AND NOT archived;

-- name: ListSharedWishes :many
SELECT w.id, w.title, w.description, w.url, w.shop, w.price_cents, w.currency, w.priority, w.quantity,
       w.image_key,
       COALESCE(sum(r.quantity), 0)::int AS taken,
       COALESCE(sum(r.quantity) FILTER (WHERE r.guest_key_hash = @guest_key_hash), 0)::int AS mine_quantity,
       COALESCE(max(r.state) FILTER (WHERE r.guest_key_hash = @guest_key_hash), '')::text AS mine_state,
       COALESCE(max(r.guest_name) FILTER (WHERE r.guest_key_hash = @guest_key_hash), '')::text AS mine_name
FROM wishes w
LEFT JOIN reservations r ON r.wish_id = w.id
WHERE w.list_id = @list_id AND NOT w.archived
GROUP BY w.id
ORDER BY w.position, w.id
LIMIT @max_rows;

-- name: LockSharedWish :one
-- Locks the wish row, so two guests who take the last piece at once are served one after the other.
-- A pledge takes the same lock, then reads the other table, so a reservation and a pledge that
-- arrive together have one winner.
SELECT w.id, w.quantity, w.price_cents, l.reserve_open
FROM wishes w
JOIN lists l ON l.id = w.list_id
WHERE w.id = @wish_id AND l.share_token = @share_token AND NOT l.archived AND NOT w.archived
FOR UPDATE OF w;

-- name: CountTakenByOthers :one
SELECT COALESCE(sum(quantity), 0)::int
FROM reservations
WHERE wish_id = @wish_id AND guest_key_hash <> @guest_key_hash;

-- name: UpsertReservation :one
INSERT INTO reservations (id, wish_id, guest_key_hash, guest_name, quantity, state, created_at, updated_at)
VALUES (@id, @wish_id, @guest_key_hash, @guest_name, @quantity, @state, @now, @now)
ON CONFLICT (wish_id, guest_key_hash) DO UPDATE
SET guest_name = EXCLUDED.guest_name,
    quantity = EXCLUDED.quantity,
    state = EXCLUDED.state,
    updated_at = EXCLUDED.updated_at
RETURNING quantity, state, guest_name;

-- name: DeleteReservation :execrows
DELETE FROM reservations
WHERE wish_id = @wish_id AND guest_key_hash = @guest_key_hash;

-- name: SharedWishInList :one
-- Whether a wish is on the shared list. A release needs this and nothing about the wish.
SELECT w.id
FROM wishes w
JOIN lists l ON l.id = w.list_id
WHERE w.id = @wish_id AND l.share_token = @share_token AND NOT l.archived;

-- name: HasReservation :one
SELECT EXISTS (
    SELECT 1 FROM reservations WHERE wish_id = @wish_id AND guest_key_hash = @guest_key_hash
) AS has_reservation;

-- name: GetSharedWish :one
SELECT w.id, w.title, w.description, w.url, w.shop, w.price_cents, w.currency, w.priority, w.quantity,
       w.image_key,
       COALESCE(sum(r.quantity), 0)::int AS taken,
       COALESCE(sum(r.quantity) FILTER (WHERE r.guest_key_hash = @guest_key_hash), 0)::int AS mine_quantity,
       COALESCE(max(r.state) FILTER (WHERE r.guest_key_hash = @guest_key_hash), '')::text AS mine_state,
       COALESCE(max(r.guest_name) FILTER (WHERE r.guest_key_hash = @guest_key_hash), '')::text AS mine_name
FROM wishes w
JOIN lists l ON l.id = w.list_id
LEFT JOIN reservations r ON r.wish_id = w.id
WHERE w.id = @wish_id AND l.share_token = @share_token AND NOT l.archived AND NOT w.archived
GROUP BY w.id;

-- name: GetSharedWishImageKey :one
-- The access check of the picture of a guest. It reads the wish and the list and nothing else: a
-- reserved wish and a free wish must give the same answer.
SELECT w.image_key
FROM wishes w
JOIN lists l ON l.id = w.list_id
WHERE w.id = @wish_id AND l.share_token = @share_token AND NOT l.archived AND NOT w.archived;

-- name: HasPledges :one
SELECT EXISTS (
    SELECT 1 FROM pledges WHERE wish_id = @wish_id
) AS has_pledges;

-- name: HasAnyReservation :one
SELECT EXISTS (
    SELECT 1 FROM reservations WHERE wish_id = @wish_id
) AS has_any_reservation;

-- name: SumPledgedByOthers :one
SELECT COALESCE(sum(amount_cents), 0)::bigint
FROM pledges
WHERE wish_id = @wish_id AND guest_key_hash <> @guest_key_hash;

-- name: GetOwnPledge :one
SELECT amount_cents FROM pledges WHERE wish_id = @wish_id AND guest_key_hash = @guest_key_hash;

-- name: UpsertPledge :one
INSERT INTO pledges (id, wish_id, guest_key_hash, guest_name, amount_cents, created_at, updated_at)
VALUES (@id, @wish_id, @guest_key_hash, @guest_name, @amount_cents, @now, @now)
ON CONFLICT (wish_id, guest_key_hash) DO UPDATE
SET guest_name = EXCLUDED.guest_name,
    amount_cents = EXCLUDED.amount_cents,
    updated_at = EXCLUDED.updated_at
RETURNING amount_cents;

-- name: DeletePledge :execrows
DELETE FROM pledges
WHERE wish_id = @wish_id AND guest_key_hash = @guest_key_hash;

-- name: ListSharedPledges :many
SELECT p.wish_id, p.guest_name, p.amount_cents, (p.guest_key_hash = @guest_key_hash)::boolean AS mine
FROM pledges p
JOIN wishes w ON w.id = p.wish_id
WHERE w.list_id = @list_id AND NOT w.archived
ORDER BY p.wish_id, p.created_at, p.id;

-- name: ListPledgesOfWish :many
SELECT wish_id, guest_name, amount_cents, (guest_key_hash = @guest_key_hash)::boolean AS mine
FROM pledges
WHERE wish_id = @wish_id
ORDER BY created_at, id;
