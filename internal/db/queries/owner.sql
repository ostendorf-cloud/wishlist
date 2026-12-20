-- SPDX-License-Identifier: Apache-2.0

-- name: CreateOwner :one
INSERT INTO owners (id, email, email_key, password_hash, created_at, updated_at)
VALUES (@id, @email, @email_key, @password_hash, @now, @now)
RETURNING id, email, created_at;

-- name: GetOwnerByEmailKey :one
SELECT id, email, email_key, password_hash, created_at
FROM owners
WHERE email_key = @email_key;

-- name: CreateSession :exec
INSERT INTO sessions (id, token_hash, csrf_hash, owner_id, created_at, updated_at, expires_at)
VALUES (@id, @token_hash, @csrf_hash, @owner_id, @now, @now, @expires_at);

-- name: GetSessionByTokenHash :one
SELECT s.id AS session_id, s.csrf_hash, s.expires_at, o.id AS owner_id, o.email
FROM sessions s
JOIN owners o ON o.id = s.owner_id
WHERE s.token_hash = @token_hash
  AND s.expires_at > @now;

-- name: DeleteSessionByTokenHash :exec
DELETE FROM sessions WHERE token_hash = @token_hash;

-- name: DeleteExpiredSessions :execrows
DELETE FROM sessions WHERE expires_at <= @now;
