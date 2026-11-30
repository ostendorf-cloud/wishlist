# MCP server for the owner's own wish lists

## Status

proposed. Needs the owner's review before it is accepted. Two choices are assumptions, marked
under Consequences.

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
- An owner has one live token. A new mint revokes the old one. A token carries one scope and an
  expiry, 90 days by default. Mint and revoke are owner API routes under the session.
- The guard is govue's `mcpauth` (v0.13.0). The endpoint reaches the store through `OwnerStore`
  and `MCPTokenStore` only. The owner id of a call is the owner id of the token. No tool takes one.
- Every tool call of a valid token writes one `mcp_audit` row: token id, tool, id of the list or
  wish, outcome. A change writes its row in the transaction of the change. The row holds no
  client address. A request with an unknown, revoked or expired token never reaches a tool and
  writes no row.
- Limits are constants: 60 calls per minute per token, and 10 failed attempts per 15 minutes
  per client address. A request body is capped at 64 KiB.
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
- Negative: one live token per owner. Two clients share one secret, and revoking one cuts both.
  This is an assumption for the owner to confirm.
- Negative: no client address in the audit. An abusive address cannot be named from the table.
  This is an assumption for the owner to confirm. The address stays in the access log and in the
  failed attempt budget, which keeps it in memory only. The privacy text does not change.
- Negative: an attempt with a revoked or expired token leaves no audit row. govue's `mcpauth`
  (v0.13.0) refuses it in the guard before `invoke` runs, and the guard has no audit hook. Only
  the access log and the failed attempt budget, which lives in memory, see it. A hook for
  authentication failures in govue would close the gap.
- Negative: the limits are constants, and without trusted proxies all clients share one budget.
- Negative: a new module, the SDK, and its dependencies. The audit table grows with every call
  and is pruned only with its token, 90 days after revocation.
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
- One token per client: rejected for now, it needs a list screen and a limit per owner, and the
  issue asks for one token.
- A client address in the audit row: rejected, it is personal data the audit does not need and
  it would enter the privacy text.

## Related

- [ADR 0001: Blind reservations by construction](0001-blind-reservations.md)
- [Concept: wishlist](../concepts/wishlist.md)
