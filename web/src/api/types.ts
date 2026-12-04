// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

/**
 * The owner API, as internal/webapp/owner/dto sends and receives it. This file
 * is the one place the wire shape is written down: the API module, the views
 * and the messages module all import from here. Nothing in it can carry what a
 * guest took, and no request names an owner: the server knows who is signed in.
 */

export interface List {
  id: number
  title: string
  occasion: string
  greeting: string
  /** YYYY-MM-DD, or null. */
  event_date: string | null
  /** The owner's switch: whether guests may still take wishes. */
  reserve_open: boolean
  archived: boolean
  /** Whether a guest link exists. */
  shared: boolean
  /** The secret of the guest link, or an empty string while the list is not shared. */
  share_token: string
  /** Live wishes; filled by the overview only. */
  wish_count: number
  created_at: string
  updated_at: string
}

export interface Wish {
  id: number
  list_id: number
  title: string
  description: string
  url: string
  shop: string
  price_cents: number | null
  currency: string
  /** The shop's picture address, or empty. Text of an untrusted page, never rendered as HTML. */
  image_url: string
  /** Whether an uploaded picture exists. It is read from /owner/wishes/{id}/picture. */
  has_picture: boolean
  /** 0 an idea, 1 normal, 2 the most wanted. */
  priority: number
  quantity: number
  position: number
  archived: boolean
  created_at: string
  updated_at: string
}

/**
 * A comment on a wish the owner may read, or the owner's own answer to one. It names no
 * guest and no reservation: the owner cannot tell who wrote it beyond the name the guest
 * chose, or which other guests saw it.
 */
export interface OwnerComment {
  id: number
  /** The name its writer chose, or empty. */
  author: string
  body: string
  /** Whether the owner wrote it, as an answer. */
  from_owner: boolean
  /** The id of the comment an answer replies to, 0 for a guest's comment. */
  reply_to: number
  /** RFC 3339. */
  created_at: string
}

export interface CommentList {
  comments: OwnerComment[]
}

export interface ListOverview {
  lists: List[]
}

export interface ListDetail {
  list: List
  wishes: Wish[]
}

export interface ListRequest {
  title: string
  occasion: string
  greeting: string
  event_date: string
  reserve_open?: boolean
}

export interface WishRequest {
  title: string
  description: string
  url: string
  shop: string
  price_cents: number | null
  currency: string
  /** An http or https address, or empty. An edit replaces it, so send the one loaded. */
  image_url: string
  priority: number
  quantity: number
}

/**
 * Why an import found nothing, as the server's closed set of keys (the
 * preview.Reason constants). A blocked address and a refused connection are
 * both unreachable: the server does not tell an internal host from a closed
 * port.
 */
export type PreviewReason =
  'unreachable' | 'timeout' | 'status' | 'not_a_page' | 'nothing_found' | 'failed'

/**
 * What a product page said about itself. The texts are those of an untrusted
 * page: they go into form fields as plain text and nowhere else. image_url is
 * an address the server does not fetch. The form sends it on with the wish. No
 * view shows it: the page policy allows no remote image, so a picture is one
 * the owner uploads.
 */
export interface LinkPreview {
  fetched: boolean
  /** Why nothing was found. Empty when fetched is true. */
  reason: PreviewReason | ''
  title: string
  description: string
  image_url: string
  shop: string
  price_cents: number | null
  currency: string
}

/** The two scopes of an MCP token. `write` includes `read`. */
export type McpScopeName = 'read' | 'write'

/**
 * A token of the MCP endpoint that is not revoked. It never holds the secret:
 * that is shown once, in the answer of the mint.
 */
export interface McpTokenInfo {
  id: number
  name: string
  scope: McpScopeName
  /** RFC 3339. */
  expires_at: string
  /** RFC 3339. */
  created_at: string
  /** True when the token is past its end. It still holds one of the slots until it is revoked. */
  expired: boolean
}

export interface McpTokenList {
  tokens: McpTokenInfo[]
}

export interface McpTokenRequest {
  name: string
  scope: McpScopeName
  /** 1 to 365. The server answers 90 for an absent value. */
  expires_in_days: number
}

/** The answer of a mint. The secret is shown once and is never stored or read back. */
export interface McpTokenCreated {
  secret: string
  token: McpTokenInfo
}

/** A shared list as internal/guest sends it. No owner id, no token, no other guest. */
export interface GuestList {
  title: string
  occasion: string
  greeting: string
  /** YYYY-MM-DD, or null. */
  event_date: string | null
  reserve_open: boolean
  owner_name: string
  /** Whether this browser has visited a share link before. */
  returning: boolean
  wishes: GuestWish[]
}

export interface GuestWish {
  id: number
  title: string
  description: string
  url: string
  shop: string
  price_cents: number | null
  currency: string
  priority: number
  quantity: number
  /** Whether a picture exists. It is read from the guest picture route of the list. */
  has_picture: boolean
  /** How many of the wanted quantity nobody has taken yet. */
  open: number
  /** Whether this guest holds a part of the wish. */
  mine: boolean
  /** The messages of the guests on this wish, oldest first. */
  comments: GuestComment[]
  /** The sum of the pledges on the wish in cents, 0 when nobody pledged. */
  pledged_cents: number
  /** What the guests pledged, oldest first. Empty when nobody did. */
  pledges: GuestPledge[]
}

/** One guest's share of a wish. It carries no key and no id. */
export interface GuestPledge {
  /** The name its guest chose, or empty. */
  name: string
  amount_cents: number
  /** Whether this guest made it, the only one they may change or withdraw. */
  mine: boolean
}

/** What a guest sends to pledge to a wish. The amount is whole cents, at least 1. */
export interface GuestPledgeRequest {
  amount_cents: number
  name: string
}

/** A message on a wish: a guest's comment, or the owner's answer to one of this guest. */
export interface GuestComment {
  id: number
  /** The name its writer chose, or empty. */
  author: string
  body: string
  /** Whether this guest wrote it, the only ones they may delete. */
  mine: boolean
  /** Whether it is the owner's answer to a comment of this guest. */
  from_owner: boolean
  /** RFC 3339. */
  created_at: string
}

/** What a guest sends to comment on a wish. */
export interface GuestCommentRequest {
  body: string
  author: string
}

/** The fields of a guest write a server error can name. */
export type GuestField = 'quantity' | 'body' | 'author' | 'amount_cents' | 'name'

export type Direction = 'up' | 'down'

/** The fields a form can show an error under. */
export type ListField = 'title' | 'occasion' | 'greeting' | 'event_date'
export type WishField =
  'title' | 'description' | 'url' | 'shop' | 'price' | 'currency' | 'priority' | 'quantity'

/** The stable keys the server puts in an error's details. */
export type FieldErrorCode = 'required' | 'too_long' | 'invalid'
