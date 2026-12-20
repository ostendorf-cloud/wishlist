// SPDX-License-Identifier: Apache-2.0

// A small stand-in for the wishlist API, in memory, for the browser tests. It keeps the rules the app
// depends on: a session cookie for the owner, the CSRF header on every change, a guest cookie, and an
// owner view that holds nothing a guest did. POST /__mock/reset starts again from empty data.
import { createServer, type IncomingMessage, type ServerResponse } from 'node:http'
import { randomUUID } from 'node:crypto'

const port = Number(process.env.E2E_API_PORT ?? 8787)
const appOrigin = process.env.E2E_APP_ORIGIN ?? 'http://127.0.0.1:4173'

interface Owner {
  id: string
  email: string
  password: string
}
interface List {
  id: string
  ownerId: string
  title: string
  occasion: string
  event_date: string | null
  greeting: string
  share_token: string | null
  reserve_open: boolean
  archived: boolean
  created_at: string
}
interface Wish {
  id: string
  listId: string
  title: string
  description: string
  url: string
  shop: string
  price_cents: number | null
  currency: string
  priority: number
  quantity: number
  position: number
  archived: boolean
  picture: { type: string; bytes: Buffer } | null
}
interface Reservation {
  wishId: string
  guest: string
  quantity: number
  name: string
}
interface Pledge {
  wishId: string
  guest: string
  name: string
  amount_cents: number
}

let owners: Owner[] = []
let sessions = new Map<string, string>()
let lists: List[] = []
let wishes: Wish[] = []
let reservations: Reservation[] = []
let pledges: Pledge[] = []

function reset() {
  owners = []
  sessions = new Map()
  lists = []
  wishes = []
  reservations = []
  pledges = []
}

const now = () => new Date().toISOString()
const problem = (status: number, code: string, errors?: { field: string; code: string }[]) => ({
  status,
  body: { type: 'about:blank', title: code, status, code, ...(errors ? { errors } : {}) },
})

type Answer = {
  status: number
  body?: unknown
  cookies?: string[]
  /** The bytes of a picture, sent as they are. */
  raw?: Buffer
  headers?: Record<string, string>
}

function cookiesOf(request: IncomingMessage): Record<string, string> {
  const jar: Record<string, string> = {}
  for (const part of (request.headers.cookie ?? '').split(';')) {
    const [name, ...value] = part.trim().split('=')
    if (name) jar[name] = value.join('=')
  }
  return jar
}

function publicList(list: List) {
  const { ownerId: _owner, ...rest } = list
  return {
    ...rest,
    wish_count: wishes.filter((w) => w.listId === list.id).length,
    updated_at: list.created_at,
  }
}
function publicWish(wish: Wish) {
  const { listId, picture, ...rest } = wish
  return { ...rest, list_id: listId, has_picture: picture !== null, created_at: now(), updated_at: now() }
}

const maxPictureBytes = 5 * 1024 * 1024

/** The type of a picture from its bytes, like the real server: the type the client sends is ignored. */
function sniff(bytes: Buffer): string | null {
  if (bytes.subarray(0, 4).equals(Buffer.from([0x89, 0x50, 0x4e, 0x47]))) return 'image/png'
  if (bytes.subarray(0, 3).equals(Buffer.from([0xff, 0xd8, 0xff]))) return 'image/jpeg'
  if (bytes.subarray(0, 4).toString('latin1') === 'GIF8') return 'image/gif'
  if (
    bytes.subarray(0, 4).toString('latin1') === 'RIFF' &&
    bytes.subarray(8, 12).toString('latin1') === 'WEBP'
  )
    return 'image/webp'
  return null
}

/** The answer for the bytes of a picture. Both the owner and the guest route use it. */
function pictureAnswer(wish: Wish | undefined, request: IncomingMessage): Answer {
  if (!wish?.picture) return problem(404, 'not_found')
  const tag = `"${wish.id}-${wish.picture.bytes.length}"`
  if (request.headers['if-none-match'] === tag) return { status: 304, headers: { ETag: tag } }
  return {
    status: 200,
    raw: wish.picture.bytes,
    headers: { 'Content-Type': wish.picture.type, ETag: tag, 'Cache-Control': 'private, no-cache' },
  }
}
function sharedWish(wish: Wish, guest: string) {
  const taken = reservations.filter((r) => r.wishId === wish.id).reduce((sum, r) => sum + r.quantity, 0)
  const own = reservations.find((r) => r.wishId === wish.id && r.guest === guest)
  return {
    id: wish.id,
    title: wish.title,
    description: wish.description,
    url: wish.url,
    shop: wish.shop,
    price_cents: wish.price_cents,
    currency: wish.currency,
    priority: wish.priority,
    quantity: wish.quantity,
    has_picture: wish.picture !== null,
    available: wish.quantity - taken,
    mine: own ? { quantity: own.quantity, state: 'reserved', name: own.name } : null,
    pledged_cents: pledges.filter((p) => p.wishId === wish.id).reduce((sum, p) => sum + p.amount_cents, 0),
    pledges: pledges
      .filter((p) => p.wishId === wish.id)
      .map((p) => ({ name: p.name, amount_cents: p.amount_cents, mine: p.guest === guest })),
  }
}

function handle(
  method: string,
  path: string,
  body: Record<string, unknown>,
  request: IncomingMessage,
  rawBody: Buffer,
): Answer {
  const jar = cookiesOf(request)
  const ownerId = sessions.get(jar.wishlist_session ?? '')
  const writing = method !== 'GET'

  if (path === '/api/auth/signup' || path === '/api/auth/login') {
    const email = String(body.email ?? '').trim()
    const password = String(body.password ?? '')
    const errors: { field: string; code: string }[] = []
    if (!email.includes('@')) errors.push({ field: 'email', code: 'invalid_format' })
    if (password.length < 10) errors.push({ field: 'password', code: 'too_short' })
    if (errors.length > 0) return problem(400, 'validation_failed', errors)
    let owner = owners.find((o) => o.email === email)
    if (path.endsWith('signup')) {
      if (owner) return problem(409, 'email_taken')
      owner = { id: randomUUID(), email, password }
      owners.push(owner)
    } else if (!owner || owner.password !== password) {
      return problem(401, 'unauthenticated')
    }
    const token = randomUUID()
    sessions.set(token, owner.id)
    return {
      status: path.endsWith('signup') ? 201 : 200,
      body: { id: owner.id, email: owner.email },
      cookies: [
        `wishlist_session=${token}; Path=/; HttpOnly; SameSite=Lax`,
        `wishlist_csrf=${randomUUID()}; Path=/; SameSite=Lax`,
      ],
    }
  }

  // The picture of a shared wish. It sets no cookie and does not look at reservations.
  const sharedPicture = /^\/api\/shared\/([^/]+)\/wishes\/([^/]+)\/picture$/.exec(path)
  if (sharedPicture) {
    const list = lists.find((l) => l.share_token === sharedPicture[1])
    const wish = wishes.find((w) => w.id === sharedPicture[2] && w.listId === list?.id && !w.archived)
    return pictureAnswer(wish, request)
  }

  const shared = /^\/api\/shared\/([^/]+)(?:\/wishes\/([^/]+)\/(reservation|pledge))?$/.exec(path)
  if (shared) {
    const list = lists.find((l) => l.share_token === shared[1])
    if (!list) return problem(404, 'not_found')
    const guest = jar.wishlist_guest ?? randomUUID()
    const cookies = jar.wishlist_guest ? [] : [`wishlist_guest=${guest}; Path=/; HttpOnly; SameSite=Lax`]
    const listWishes = wishes.filter((w) => w.listId === list.id && !w.archived)
    if (!shared[2]) {
      return {
        status: 200,
        cookies,
        body: {
          title: list.title,
          occasion: list.occasion,
          event_date: list.event_date,
          greeting: list.greeting,
          reserve_open: list.reserve_open,
          wishes: listWishes.sort((a, b) => a.position - b.position).map((w) => sharedWish(w, guest)),
        },
      }
    }
    const wish = listWishes.find((w) => w.id === shared[2])
    if (!wish) return problem(404, 'not_found')
    if (shared[3] === 'pledge') {
      if (method === 'PUT') {
        if (!list.reserve_open) return problem(403, 'list_closed')
        const amount = Number(body.amount_cents ?? 0)
        if (!Number.isInteger(amount) || amount < 1)
          return problem(400, 'validation_failed', [{ field: 'amount_cents', code: 'out_of_range' }])
        if (wish.quantity !== 1 || !wish.price_cents) return problem(409, 'not_pledgeable')
        if (reservations.some((r) => r.wishId === wish.id)) return problem(409, 'has_reservation')
        const others = pledges.filter((p) => p.wishId === wish.id && p.guest !== guest)
        if (others.reduce((s, p) => s + p.amount_cents, 0) + amount > wish.price_cents)
          return problem(409, 'not_available')
        pledges = pledges.filter((p) => !(p.wishId === wish.id && p.guest === guest))
        pledges.push({ wishId: wish.id, guest, name: String(body.name ?? ''), amount_cents: amount })
      } else if (method === 'DELETE') {
        if (!pledges.some((p) => p.wishId === wish.id && p.guest === guest)) return problem(404, 'not_found')
        pledges = pledges.filter((p) => !(p.wishId === wish.id && p.guest === guest))
      }
      return { status: 200, body: sharedWish(wish, guest), cookies }
    }
    if (method === 'PUT') {
      if (!list.reserve_open) return problem(403, 'list_closed')
      if (pledges.some((p) => p.wishId === wish.id)) return problem(409, 'has_pledge')
      const quantity = Number(body.quantity ?? 1)
      const others = reservations.filter((r) => r.wishId === wish.id && r.guest !== guest)
      if (others.reduce((s, r) => s + r.quantity, 0) + quantity > wish.quantity)
        return problem(409, 'not_available')
      reservations = reservations.filter((r) => !(r.wishId === wish.id && r.guest === guest))
      reservations.push({ wishId: wish.id, guest, quantity, name: String(body.name ?? '') })
    } else if (method === 'DELETE') {
      if (!reservations.some((r) => r.wishId === wish.id && r.guest === guest))
        return problem(404, 'not_found')
      reservations = reservations.filter((r) => !(r.wishId === wish.id && r.guest === guest))
    }
    return { status: 200, body: sharedWish(wish, guest), cookies }
  }

  // Everything else is the owner.
  if (!ownerId) return problem(401, 'unauthenticated')
  if (path === '/api/auth/logout') {
    if (jar.wishlist_csrf !== undefined && request.headers['x-csrf-token'] !== jar.wishlist_csrf)
      return problem(403, 'forbidden')
    sessions.delete(jar.wishlist_session ?? '')
    return {
      status: 204,
      cookies: ['wishlist_session=; Path=/; Max-Age=0', 'wishlist_csrf=; Path=/; Max-Age=0'],
    }
  }
  if (writing && request.headers['x-csrf-token'] !== jar.wishlist_csrf) return problem(403, 'forbidden')

  if (path === '/api/me') {
    const owner = owners.find((o) => o.id === ownerId)!
    return { status: 200, body: { id: owner.id, email: owner.email } }
  }
  const mine = (list: List | undefined) => (list && list.ownerId === ownerId ? list : undefined)
  if (path === '/api/lists') {
    if (method === 'GET')
      return { status: 200, body: { items: lists.filter((l) => l.ownerId === ownerId).map(publicList) } }
    if (!String(body.title ?? '').trim())
      return problem(400, 'validation_failed', [{ field: 'title', code: 'required' }])
    const list: List = {
      id: randomUUID(),
      ownerId,
      title: String(body.title),
      occasion: String(body.occasion ?? ''),
      event_date: (body.event_date as string | undefined) ?? null,
      greeting: String(body.greeting ?? ''),
      share_token: null,
      reserve_open: true,
      archived: false,
      created_at: now(),
    }
    lists.push(list)
    return { status: 201, body: publicList(list) }
  }
  const listRoute = /^\/api\/lists\/([^/]+)(\/share|\/wishes)?$/.exec(path)
  if (listRoute) {
    const list = mine(lists.find((l) => l.id === listRoute[1]))
    if (!list) return problem(404, 'not_found')
    if (listRoute[2] === '/share') {
      list.share_token = method === 'POST' ? randomUUID().replaceAll('-', '') : null
      return method === 'POST' ? { status: 200, body: publicList(list) } : { status: 204 }
    }
    if (listRoute[2] === '/wishes') {
      if (!String(body.title ?? '').trim())
        return problem(400, 'validation_failed', [{ field: 'title', code: 'required' }])
      const wish: Wish = {
        id: randomUUID(),
        listId: list.id,
        title: String(body.title),
        description: String(body.description ?? ''),
        url: String(body.url ?? ''),
        shop: String(body.shop ?? ''),
        price_cents: (body.price_cents as number | undefined) ?? null,
        currency: String(body.currency ?? 'EUR'),
        priority: Number(body.priority ?? 1),
        quantity: Number(body.quantity ?? 1),
        position: wishes.filter((w) => w.listId === list.id).length + 1,
        archived: false,
        picture: null,
      }
      wishes.push(wish)
      return { status: 201, body: publicWish(wish) }
    }
    if (method === 'GET') {
      return {
        status: 200,
        body: { list: publicList(list), wishes: wishes.filter((w) => w.listId === list.id).map(publicWish) },
      }
    }
    if (method === 'PATCH') {
      for (const key of ['title', 'occasion', 'greeting', 'reserve_open', 'archived'] as const) {
        if (key in body) (list as unknown as Record<string, unknown>)[key] = body[key]
      }
      if ('event_date' in body) list.event_date = body.event_date === '' ? null : String(body.event_date)
      return { status: 200, body: publicList(list) }
    }
    if (method === 'DELETE') {
      lists = lists.filter((l) => l !== list)
      wishes = wishes.filter((w) => w.listId !== list.id)
      return { status: 204 }
    }
  }
  const pictureRoute = /^\/api\/wishes\/([^/]+)\/picture$/.exec(path)
  if (pictureRoute) {
    const wish = wishes.find((w) => w.id === pictureRoute[1])
    if (!wish || !mine(lists.find((l) => l.id === wish.listId))) return problem(404, 'not_found')
    if (method === 'GET') return pictureAnswer(wish, request)
    if (method === 'DELETE') {
      wish.picture = null
      return { status: 200, body: publicWish(wish) }
    }
    if (method === 'PUT') {
      if (rawBody.length > maxPictureBytes) return problem(413, 'payload_too_large')
      if (rawBody.length === 0)
        return problem(400, 'validation_failed', [{ field: 'picture', code: 'required' }])
      const type = sniff(rawBody)
      if (!type) return problem(400, 'validation_failed', [{ field: 'picture', code: 'unsupported_type' }])
      wish.picture = { type, bytes: rawBody }
      return { status: 200, body: publicWish(wish) }
    }
  }
  const wishRoute = /^\/api\/wishes\/([^/]+)$/.exec(path)
  if (wishRoute) {
    const wish = wishes.find((w) => w.id === wishRoute[1])
    if (!wish || !mine(lists.find((l) => l.id === wish.listId))) return problem(404, 'not_found')
    if (method === 'GET') return { status: 200, body: publicWish(wish) }
    if (method === 'PATCH') {
      for (const key of [
        'title',
        'description',
        'url',
        'shop',
        'price_cents',
        'currency',
        'priority',
        'quantity',
        'archived',
      ] as const) {
        if (key in body) (wish as unknown as Record<string, unknown>)[key] = body[key]
      }
      if (body.clear_price) wish.price_cents = null
      return { status: 200, body: publicWish(wish) }
    }
    if (method === 'DELETE') {
      wishes = wishes.filter((w) => w !== wish)
      return { status: 204 }
    }
  }
  return problem(404, 'not_found')
}

async function readRaw(request: IncomingMessage): Promise<Buffer> {
  const chunks: Buffer[] = []
  for await (const chunk of request) chunks.push(chunk as Buffer)
  return Buffer.concat(chunks)
}

/** The body of a JSON request. A picture upload is raw bytes and has no JSON body. */
function parseBody(raw: Buffer, path: string): Record<string, unknown> {
  const text = raw.toString()
  return text && !path.endsWith('/picture') ? (JSON.parse(text) as Record<string, unknown>) : {}
}

function send(response: ServerResponse, answer: Answer) {
  const headers: Record<string, string | string[]> = {
    'Access-Control-Allow-Origin': appOrigin,
    'Access-Control-Allow-Credentials': 'true',
    'Cache-Control': 'no-store',
  }
  if (answer.cookies?.length) headers['Set-Cookie'] = answer.cookies
  Object.assign(headers, answer.headers)
  if (answer.raw) {
    response.writeHead(answer.status, headers).end(answer.raw)
  } else if (answer.body !== undefined) {
    headers['Content-Type'] = answer.status >= 400 ? 'application/problem+json' : 'application/json'
    response.writeHead(answer.status, headers).end(JSON.stringify(answer.body))
  } else {
    response.writeHead(answer.status, headers).end()
  }
}

createServer(async (request, response) => {
  const url = new URL(request.url ?? '/', `http://127.0.0.1:${port}`)
  const method = request.method ?? 'GET'
  if (url.pathname === '/health') return void response.writeHead(200).end('ok')
  if (url.pathname === '/__mock/reset') {
    reset()
    return void response.writeHead(204).end()
  }
  if (method === 'OPTIONS') {
    response
      .writeHead(204, {
        'Access-Control-Allow-Origin': appOrigin,
        'Access-Control-Allow-Credentials': 'true',
        'Access-Control-Allow-Methods': 'GET, POST, PUT, PATCH, DELETE',
        'Access-Control-Allow-Headers': 'content-type, x-csrf-token',
      })
      .end()
    return
  }
  // The real server refuses a change from an origin that is not allowed.
  if (method !== 'GET' && request.headers.origin !== appOrigin) {
    return send(response, problem(403, 'origin_not_allowed'))
  }
  try {
    const raw = await readRaw(request)
    send(response, handle(method, url.pathname, parseBody(raw, url.pathname), request, raw))
  } catch (error) {
    console.error(error)
    send(response, problem(500, 'internal'))
  }
}).listen(port, '127.0.0.1', () => {
  console.log(`Mock API on http://127.0.0.1:${port}`)
})
