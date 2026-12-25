-- SPDX-License-Identifier: Apache-2.0

-- name: CreateOwner :one
INSERT INTO owners (id, email, email_key, password_hash, created_at, updated_at)
VALUES (@id, @email, @email_key, sqlc.narg('password_hash'), @now, @now)
RETURNING id, email, created_at;

-- name: GetOwnerByEmailKey :one
SELECT o.id, o.email, o.email_key, o.password_hash, o.created_at,
       (t.confirmed_at IS NOT NULL)::boolean AS totp_enabled
FROM owners o
LEFT JOIN owner_totp t ON t.owner_id = o.id
WHERE o.email_key = @email_key;

-- name: GetOwnerByIdentity :one
SELECT i.owner_id, (t.confirmed_at IS NOT NULL)::boolean AS totp_enabled
FROM owner_identities i
LEFT JOIN owner_totp t ON t.owner_id = i.owner_id
WHERE i.issuer = @issuer AND i.subject = @subject;

-- name: CreateOwnerIdentity :exec
INSERT INTO owner_identities (id, issuer, subject, owner_id, created_at, updated_at)
VALUES (@id, @issuer, @subject, @owner_id, @now, @now);

-- name: CreateSession :exec
INSERT INTO sessions (id, token_hash, csrf_hash, owner_id, created_at, updated_at, expires_at)
VALUES (@id, @token_hash, @csrf_hash, @owner_id, @now, @now, @expires_at);

-- name: GetSessionByTokenHash :one
SELECT s.id AS session_id, s.csrf_hash, s.expires_at, o.id AS owner_id, o.email,
       (o.password_hash IS NOT NULL)::boolean AS has_password,
       (t.confirmed_at IS NOT NULL)::boolean AS totp_enabled
FROM sessions s
JOIN owners o ON o.id = s.owner_id
LEFT JOIN owner_totp t ON t.owner_id = o.id
WHERE s.token_hash = @token_hash
  AND s.expires_at > @now;

-- name: DeleteSessionByTokenHash :exec
DELETE FROM sessions WHERE token_hash = @token_hash;

-- name: DeleteOtherSessions :exec
DELETE FROM sessions WHERE owner_id = @owner_id AND token_hash <> @keep;

-- name: DeleteExpiredSessions :execrows
DELETE FROM sessions WHERE expires_at <= @now;

-- name: DeleteOwner :execrows
-- Everything that belongs to the owner goes with the row, by the cascades of the schema.
DELETE FROM owners WHERE id = @id;

-- name: ClearOwnerPassword :exec
UPDATE owners SET password_hash = NULL, updated_at = @now WHERE id = @id;

-- name: ChangeOwnerPassword :execrows
-- The condition on the old hash keeps a change that runs next to a takeover through the provider,
-- which clears the password, from setting one again.
UPDATE owners SET password_hash = @new_hash, updated_at = @now
WHERE id = @id AND password_hash = @old_hash;

-- name: DeleteSessionsOfOwner :exec
DELETE FROM sessions WHERE owner_id = @owner_id;

-- name: SetOwnerPassword :execrows
UPDATE owners SET password_hash = @password_hash, updated_at = @now WHERE id = @id;
