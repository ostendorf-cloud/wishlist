# internal/mcp

The MCP endpoint of the owner's own wish lists, behind an API token. The decision and the
alternatives are in `docs/adr/0002-mcp-server.md`. When to use which tool is in
`skills/wishlist-mcp/SKILL.md`. Read both before a change here.

## Shape

- `POST /mcp` (`Pattern`), one JSON-RPC request per POST, no batch, no stream (`GET` answers 405).
  The client sends `Content-Type: application/json` and an `Accept` that names both
  `application/json` and `text/event-stream`, because the SDK's transport requires it.
  Mounted by `internal/webapp` outside the session and the CSRF check. The route rate limit and
  the access log still apply. The token check is govue's `mcpauth` guard, `Server.Register`.
- Tools (`toolset.go`): `list_wishlists`, `list_items`, `add_item`, `change_item` (scope
  `write`), `remove_item` (scope `write`, destructive). The first two need `read`.
- `Server.Tokens()` is the `owner.Tokens` the three owner API routes mint, list and revoke
  with (`POST` and `GET /mcp-tokens`, `DELETE /mcp-tokens/{id}`). The secret is shown once, at
  the mint. The store keeps its SHA-256 only.
- An owner holds up to `MaxLiveTokens` (10) tokens that are not revoked, one per client. A mint
  revokes none. The mint counts them under the lock of the owner row, so two mints cannot pass
  the limit together. The 11th is `owner.ErrTokenLimit`, a 409 with the reason `token_limit`.
  An expired token that is not revoked holds its slot until the owner revokes it. Revoking a
  token of another owner, a revoked one and a missing one are one `owner.ErrNoToken`.

## The seam

- `sdk.go` is the only file that imports the official `github.com/modelcontextprotocol/go-sdk`
  (`TestOnlySDKGoNamesTheSDK`). It runs the SDK's streamable handler stateless with JSON
  responses and builds one SDK server per request, from the token of that request.
- Everything else calls `Server.describe(ctx)` (the tools of the token's scope) and
  `Server.invoke(ctx, name, args)` (one call, one `toolResult`). The adapter calls those two
  and nothing else. It passes the context of the HTTP request to them, never the context the
  SDK hands a tool, so the owner comes from the token only.
- The adapter refuses what the SDK would take but this server must not: a batch and
  `subscriptions/listen`. It also caps the body at 64 KiB. A new protocol method that opens a
  stream or fans one request out into many needs a refusal there. The adapter reads the method
  with the SDK's own decoder (`jsonrpc.DecodeMessage`), never with `encoding/json`, so both read
  the same method from one body. `TestTheAdapterAndTheSDKReadTheMethodTheSameWay` holds that.
- Never add protocol details to another file.

## Rules that keep the owner blind (ADR 0001)

- The owner id comes from the token in `invoke` and from nowhere else. No argument type has an
  owner id field. `TestNoToolTakesAnOwnerId` and `TestTheOwnerIsTheOwnerOfTheToken` hold that.
- Tools use `store.OwnerStore` and `store.MCPTokenStore` through the `Owner` and `Tokens`
  interfaces. `boundary_test.go` here limits the module imports to `internal/store`,
  `internal/webapp/owner` and `owner/dto`. `internal/webapp/owner/boundary_test.go` limits the
  store names this package may use.
- Every result type is a view in `views.go`, copied field by field. `views_test.go` walks each
  one with `internal/blindness` and scans the JSON text for guest vocabulary. A new tool adds
  its result type to the tool table, and the walk then covers it.
- A wish is checked by `owner.CheckWish`, the rule body of the owner API. Never copy a rule.
- A refusal has a stable key and no text: `invalid`, `not_found`, `insufficient_scope`,
  `failed`. A field problem uses the codes of the owner API.

## Audit and limits

- Every tool call of a valid token writes one `mcp_audit` row: token id, tool, subject id,
  outcome. A change writes it in the transaction of the change (`CreateWishAudited` and its
  siblings), so a change that cannot be recorded does not happen. No client address, no wish
  content.
- A revoked or expired token is refused by govue's `mcpauth` guard before `invoke`. The guard's
  `OnRefusal` hook (`refusals.go`) hands every refusal to one bounded queue, whatever its
  reason, and `Server.Run` (started by `cmd/wishlist`, ended before the database closes) writes
  one `mcp_audit` row: tool `authenticate`, subject the reason, outcome `refused`. The hook never
  holds a secret or a hash, never blocks and never filters. A full queue drops the refusal and
  counts it (`mcp_refusal_audits_dropped_total`).
- Refusal rows have the bound of the tool call rows: 60 a minute per token. The hook takes from
  the same limiter as the calls (`Config.Calls` of the guard, keyed by token id) before it
  queues. A refusal over the bound is counted (`mcp_refusal_audits_limited_total`) and never
  queued. Never build a second limiter for it. An expired token that is never revoked keeps its
  rows, because only a revoked token is pruned.
- The drain skips every refusal with an empty `TokenID`: an unknown secret and a blocked client
  (`ReasonBlocked`, which govue sends since v0.15.0). No token to name, no row, and no way to
  fill the table by guessing.
- Limits are constants in `mcp.go`: 60 calls per minute per token, 10 failed attempts per 15
  minutes per client address, 10 live tokens per owner (`MaxLiveTokens`). A body over 64 KiB is
  refused with 413.
- Moving a limit or adding a stored field changes the privacy text in the same commit:
  `web/src/legal/PrivacyText*.vue` and `legalTexts.test.ts`.
