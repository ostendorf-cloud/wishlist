---
name: wishlist-mcp
description: "How an agent connects to the wishlist MCP endpoint with an API token, which tools it has and what it never sees. Use when reading or changing the lists and wishes of a wishlist owner."
license: Apache-2.0
---

# wishlist-mcp

## Connect

- The user creates a token in the app under "API tokens" and gives it to you. It is shown once.
- Endpoint: `https://<host>/api/mcp`, Streamable HTTP, POST only, JSON answers.
- Send `Authorization: Bearer <token>` on every request. Send no `Origin` header.
- Send `Content-Type: application/json` and `Accept: application/json, text/event-stream`.
- A 401 means the token is missing, wrong or revoked. Ask the user for a new one.
- A 429 means too many failed calls. Wait for `Retry-After`.

## Tools

- Read scope: `list_lists`, `get_list` (the list with its wishes).
- Write scope adds `create_list`, `update_list`, `create_wish`, `update_wish`, `delete_wish`.
- A token with the scope read sees only the read tools. A write tool called with it is refused and the owner sees the refusal.
- A date is `YYYY-MM-DD`. A price is in cents. A priority is 0, 1 or 2.
- `update_*` changes only the fields you send.

## Never

- Delete a list, share it or open a guest link: there is no tool for it.
- Look for what guests took or pledged. The endpoint never returns it, and a list shows no share link.
- Store or print the token. Keep it out of logs, files and commits.
- Retry a refused call with changed arguments to get past a refusal.

## Check

- `list_lists` answers with the lists of the user.
