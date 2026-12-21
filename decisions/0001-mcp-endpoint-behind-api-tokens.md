---
status: accepted
date: 2026-12-21
---

# MCP endpoint behind API tokens

## Context

An owner wants an AI assistant to read and change their lists and wishes. The assistant is a program, not a browser: it has no cookie session and no CSRF token. The wishlist keeps one rule above all: the owner never sees what a guest took or pledged, so nothing that an owner side reads may reach it.

## Options

- **SDK or hand-written protocol.** The official Go SDK brings the protocol, the schemas of the tools and the validation of their inputs. A hand-written JSON-RPC handler has fewer dependencies and more code to keep right.
- **Scopes.** One scope for everything, or a scope per token. A token that leaks does as much damage as its scope allows.
- **Where a token works.** On the whole REST API, or on the MCP endpoint alone. The first needs a second way to authenticate every operation, and changes the CSRF rules of all of them.

## Decision

- The official Go SDK, `github.com/modelcontextprotocol/go-sdk`, in its stateless Streamable HTTP mode with JSON answers. Any replica serves any request, and no session lives in memory.
- A token has the scope `read` or `write`. A `read` token has the read tools only, and a write tool called with it is refused.
- A token works on `/api/mcp` only. The REST operations stay cookie only, and a token cannot create, list or revoke tokens.
- A token is `wl_` and 32 random bytes, shown once, stored as a SHA-256 hash, never expires and is revoked by hand. An owner has at most 20 that are not revoked.
- The tools call the owner service, so they return the owner shapes and no new query reads lists or wishes. They list and read lists and wishes, create and update lists, and create, update and delete wishes. None deletes a list or shares it, because those change what guests already hold.
- A call refused for a valid token is stored per owner with the time, the token, the tool and the reason, never the arguments. They are deleted after 90 days. A missing, unknown or revoked token has no owner: it goes to the log and a counter, limited per client.
- `internal/mcp` joins the blindness guards, and a fourth guard checks the schemas of the tools for the names of the guest side.
- A request to `/api/mcp` without an `Origin` header passes, because MCP clients are not browsers. One with an `Origin` header must name an allowed origin, which keeps a page out that a DNS rebinding attack points at the server.

## Consequences

- An assistant can work on lists without a browser session, and the owner sees every refused call in the app.
- A leaked `write` token can change and delete wishes, but cannot delete a list, share it or read what guests took. The owner revokes it in the app.
- The SDK is a dependency to keep current. Its input validation answers before a tool runs, so such a call is not in the audit.
- OAuth for MCP, token expiry and tokens on the REST API are not part of this. A later record can supersede this one.
