# internal/mcp

The MCP endpoint of the owner's own wish lists, behind an API token. The decision and the
alternatives are in `docs/adr/0002-mcp-server.md`. When to use which tool is in
`skills/wishlist-mcp/SKILL.md`. Read both before a change here.

## Shape

- `POST /mcp` (`Pattern`), one JSON-RPC request per POST, no batch, no stream (`GET` answers 405).
  Mounted by `internal/webapp` outside the session and the CSRF check. The route rate limit and
  the access log still apply. The token check is govue's `mcpauth` guard, `Server.Register`.
- Tools (`toolset.go`): `list_wishlists`, `list_items`, `add_item`, `change_item` (scope
  `write`), `remove_item` (scope `write`, destructive). The first two need `read`.
- `Server.Tokens()` is the `owner.Tokens` the three owner API routes mint, read and revoke
  with. The secret is shown once, at the mint. The store keeps its SHA-256 only.

## The seam

- `rpc.go` is the only file that speaks JSON-RPC. It stands in for the official
  `github.com/modelcontextprotocol/go-sdk` until the module is in `go.mod`.
- Everything else calls `Server.describe(ctx)` (the tools of the token's scope) and
  `Server.invoke(ctx, name, args)` (one call, one `toolResult`). The SDK adapter replaces
  `rpc.go` and calls those two and nothing else.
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

- Every call that names a tool writes one `mcp_audit` row: token id, tool, subject id, outcome.
  A change writes it in the transaction of the change (`CreateWishAudited` and its siblings), so
  a change that cannot be recorded does not happen. No client address, no wish content.
- Limits are constants in `mcp.go`: 60 calls per minute per token, 10 failed attempts per 15
  minutes per client address. A body over 64 KiB is refused with 413.
- Moving a limit or adding a stored field changes the privacy text in the same commit:
  `web/src/legal/PrivacyText*.vue` and `legalTexts.test.ts`.
