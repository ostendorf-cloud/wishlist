-- SPDX-License-Identifier: Apache-2.0

-- The guest side. This is the only query file that names the tables reservations and pledges, which
-- hold what guests took and pledged. The owner of a list never learns either, and a test fails when
-- another file names them.

-- name: GetSharedList :one
SELECT id, title, occasion, event_date, greeting, reserve_open
FROM lists
WHERE share_token = @share_token AND NOT archived;

-- name: ListSharedWishes :many
SELECT w.id, w.title, w.description, w.url, w.shop, w.price_cents, w.currency, w.priority, w.quantity, w.image_id,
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
SELECT w.id, w.title, w.description, w.url, w.shop, w.price_cents, w.currency, w.priority, w.quantity, w.image_id,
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

-- name: GetSharedImage :one
-- A picture that a wish of the list with this share token shows. An archived wish and a
-- picture that no wish of the list uses give no row.
SELECT i.content_type, i.data
FROM wish_images i
WHERE i.id = @image_id
  AND EXISTS (
      SELECT 1
      FROM wishes w
      JOIN lists l ON l.id = w.list_id
      WHERE w.image_id = i.id AND l.share_token = @share_token AND NOT l.archived AND NOT w.archived
  );

-- name: ListMyComments :many
-- The comments of one guest on the wishes of a list, oldest first. No other guest's row is read.
SELECT c.id, c.wish_id, c.name, c.body, c.created_at
FROM comments c
JOIN wishes w ON w.id = c.wish_id
WHERE w.list_id = @list_id AND NOT w.archived AND c.guest_key_hash = @guest_key_hash
ORDER BY c.created_at, c.id
LIMIT @max_rows;

-- name: ListMyAnswers :many
-- The answers to the comments of one guest on a list, oldest first.
SELECT a.id, a.comment_id, a.body, a.created_at
FROM comment_answers a
JOIN comments c ON c.id = a.comment_id
JOIN wishes w ON w.id = c.wish_id
WHERE w.list_id = @list_id AND NOT w.archived AND c.guest_key_hash = @guest_key_hash
ORDER BY a.created_at, a.id
LIMIT @max_rows;

-- name: ListMyWishComments :many
-- The same as ListMyComments for one wish.
SELECT id, wish_id, name, body, created_at
FROM comments
WHERE wish_id = @wish_id AND guest_key_hash = @guest_key_hash
ORDER BY created_at, id
LIMIT @max_rows;

-- name: ListMyWishAnswers :many
-- The same as ListMyAnswers for one wish.
SELECT a.id, a.comment_id, a.body, a.created_at
FROM comment_answers a
JOIN comments c ON c.id = a.comment_id
WHERE c.wish_id = @wish_id AND c.guest_key_hash = @guest_key_hash
ORDER BY a.created_at, a.id
LIMIT @max_rows;

-- name: CountMyComments :one
SELECT count(*)::int
FROM comments
WHERE wish_id = @wish_id AND guest_key_hash = @guest_key_hash;

-- name: CountWishComments :one
SELECT count(*)::int
FROM comments
WHERE wish_id = @wish_id;

-- name: CreateComment :one
INSERT INTO comments (id, wish_id, guest_key_hash, name, body, created_at, updated_at)
VALUES (@id, @wish_id, @guest_key_hash, @name, @body, @now, @now)
RETURNING id;

-- name: DeleteMyComment :execrows
-- Deletes the comment of this guest on this wish, with its answers. Another guest's comment is not found.
DELETE FROM comments
WHERE id = @id AND wish_id = @wish_id AND guest_key_hash = @guest_key_hash;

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
