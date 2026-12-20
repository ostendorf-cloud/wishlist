-- SPDX-License-Identifier: Apache-2.0

-- The guest side. This is the only query file that names the table of what guests took. The
-- owner of a list never learns what was taken, and a test fails when another file names it.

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
SELECT w.id, w.quantity, l.reserve_open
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
