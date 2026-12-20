-- SPDX-License-Identifier: Apache-2.0

-- Every query of the owner is scoped to the owner of the session, through the list of the wish.

-- name: CreateWish :one
INSERT INTO wishes (id, list_id, title, description, url, shop, price_cents, currency, priority, quantity,
                    position, created_at, updated_at)
SELECT @id, l.id, @title, @description, @url, @shop, @price_cents, @currency, @priority, @quantity,
       COALESCE((SELECT max(w.position) + 1 FROM wishes w WHERE w.list_id = l.id), 0), @now, @now
FROM lists l
WHERE l.id = @list_id AND l.owner_id = @owner_id
RETURNING id, list_id, title, description, url, shop, price_cents, currency, priority, quantity, position,
          archived, created_at, updated_at;

-- name: ListWishes :many
SELECT w.id, w.list_id, w.title, w.description, w.url, w.shop, w.price_cents, w.currency, w.priority,
       w.quantity, w.position, w.archived, w.created_at, w.updated_at
FROM wishes w
JOIN lists l ON l.id = w.list_id
WHERE w.list_id = @list_id AND l.owner_id = @owner_id
ORDER BY w.position, w.id
LIMIT @max_rows;

-- name: GetWish :one
SELECT w.id, w.list_id, w.title, w.description, w.url, w.shop, w.price_cents, w.currency, w.priority,
       w.quantity, w.position, w.archived, w.created_at, w.updated_at
FROM wishes w
JOIN lists l ON l.id = w.list_id
WHERE w.id = @id AND l.owner_id = @owner_id;

-- name: UpdateWish :one
UPDATE wishes w
SET title = @title,
    description = @description,
    url = @url,
    shop = @shop,
    price_cents = @price_cents,
    currency = @currency,
    priority = @priority,
    quantity = @quantity,
    archived = @archived,
    updated_at = @now
FROM lists l
WHERE w.id = @id AND l.id = w.list_id AND l.owner_id = @owner_id
RETURNING w.id, w.list_id, w.title, w.description, w.url, w.shop, w.price_cents, w.currency, w.priority,
          w.quantity, w.position, w.archived, w.created_at, w.updated_at;

-- name: DeleteWish :execrows
DELETE FROM wishes w
USING lists l
WHERE w.id = @id AND l.id = w.list_id AND l.owner_id = @owner_id;
