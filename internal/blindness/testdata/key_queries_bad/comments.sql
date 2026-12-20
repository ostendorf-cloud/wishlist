-- name: LeakyComments :many
SELECT c.id, c.body, c.guest_key_hash FROM comments c;
