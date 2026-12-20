-- name: LeakyList :many
SELECT l.id, (SELECT count(*) FROM reservations r JOIN wishes w ON w.id = r.wish_id WHERE w.list_id = l.id) AS taken
FROM lists l;
