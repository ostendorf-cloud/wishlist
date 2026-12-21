-- SPDX-License-Identifier: Apache-2.0

-- The comments of guests and the answers of the owner, as the owner reads them. Every query is
-- scoped to the owner of the session, through the list of the wish. None of them reads who wrote a
-- comment beyond the name typed for it, and none joins what guests took.

-- name: ListListComments :many
SELECT c.id, c.wish_id, c.name, c.body, c.created_at
FROM comments c
JOIN wishes w ON w.id = c.wish_id
JOIN lists l ON l.id = w.list_id
WHERE w.list_id = @list_id AND l.owner_id = @owner_id
ORDER BY c.created_at, c.id
LIMIT @max_rows;

-- name: ListListAnswers :many
SELECT a.id, a.comment_id, a.body, a.created_at
FROM comment_answers a
JOIN comments c ON c.id = a.comment_id
JOIN wishes w ON w.id = c.wish_id
JOIN lists l ON l.id = w.list_id
WHERE w.list_id = @list_id AND l.owner_id = @owner_id
ORDER BY a.created_at, a.id
LIMIT @max_rows;

-- name: CountAnswers :one
-- How many answers a comment of the owner has. A comment of another owner counts as none.
SELECT count(*)::int
FROM comment_answers a
JOIN comments c ON c.id = a.comment_id
JOIN wishes w ON w.id = c.wish_id
JOIN lists l ON l.id = w.list_id
WHERE a.comment_id = @comment_id AND l.owner_id = @owner_id;

-- name: CreateAnswer :one
-- Adds an answer to a comment on a list of the owner. It returns no row for any other comment.
INSERT INTO comment_answers (id, comment_id, body, created_at, updated_at)
SELECT @id, c.id, @body, @now, @now
FROM comments c
JOIN wishes w ON w.id = c.wish_id
JOIN lists l ON l.id = w.list_id
WHERE c.id = @comment_id AND l.owner_id = @owner_id
RETURNING id, body, created_at;

-- name: DeleteComment :execrows
-- Deletes a comment on a list of the owner, with its answers.
DELETE FROM comments c
USING wishes w, lists l
WHERE c.id = @id AND w.id = c.wish_id AND l.id = w.list_id AND l.owner_id = @owner_id;
