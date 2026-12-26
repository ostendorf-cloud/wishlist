// SPDX-License-Identifier: Apache-2.0

// Serves the static build for the browser tests the way the file server of the image does in the
// mode site: a directory path without a trailing slash answers 301 to the path with it, and a path
// that is no file and no directory with an index.html answers 404 with the page 404.html. The image and its policy are tested by `task check:image-run`.
import { createServer } from 'node:http'
import { readFile, stat } from 'node:fs/promises'
import { extname, join, normalize } from 'node:path'
import { fileURLToPath } from 'node:url'

const port = Number(process.env.E2E_LANDING_PORT ?? 4273)
const root = fileURLToPath(new URL('../.output/public', import.meta.url))

const types: Record<string, string> = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.webp': 'image/webp',
  '.txt': 'text/plain; charset=utf-8',
  '.xml': 'application/xml',
}

// The build of the suite holds the placeholders of the file server for the operator and the privacy
// switches. The server fills them with invented values, as static-server does. Every one has a value:
// static-server also removes the element of an empty value, which this server does not.
const values: Record<string, string> = {
  operator_name: 'Example Operator',
  operator_street: 'Example Street 1',
  operator_postal_code: '12345',
  operator_city: 'Example City',
  operator_email: 'legal@example.com',
  operator_country: 'Exampleland',
  operator_phone: '+49 30 000000',
  operator_representative: 'Example Representative',
  operator_register: 'Example Register 1',
  operator_vat_id: 'DE000000000',
  operator_content_responsible: 'Example Editor',
  operator_data_protection: 'privacy@example.com',
  privacy_self_hosting: 'on',
  privacy_hetzner_hosting: 'on',
  privacy_cloudflare: 'on',
  privacy_hetzner_mail: 'on',
}
const fill = (text: string) =>
  text.replace(/https:\/\/__ss_([a-z_]+?)__\.invalid/g, (_, name: string) => values[name] ?? '')

async function find(pathname: string): Promise<string | null> {
  const clean = normalize(decodeURIComponent(pathname)).replace(/^(\.\.[/\\])+/, '')
  for (const candidate of [join(root, clean), join(root, clean, 'index.html')]) {
    if (!candidate.startsWith(root)) continue
    try {
      if ((await stat(candidate)).isFile()) return candidate
    } catch {
      // Try the next candidate.
    }
  }
  return null
}

async function isDirectory(pathname: string): Promise<boolean> {
  const clean = normalize(decodeURIComponent(pathname)).replace(/^(\.\.[/\\])+/, '')
  const candidate = join(root, clean)
  if (!candidate.startsWith(root)) return false
  try {
    return (await stat(candidate)).isDirectory()
  } catch {
    return false
  }
}

createServer(async (request, response) => {
  const url = new URL(request.url ?? '/', `http://127.0.0.1:${port}`)
  if (!url.pathname.endsWith('/') && (await isDirectory(url.pathname))) {
    response.writeHead(301, { Location: `${url.pathname}/${url.search}` })
    response.end()
    return
  }
  const file = await find(url.pathname)
  const status = file ? 200 : 404
  const path = file ?? join(root, '404.html')
  const extension = extname(path)
  response.writeHead(status, { 'Content-Type': types[extension] ?? 'application/octet-stream' })
  const body = await readFile(path)
  response.end(['.html', '.js', '.json'].includes(extension) ? fill(body.toString()) : body)
}).listen(port, '127.0.0.1', () => {
  console.log(`Landing page on http://127.0.0.1:${port}`)
})
