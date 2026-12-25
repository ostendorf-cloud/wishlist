-- SPDX-License-Identifier: Apache-2.0

-- Every query of the owner is scoped to the owner of the session.

-- name: CreateList :one
INSERT INTO lists (id, owner_id, title, occasion, event_date, greeting, created_at, updated_at)
VALUES (@id, @owner_id, @title, @occasion, @event_date, @greeting, @now, @now)
RETURNING id, title, occasion, event_date, greeting, share_token, reserve_open, archived, created_at, updated_at;

-- name: ListLists :many
SELECT l.id, l.title, l.occasion, l.event_date, l.greeting, l.share_token, l.reserve_open, l.archived,
       l.created_at, l.updated_at,
       (SELECT count(*) FROM wishes w WHERE w.list_id = l.id AND NOT w.archived)::int AS wish_count
FROM lists l
WHERE l.owner_id = @owner_id
ORDER BY l.created_at DESC, l.id DESC
LIMIT @max_rows;

-- name: LockListsOfOwner :many
-- Locks the lists before the account is deleted, so no wish is added to one of them in between.
SELECT id FROM lists WHERE owner_id = @owner_id FOR UPDATE;

-- name: GetList :one
SELECT id, title, occasion, event_date, greeting, share_token, reserve_open, archived, created_at, updated_at
FROM lists
WHERE id = @id AND owner_id = @owner_id;

-- name: UpdateList :one
UPDATE lists
SET title = @title,
    occasion = @occasion,
    event_date = @event_date,
    greeting = @greeting,
    reserve_open = @reserve_open,
    archived = @archived,
    updated_at = @now
WHERE id = @id AND owner_id = @owner_id
RETURNING id, title, occasion, event_date, greeting, share_token, reserve_open, archived, created_at, updated_at;

-- name: DeleteList :execrows
DELETE FROM lists WHERE id = @id AND owner_id = @owner_id;

-- name: SetShareToken :one
UPDATE lists
SET share_token = sqlc.narg('share_token'), updated_at = @now
WHERE id = @id AND owner_id = @owner_id
RETURNING id, title, occasion, event_date, greeting, share_token, reserve_open, archived, created_at, updated_at;
