-- name: LeakyList :many
SELECT l.id, (SELECT count(*) FROM reservations r JOIN wishes w ON w.id = r.wish_id WHERE w.list_id = l.id) AS taken
FROM lists l;

-- name: LeakySum :many
SELECT l.id, (SELECT sum(p.amount_cents) FROM pledges p JOIN wishes w ON w.id = p.wish_id WHERE w.list_id = l.id) AS pledged
FROM lists l;
