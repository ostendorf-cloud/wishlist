-- API tokens for the MCP endpoint, and the audit trail of what they did.
--
-- A token lets a client act as one owner on that owner's own lists and wishes.
-- It is never a login: the session stays the only way into the owner API, so a
-- token cannot mint another token.
--
-- Only the SHA-256 hash of the secret is stored. The secret is random and 256
-- bits long, shown once at the mint and never read again, so a database read
-- gives no working token. A revoked token stays as a row, so the audit rows
-- have something to point at. An owner has at most one token that is not
-- revoked: a new mint revokes the old one first.
--
-- Nothing here touches the guest side. The audit rows hold the tool, the id of
-- what it changed and the outcome. They hold no client address and no content
-- of a wish.

create table mcp_tokens (
    id       bigint generated always as identity primary key,
    owner_id bigint not null references owners (id) on delete cascade,

    -- The label the owner gave it, shown back in the settings.
    name text not null,
    -- What the token may do. 'write' includes 'read'.
    scope text not null,
    -- SHA-256 of the secret. Never the secret.
    token_hash bytea not null,

    -- Required: a token that never expires is one nobody remembers to revoke.
    expires_at timestamptz not null,
    revoked_at timestamptz,
    created_at timestamptz not null default now(),

    constraint mcp_tokens_scope check (scope in ('read', 'write')),
    constraint mcp_tokens_name_length check (length(name) <= 100),
    constraint mcp_tokens_hash_length check (length(token_hash) = 32)
);

create unique index mcp_tokens_hash_idx on mcp_tokens (token_hash);
create unique index mcp_tokens_live_idx on mcp_tokens (owner_id) where revoked_at is null;

create table mcp_audit (
    id       bigint generated always as identity primary key,
    token_id bigint not null references mcp_tokens (id) on delete cascade,

    -- The tool that was called, such as add_item.
    tool text not null,
    -- The id of the list or wish the call named, or empty.
    subject text not null default '',
    -- ok: the call did what it was asked. refused: it was not allowed or not
    -- valid. failed: the service could not do it.
    outcome text not null,

    created_at timestamptz not null default now(),

    constraint mcp_audit_tool_not_empty check (length(tool) > 0 and length(tool) <= 64),
    constraint mcp_audit_outcome check (outcome in ('ok', 'refused', 'failed'))
);

create index mcp_audit_token_idx on mcp_audit (token_id, id);
