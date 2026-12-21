-- SPDX-License-Identifier: Apache-2.0

-- +goose Up
-- API tokens of an owner. A token opens the MCP endpoint and nothing else. It is random and is only
-- ever stored as its SHA-256 hash, like a session token. The scope is what the token may do:
-- read only or read and write. A revoked token stays as a row, so the audit can still name it.
CREATE TABLE api_tokens (
    id uuid PRIMARY KEY,
    owner_id uuid NOT NULL REFERENCES owners (id) ON DELETE CASCADE,
    name text NOT NULL,
    token_hash bytea NOT NULL UNIQUE,
    scope text NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    last_used_at timestamptz,
    revoked_at timestamptz,
    CONSTRAINT api_tokens_name_length CHECK (char_length(name) BETWEEN 1 AND 60),
    CONSTRAINT api_tokens_hash_length CHECK (octet_length(token_hash) = 32),
    CONSTRAINT api_tokens_scope CHECK (scope IN ('read', 'write'))
);

CREATE INDEX api_tokens_owner_id_idx ON api_tokens (owner_id);

-- The calls the MCP endpoint refused for a valid token, so the owner can see them. A row holds the
-- time, the token, the tool and the reason, never the arguments or the content of a wish. The name of
-- the token is copied, so the row still reads right after the token is gone. A row is never changed,
-- so updated_at is the time it was written.
CREATE TABLE mcp_refusals (
    id uuid PRIMARY KEY,
    owner_id uuid NOT NULL REFERENCES owners (id) ON DELETE CASCADE,
    token_id uuid REFERENCES api_tokens (id) ON DELETE SET NULL,
    token_name text NOT NULL,
    tool text NOT NULL,
    reason text NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE INDEX mcp_refusals_owner_created_idx ON mcp_refusals (owner_id, created_at DESC);
CREATE INDEX mcp_refusals_token_id_idx ON mcp_refusals (token_id);
CREATE INDEX mcp_refusals_created_at_idx ON mcp_refusals (created_at);

-- +goose Down
DROP TABLE mcp_refusals;
DROP TABLE api_tokens;
