-- name: Allowed :one
SELECT count(*) FROM comments WHERE guest_key_hash = $1;
