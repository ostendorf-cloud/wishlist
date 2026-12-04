// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import type { ApiClient } from '@ostendorf-cloud/govue'
import { inject, type InjectionKey } from 'vue'

import { sharedAuth, type Auth } from './auth'
import type {
  CommentList,
  Direction,
  OwnerComment,
  List,
  ListDetail,
  ListOverview,
  LinkPreview,
  ListRequest,
  McpTokenCreated,
  McpTokenList,
  McpTokenRequest,
  Wish,
  WishRequest,
} from './types'

/** The owner API. Every call is for whoever is signed in: no id of an owner. */
export interface OwnerApi {
  lists(options?: { archived?: boolean }): Promise<ListOverview>
  list(id: number, options?: { archived?: boolean }): Promise<ListDetail>
  createList(body: ListRequest): Promise<List>
  updateList(id: number, body: ListRequest): Promise<List>
  archiveList(id: number, archived: boolean): Promise<List>
  deleteList(id: number): Promise<void>
  /** Creates the guest link, or replaces it with a new one. */
  shareList(id: number): Promise<List>
  /** Revokes the guest link. */
  unshareList(id: number): Promise<void>
  wish(id: number): Promise<Wish>
  createWish(listId: number, body: WishRequest): Promise<Wish>
  updateWish(id: number, body: WishRequest): Promise<Wish>
  archiveWish(id: number, archived: boolean): Promise<Wish>
  deleteWish(id: number): Promise<void>
  moveWish(id: number, direction: Direction): Promise<void>
  relocateWish(id: number, listId: number): Promise<Wish>
  /** The comments the guests left on a wish and the owner's answers, oldest first. */
  comments(wishId: number): Promise<CommentList>
  /** Answers a guest's comment. Only that guest sees the answer. */
  reply(commentId: number, body: string): Promise<OwnerComment>
  /**
   * Reads a product page on the server. A page it cannot read is fetched: false with a coarse
   * reason, not an error.
   */
  previewLink(url: string): Promise<LinkPreview>
  /**
   * Stores a file as the wish's picture and answers the wish. The server finds
   * the type from the bytes, and it refuses a file that is not an image or is
   * over 5 MiB. A server without an object store answers 404.
   */
  uploadPicture(id: number, file: Blob): Promise<Wish>
  /** Removes the wish's picture. A wish without one answers the same. */
  deletePicture(id: number): Promise<void>
  /** The MCP tokens that are not revoked, oldest first. An expired one is in it until revoked. */
  mcpTokens(): Promise<McpTokenList>
  /**
   * Creates a token. The secret is in the answer and nowhere else: the server
   * keeps its hash only. At the limit of 10 the server answers 409 with the
   * reason `token_limit`.
   */
  mintMcpToken(body: McpTokenRequest): Promise<McpTokenCreated>
  /** Ends one token at once. A token that is gone or not the owner's answers 404. */
  revokeMcpToken(id: number): Promise<void>
}

export const ownerApiKey: InjectionKey<OwnerApi> = Symbol('owner-api')

const base = '/owner'

export function createOwnerApi(client: ApiClient, upload: Auth['upload']): OwnerApi {
  const query = (archived?: boolean) => (archived ? { archived: true } : undefined)
  return {
    lists: (options) => client.get(`${base}/lists`, { query: query(options?.archived) }),
    list: (id, options) => client.get(`${base}/lists/${id}`, { query: query(options?.archived) }),
    createList: (body) => client.post(`${base}/lists`, body),
    updateList: (id, body) => client.put(`${base}/lists/${id}`, body),
    archiveList: (id, archived) => client.put(`${base}/lists/${id}/archived`, { archived }),
    deleteList: (id) => client.del(`${base}/lists/${id}`),
    shareList: (id) => client.put(`${base}/lists/${id}/share`),
    unshareList: (id) => client.del(`${base}/lists/${id}/share`),
    wish: (id) => client.get(`${base}/wishes/${id}`),
    createWish: (listId, body) => client.post(`${base}/lists/${listId}/wishes`, body),
    updateWish: (id, body) => client.put(`${base}/wishes/${id}`, body),
    archiveWish: (id, archived) => client.put(`${base}/wishes/${id}/archived`, { archived }),
    deleteWish: (id) => client.del(`${base}/wishes/${id}`),
    moveWish: (id, direction) => client.post(`${base}/wishes/${id}/move`, { direction }),
    relocateWish: (id, listId) => client.put(`${base}/wishes/${id}/list`, { list_id: listId }),
    comments: (wishId) => client.get(`${base}/wishes/${wishId}/comments`),
    reply: (commentId, body) => client.post(`${base}/comments/${commentId}/reply`, { body }),
    previewLink: (url) => client.post(`${base}/link-preview`, { url }),
    uploadPicture: (id, file) => upload(`${base}/wishes/${id}/picture`, file),
    deletePicture: (id) => client.del(`${base}/wishes/${id}/picture`),
    mcpTokens: () => client.get(`${base}/mcp-tokens`),
    mintMcpToken: (body) => client.post(`${base}/mcp-tokens`, body),
    revokeMcpToken: (id) => client.del(`${base}/mcp-tokens/${id}`),
  }
}

/** The client of the running app: same origin, the session cookie, the session's token. */
export function createDefaultOwnerApi(): OwnerApi {
  const auth = sharedAuth()
  return createOwnerApi(auth.client, auth.upload)
}

let shared: OwnerApi | undefined

/** The API a view uses: the one a parent provided, a fake in a test, else the real one. */
export function useOwnerApi(): OwnerApi {
  return inject(ownerApiKey, () => (shared ??= createDefaultOwnerApi()), true)
}
