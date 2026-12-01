-- An owner may hold several tokens that are not revoked, one per client.
--
-- 0006 allowed one. The limit per owner is now counted by the mint, in the
-- transaction that locks the owner row, so the unique index goes. A plain
-- partial index stays for the two reads that need an owner's live tokens: the
-- list and the count.

drop index mcp_tokens_live_idx;
create index mcp_tokens_live_idx on mcp_tokens (owner_id, id) where revoked_at is null;
