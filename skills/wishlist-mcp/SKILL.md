---
name: wishlist-mcp
description: Reads and changes the owner's own wish lists through the wishlist MCP server, with five tools for listing lists and items and for adding, changing and removing an item. Use when a task is about the signed in owner's wish lists and the wishlist MCP tools are connected.
---

# Wishlist MCP

Work on the owner's own wish lists through the MCP endpoint of the wishlist service.

## When to use

- The task reads, adds, changes or removes an item on one of the owner's lists.
- The wishlist MCP tools are connected and the token covers the scope the task needs.

Do not use it for anything about guests. No tool shows a reservation, a pledge, a comment or the
name of a guest. Do not look for a way around that. It is the point of the service
(`docs/adr/0001-blind-reservations.md`).

## Tools

| Tool | Scope | Use it to |
| --- | --- | --- |
| `list_wishlists` | read | find a list id, with the number of items in each list |
| `list_items` | read | read the items of one list and their ids |
| `add_item` | write | add an item at the end of a list |
| `change_item` | write | change named fields of one item, other fields keep their value |
| `remove_item` | write | remove one item for good |

## Steps

1. Call `list_wishlists` first. Every other tool needs an id from a list call.
2. Call `list_items` before a change or a removal. Take the item id from that answer. Never
   guess an id.
3. Add with `add_item`. `list_id` and `title` are required. A price is `price_cents` in cents,
   and it needs a currency, which defaults to `EUR`.
4. Change with `change_item`. Name only the fields that change. Use `clear_price` to remove a
   price, never together with `price_cents`.
5. Remove with `remove_item` only when the owner asked for that item to go. It cannot be undone
   and it deletes the item's picture. If the owner may only want it gone from view, say so and
   ask first.
6. Read the answer. A field problem names the field and a code (`required`, `too_long`,
   `invalid`). Fix that field and call again once. Do not retry the same input.

## Refusals

- `invalid`: the arguments break a rule. The problems name the fields.
- `not_found`: the list or item does not exist or is not the owner's. It is one answer on
  purpose.
- `insufficient_scope`: the token is a read token. Ask the owner for a write token. Do not try
  another tool.
- `failed`: the server could not do it. Report it. Do not repeat the call in a loop.

## Limits

- 60 calls per minute per token. Read a list once and keep the answer.
- A token has a scope of `read` or `write` and an expiry. An owner holds up to 10 live tokens,
  one per client. The owner creates and revokes them through the owner API (`POST
  /api/v1/owner/mcp-tokens` and `DELETE /api/v1/owner/mcp-tokens/{id}`). An expired or revoked
  token answers 401.
- Every call is written to an audit record: tool, id and outcome, no content.
- One request carries one call. A JSON-RPC batch is refused with 400, so send the calls one by
  one. The server keeps no session and no stream.
- A request needs `Content-Type: application/json` and an `Accept` naming both
  `application/json` and `text/event-stream`. An MCP client sends both. A 415 or a 400 on the
  first request means a header is missing.

## Guardrails

- Never send an owner id. The token is the owner.
- Never put a secret or a token into an item field.
- A destructive call needs the owner's request for that item in the same conversation.
