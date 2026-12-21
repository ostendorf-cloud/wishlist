-- SPDX-License-Identifier: Apache-2.0

-- The API tokens of an owner and the calls the MCP endpoint refused for them. The owner queries are
-- scoped to the owner of the session, GetActiveTokenByHash is the one lookup by the token itself.

-- name: CreateApiToken :one
INSERT INTO api_tokens (id, owner_id, name, token_hash, scope, created_at, updated_at)
VALUES (@id, @owner_id, @name, @token_hash, @scope, @now, @now)
RETURNING id, name, scope, created_at, last_used_at;

-- name: ListApiTokens :many
SELECT id, name, scope, created_at, last_used_at
FROM api_tokens
WHERE owner_id = @owner_id AND revoked_at IS NULL
ORDER BY created_at DESC, id DESC;

-- name: CountActiveApiTokens :one
SELECT count(*)::int
FROM api_tokens
WHERE owner_id = @owner_id AND revoked_at IS NULL;

-- name: GetActiveTokenByHash :one
SELECT t.id AS token_id, t.name, t.scope, t.last_used_at, o.id AS owner_id, o.email
FROM api_tokens t
JOIN owners o ON o.id = t.owner_id
WHERE t.token_hash = @token_hash
  AND t.revoked_at IS NULL;

-- name: TouchApiToken :exec
UPDATE api_tokens
SET last_used_at = @now, updated_at = @now
WHERE id = @id
  AND (last_used_at IS NULL OR last_used_at <= @older_than);

-- name: RevokeApiToken :execrows
UPDATE api_tokens
SET revoked_at = @now, updated_at = @now
WHERE id = @id AND owner_id = @owner_id AND revoked_at IS NULL;

-- name: CreateMcpRefusal :exec
INSERT INTO mcp_refusals (id, owner_id, token_id, token_name, tool, reason, created_at, updated_at)
VALUES (@id, @owner_id, @token_id, @token_name, @tool, @reason, @now, @now);

-- name: ListMcpRefusals :many
SELECT id, token_id, token_name, tool, reason, created_at
FROM mcp_refusals
WHERE owner_id = @owner_id
ORDER BY created_at DESC, id DESC
LIMIT @max_rows;

-- name: DeleteOldMcpRefusals :execrows
DELETE FROM mcp_refusals WHERE created_at < @before;

-- name: LockOwner :one
SELECT id FROM owners WHERE id = @id FOR UPDATE;

-- name: RevokeApiTokensOfOwner :exec
UPDATE api_tokens
SET revoked_at = @now, updated_at = @now
WHERE owner_id = @owner_id AND revoked_at IS NULL;
