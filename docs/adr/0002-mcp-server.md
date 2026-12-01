# MCP server for the owner's own wish lists

## Status

Accepted by the owner on 2026-12-01, with two decisions of that day: an owner holds several live
tokens up to a limit of 10, and a refused token is audited through govue's `OnRefusal` hook.

## Context

- Issue 103 asks for an MCP endpoint so an assistant can read the owner's lists and add, change
  and remove items on them, behind an API token with the scopes `read` and `write`.
- [ADR 0001](0001-blind-reservations.md) holds: nothing the owner side reaches may show a
  reservation or the name of a guest, so no tool result can carry one.
- The owner API already holds the rules for a wish (required, length, price). A second copy in
  the tool layer would drift.
- The session is the only way into the owner API. A token must not widen that: it must not mint
  another token and must not reach an account route.
- A token is a long lived secret held by a client outside the browser. A database read must not
  give a working token, and every call needs a trace and a limit.
- The official `github.com/modelcontextprotocol/go-sdk` is the protocol layer (owner decision,
  2026-11-30). govue carries no MCP protocol.

## Decision

The service mounts one MCP endpoint, `POST /mcp`, behind a bearer token of one owner, and its
five tools run through the owner side of the store only.

- The token is a random 256 bit secret with the prefix `wlt_`. Only its SHA-256 hash is stored,
  in `mcp_tokens`. The secret is shown once, in the answer of the mint route.
- An owner holds up to 10 live tokens, one per client. A live token is one that is not revoked.
  A mint revokes none, and the 11th is refused: the owner API answers 409 with the reason
  `token_limit`. The mint counts under the lock of the owner row, so two mints cannot pass the
  limit together. An expired token that is not revoked still holds its slot until the owner
  revokes it. A revoked token frees its slot at once. A token carries one scope and an expiry,
  90 days by default. List, mint and revoke are owner API routes under the session
  (`/mcp-tokens`, `/mcp-tokens/{id}`).
- The guard is govue's `mcpauth` (v0.14.0). The endpoint reaches the store through `OwnerStore`
  and `MCPTokenStore` only. The owner id of a call is the owner id of the token. No tool takes one.
- Every tool call of a valid token writes one `mcp_audit` row: token id, tool, id of the list or
  wish, outcome. A change writes its row in the transaction of the change. The row holds no
  client address.
- A request with a revoked or expired token never reaches a tool, but it writes one row: tool
  `authenticate`, the reason as subject, outcome `refused`. It comes from the guard's
  `OnRefusal` hook, which only puts the refusal into a bounded queue (256 entries) and never
  blocks, so the client's answer and its timing do not depend on the database. A worker writes
  the rows. A full queue drops the refusal and counts it
  (`mcp_refusal_audits_dropped_total`). The row holds no secret and no hash.
- The refusal rows of a token have the bound of its tool call rows: 60 a minute. The hook takes
  from the same govue limiter that bounds the calls of the token, keyed by token id, before it
  queues. A refusal over the bound is counted (`mcp_refusal_audits_limited_total`) and never
  queued. A refused token makes no call, so the two kinds of row share one budget. Refusals of
  unknown secrets share the empty key, so the counter also counts those over 60 a minute.
- The worker skips every refusal with an empty token id. An unknown secret names no token, so no
  row can name one, and nobody can fill the table by guessing secrets. The filter sits at the
  drain of the queue and not in the hook, because the hook takes the same step for every reason.
  govue v0.14.0 has no reason for a blocked client and no way to skip the lookup, and a refusal
  of that kind would carry no token id either.
- Limits are constants: 60 calls per minute per token, 10 failed attempts per 15 minutes per
  client address, and 10 live tokens per owner. A request body is capped at 64 KiB.
- The protocol handler sits behind one seam: `Server.describe` and `Server.invoke`. One file,
  `internal/mcp/sdk.go`, imports the SDK and calls those two and nothing else. A test keeps every
  other file off the SDK.
- The SDK runs stateless with JSON responses (SDK v1.7.0, read in its source). Each POST gets
  a temporary server built from the token of that request, so the owner id reaches a tool from
  the token alone, never from the SDK's context. No `Mcp-Session-Id`, no stream, and `GET`
  answers 405.
- What the adapter keeps for itself, because the SDK does not do it the way this server needs:
  - A JSON-RPC batch is refused with 400. The SDK takes a batch when the request names no
    protocol version or one before 2025-06-18, and a batch would turn one counted request into
    many calls.
  - A `subscriptions/listen` request is refused with 400. Protocol 2026-07-28 answers it with a
    stream that stays open. The adapter reads the method with the SDK's own decoder, so both
    read the same method from one body.
  - The body is read once up to 64 KiB and answered with 413 above that. The SDK has the same
    cap as an option and is given it too.
  - A call to a name that is not a tool of the token's scope goes through `invoke`, so it gets
    an audit row (`insufficient_scope` for a write tool on a read token, `unknown` otherwise).
- What the SDK now does and the adapter no longer does: the protocol version header check (the
  SDK accepts 2024-11-05 up to 2026-07-28 and answers 400 for another), the JSON-RPC envelope
  checks, the `initialize` answer with the instructions, and the 405, 415 and 400 answers for a
  wrong method, content type or `Accept`. A client must send `Content-Type: application/json`
  and an `Accept` that names both `application/json` and `text/event-stream`.

## Consequences

- Positive: the tools cannot name a reservation. `internal/mcp` may import the owner side, the
  owner DTOs and the store only, and a blindness walk covers every tool result type.
- Positive: a stolen database dump gives no token, and an expired or revoked token stops at once.
- Positive: the rule bodies of the owner API run for every tool call, so both doors refuse the
  same input with the same codes.
- Negative: no screen lists the tokens yet, so an owner manages them through the API only. A
  follow-up issue adds the screen.
- Negative: a token that expires without a revoke keeps its slot, so a forgotten client can fill
  the 10 slots until the owner revokes them. Counting only unexpired tokens would change when a
  row is pruned, and the owner did not ask for that.
- Negative: no client address in the audit. An abusive address cannot be named from the table.
  The address stays in the access log and in the failed attempt budget, which keeps it in
  memory only. The privacy text does not change for this.
- Negative: the audit of a refused token is best effort. A full queue or a failed write loses the
  row, which is logged and counted, and the client's answer stays the same. So does a refusal
  over the 60 a minute of its token. A refusal of an unknown secret leaves no row by design. The
  access log and the failed attempt budget still see it. The privacy text names the row, the
  limit of 10 and the bound of 60.
- Negative: the bound limits the rate of the rows, not their number. A client that keeps using a
  token that expired and was never revoked adds up to 60 rows a minute for as long as it does,
  and those rows are not pruned, because a token is pruned only after a revoke. Revoking the
  token ends the growth and starts the 90 days.
- Negative: the limits are constants, and without trusted proxies all clients share one budget.
- Negative: a new module, the SDK, and its dependencies. The audit table grows with every call
  and is pruned only with its token. Pruning runs at the owner's next mint and removes the
  tokens of that owner revoked more than 90 days ago, so an owner who never mints again keeps
  the rows until the account is deleted.
- Negative: the adapter relies on SDK behaviour read in v1.7.0: stateless mode, the per request
  server and the method names of its middleware. An SDK update needs the adapter tests run, and
  a new protocol version may add a method that needs a refusal like `subscriptions/listen`.
- Negative: the SDK answers `resources/list` and `prompts/list` with an empty list and
  `logging/setLevel` with an empty result, although the server has none of these (run against
  v1.7.0). No data is behind them. An unknown method is a plain 400.
- Negative: the SDK has not been run against a real client yet. The tests drive its HTTP
  handler with plain JSON-RPC bodies, not a conformance suite.

## Alternatives

- A static token from the environment: rejected, it has no expiry, no revoke without a restart,
  no audit identity per owner and cannot be minted by the owner.
- A token bound to the browser session: rejected, an assistant outside the browser has no cookie
  and the session would then reach every owner route.
- A hand written protocol layer: rejected, the owner chose the official SDK, so spec changes
  arrive with a dependency update.
- One live token per owner, a new mint revoking the old one: rejected by the owner on
  2026-12-01. Two clients would share one secret, and revoking one would cut both.
- Unlimited tokens per owner: rejected, the table and the list would have no bound. The limit is
  10.
- A client address in the audit row: rejected, it is personal data the audit does not need and
  it would enter the privacy text.

## Related

- [ADR 0001: Blind reservations by construction](0001-blind-reservations.md)
- [Concept: wishlist](../concepts/wishlist.md)
