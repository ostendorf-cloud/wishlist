// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { render } from '@testing-library/vue'
import { beforeEach, describe, expect, it } from 'vitest'

import { anOperator, installOperator, operatorFixture, removeOperator } from '../testing'
import ImprintTextDe from './ImprintTextDe.vue'
import ImprintTextEn from './ImprintTextEn.vue'
import { STORAGE } from './operator'
import PrivacyTextDe from './PrivacyTextDe.vue'
import PrivacyTextEn from './PrivacyTextEn.vue'

// The operator the server would have written into the page.
const OPERATOR = operatorFixture

beforeEach(() => {
  installOperator(OPERATOR)
})

// The texts follow the ostendorf.tech texts, adapted to what this site does. These tests pin the
// structure and the claims the adaptation rests on, so a later edit cannot drop a section or
// bring back a passage this site has no basis for. The deviations and the operator's promises
// are listed in AGENTS.md "Legal pages".

type Locale = 'de' | 'en'

const components = {
  imprint: { de: ImprintTextDe, en: ImprintTextEn },
  privacy: { de: PrivacyTextDe, en: PrivacyTextEn },
} as const

function textOf(page: 'imprint' | 'privacy', locale: Locale): string {
  const { container } = render(components[page][locale])
  return (container.textContent ?? '').replace(/\s+/g, ' ')
}

function headingsOf(page: 'imprint' | 'privacy', locale: Locale): string[] {
  const { container } = render(components[page][locale])
  return Array.from(container.querySelectorAll('h2, h3')).map((h) => h.textContent?.trim() ?? '')
}

const locales: readonly Locale[] = ['de', 'en']

describe('the imprint', () => {
  it.each([
    ['de', ['Kontakt', 'Umsatzsteuer-ID', 'Redaktionell verantwortlich nach § 18 Abs. 2 MStV']],
    ['en', ['Contact', 'VAT ID', 'Editorially responsible under Section 18(2)']],
  ] as const)('has the sections of the ostendorf.tech imprint in %s', (locale, headings) => {
    const text = textOf('imprint', locale)
    for (const heading of headings) {
      expect(text).toContain(heading)
    }
  })

  it.each(locales)('names the operator facts in %s', (locale) => {
    const text = textOf('imprint', locale)
    for (const fact of [
      OPERATOR.name,
      OPERATOR.street,
      `${OPERATOR.postalCode} ${OPERATOR.city}`,
      OPERATOR.phone,
      OPERATOR.email,
      OPERATOR.vatId,
    ]) {
      expect(text).toContain(fact)
    }
  })

  it.each(locales)('leaves out an optional fact the deployment does not set in %s', (locale) => {
    installOperator(anOperator({ phone: undefined, vatId: undefined, country: undefined }))
    const text = textOf('imprint', locale)

    expect(text).toContain(OPERATOR.email)
    expect(text).not.toContain(OPERATOR.phone)
    expect(text).not.toMatch(/DE123456789|Umsatzsteuer-ID|VAT ID|Germany/)
  })

  it.each(locales)('names the content responsible when the deployment sets one in %s', (locale) => {
    installOperator(
      anOperator({ contentResponsible: 'Max Beispiel, Beispielweg 1, 54321 Beispiel' }),
    )

    expect(textOf('imprint', locale)).toContain('Max Beispiel, Beispielweg 1, 54321 Beispiel')
  })

  it.each([
    ['de', 'Vertreten durch: Max Beispiel', 'Registereintrag: HRB 0 Beispielstadt'],
    ['en', 'Represented by: Max Beispiel', 'Register entry: HRB 0 Beispielstadt'],
  ] as const)(
    'names the representative and the register entry when the deployment sets them in %s',
    (locale, representative, register) => {
      installOperator(
        anOperator({ representative: 'Max Beispiel', register: 'HRB 0 Beispielstadt' }),
      )
      const text = textOf('imprint', locale)

      expect(text).toContain(representative)
      expect(text).toContain(register)
    },
  )

  it.each(locales)(
    'leaves out the representative and the register entry when the deployment sets none in %s',
    (locale) => {
      const text = textOf('imprint', locale)

      expect(text).not.toMatch(/Vertreten durch|Registereintrag|Represented by|Register entry/)
    },
  )

  it.each([
    ['no tag', undefined],
    ['the placeholder the server has not replaced', '__WISHLIST_OPERATOR__'],
    ['a broken value', '{"name":'],
    ['a value without a required field', JSON.stringify({ ...OPERATOR, email: '' })],
  ] as const)('says the details are not available for %s, in both pages', (_name, content) => {
    if (content === undefined) {
      removeOperator()
    } else {
      installOperator(content)
    }

    for (const page of ['imprint', 'privacy'] as const) {
      for (const locale of locales) {
        const text = textOf(page, locale)
        expect(text).not.toContain(OPERATOR.name)
        expect(text).toMatch(/JavaScript/)
      }
    }
  })

  it.each(locales)('has no dispute resolution and no terms passage in %s', (locale) => {
    const text = textOf('imprint', locale)
    expect(text).not.toMatch(/Streitbeilegung|Verbraucherschlichtung|dispute resolution/i)
    expect(text).not.toMatch(/AGB|Allgemeine Gesch|terms and conditions/i)
  })

  it('says in English that the German text is binding', () => {
    expect(textOf('imprint', 'en')).toContain(
      'This English text is a convenience translation. The German version is the legally binding one.',
    )
    expect(textOf('imprint', 'de')).toContain('Rechtlich verbindlich ist die deutsche Fassung.')
  })
})

describe('the privacy policy', () => {
  it.each([
    [
      'de',
      [
        '1. Datenschutz auf einen Blick',
        '2. Hosting',
        '3. Allgemeine Hinweise und Pflichtinformationen',
        '4. Datenerfassung auf dieser Website',
        '5. Links auf andere Websites',
      ],
    ],
    [
      'en',
      [
        '1. Data protection at a glance',
        '2. Hosting',
        '3. General information and mandatory information',
        '4. Data collection on this website',
        '5. Links to other websites',
      ],
    ],
  ] as const)(
    'keeps the five sections of the ostendorf.tech text in order in %s',
    (locale, h2s) => {
      const { container } = render(components.privacy[locale])
      const found = Array.from(container.querySelectorAll('h2')).map((h) => h.textContent?.trim())
      expect(found).toEqual([...h2s])
    },
  )

  it.each([
    [
      'de',
      [
        'Cookies',
        'Lokaler Speicher (Farbdarstellung)',
        'Server-Log-Dateien',
        'Ratenbegrenzung',
        'Besucherstatistik mit Umami',
        'Konto und Anmeldung',
        'Anmeldung über einen Identitätsanbieter',
        'Inhalte Ihres Kontos',
        'Import eines Produktlinks',
        'Bilder zu Wünschen',
        'API-Token für einen Assistenten',
        'Link zum Teilen einer Liste',
        'Geteilte Listen als Gast',
        'Anfrage per E-Mail oder Telefon',
      ],
    ],
    [
      'en',
      [
        'Cookies',
        'Local storage (colour scheme)',
        'Server log files',
        'Rate limiting',
        'Visitor statistics with Umami',
        'Account and sign in',
        'Sign in through an identity provider',
        'Content of your account',
        'Import of a product link',
        'Pictures for wishes',
        'API token for an assistant',
        'Link for sharing a list',
        'Shared lists as a guest',
        'Inquiry by email or phone',
      ],
    ],
  ] as const)('has the data collection subsections of this site in %s', (locale, expected) => {
    const found = headingsOf('privacy', locale)
    const from = found.indexOf(expected[0])
    expect(from).toBeGreaterThan(-1)
    expect(found.slice(from, from + expected.length)).toEqual([...expected])
  })

  it('has as many headings in English as in German', () => {
    expect(headingsOf('privacy', 'en')).toHaveLength(headingsOf('privacy', 'de').length)
    expect(headingsOf('imprint', 'en')).toHaveLength(headingsOf('imprint', 'de').length)
  })

  it.each(locales)('names the operator as the responsible party in %s', (locale) => {
    const text = textOf('privacy', locale)
    for (const fact of [
      OPERATOR.name,
      OPERATOR.street,
      `${OPERATOR.postalCode} ${OPERATOR.city}`,
      OPERATOR.phone,
      OPERATOR.email,
    ]) {
      expect(text).toContain(fact)
    }
  })

  it.each([
    ['de', 'Datenschutz: Beispiel Datenschutz, datenschutz@example.invalid'],
    ['en', 'Data protection: Beispiel Datenschutz, datenschutz@example.invalid'],
  ] as const)(
    'names the data protection contact when the deployment sets one in %s',
    (locale, line) => {
      installOperator(
        anOperator({ dataProtection: 'Beispiel Datenschutz, datenschutz@example.invalid' }),
      )

      expect(textOf('privacy', locale)).toContain(line)
    },
  )

  it.each(locales)(
    'leaves out the data protection contact when the deployment sets none in %s',
    (locale) => {
      expect(textOf('privacy', locale)).not.toMatch(/Datenschutz: |Data protection: /)
    },
  )

  it.each(locales)('names every cookie and the one storage key in %s', (locale) => {
    const text = textOf('privacy', locale)
    for (const name of [
      STORAGE.languageCookie,
      STORAGE.sessionCookie,
      STORAGE.loginCookie,
      STORAGE.guestCookie,
      STORAGE.themeKey,
    ]) {
      expect(text).toContain(name)
    }
    expect(text).toContain('localStorage')
  })

  it.each([
    ['de', 'höchstens vier Cookies', /höchstens drei|ein einziges Cookie/],
    ['en', 'at most four cookies', /at most three|a single cookie/],
  ] as const)('counts four cookies in %s', (locale, count, wrong) => {
    const text = textOf('privacy', locale)
    expect(text).toContain(count)
    expect(text).not.toMatch(wrong)
  })

  // Lifetimes match the code: govue's language cookie (365 days), session.DefaultIdle (2 h),
  // session.DefaultLifetime (12 h) with a non persistent cookie, and the login cookie codec's
  // default of 10 minutes. The guest cookie (365 days) is pinned in the guest claims below.
  it.each([
    [
      'de',
      [
        'Sprache (de oder en) und gilt ein Jahr.',
        'Es hat kein Ablaufdatum und Ihr Browser löscht es beim Schließen.',
        'Der Server beendet die Sitzung nach 2 Stunden ohne Nutzung, spätestens nach 12 Stunden.',
        'Es hat kein Ablaufdatum, der Server akzeptiert es höchstens 10 Minuten',
      ],
    ],
    [
      'en',
      [
        'language (de or en) and is valid for one year.',
        'It has no expiry date and your browser deletes it when you close it.',
        'The server ends the session after 2 hours without use, after 12 hours at the latest.',
        'It has no expiry date, the server accepts it for 10 minutes at most',
      ],
    ],
  ] as const)('states the lifetime of each cookie in %s', (locale, clauses) => {
    const text = textOf('privacy', locale)
    for (const clause of clauses) {
      expect(text).toContain(clause)
    }
  })

  it.each([
    [
      'de',
      [
        'Wenn Sie einen Wunsch reservieren, speichert der Server in der Datenbank den SHA-256-Wert Ihres Schlüssels, den Wunsch, die Anzahl und den Zeitpunkt.',
        'Wenn Sie sich an einem Wunsch beteiligen, speichert der Server den SHA-256-Wert Ihres Schlüssels, den Wunsch, den Betrag in Cent, den Namen, den Sie freiwillig dazu angeben, und den Zeitpunkt.',
        'Andere Gäste derselben Liste sehen Betrag und Namen.',
        'Die Besitzerin oder der Besitzer der Liste erfährt weder, dass es Beteiligungen gibt, noch deren Beträge, Namen oder Summe.',
        'Sie können sie jederzeit zurücknehmen, auch wenn die Liste geschlossen ist.',
        'Wenn Sie einen Kommentar zu einem Wunsch schreiben, speichert der Server den Text, den Namen, den Sie freiwillig dazu angeben, den Zeitpunkt, den Wunsch und den SHA-256-Wert Ihres Schlüssels.',
        'Reservierungen, Beteiligungen und Kommentare werden außerdem gelöscht, wenn die Besitzerin oder der Besitzer den Wunsch oder die Liste löscht.',
        'ein Schlüssel für alle geteilten Listen',
        'Es läuft nach 365 Tagen ab, und jeder erfolgreiche Besuch verlängert es.',
      ],
    ],
    [
      'en',
      [
        'If you reserve a wish, the server stores in the database the SHA-256 value of your key, the wish, the quantity and the time.',
        'If you contribute to a wish, the server stores the SHA-256 value of your key, the wish, the amount in cents, the name you give voluntarily and the time.',
        'Other guests of the same list see the amount and the name.',
        'The owner of the list learns neither that contributions exist nor their amounts, names or total.',
        'You can withdraw it at any time, even when the list is closed.',
        'If you write a comment on a wish, the server stores the text, the name you give voluntarily, the time, the wish and the SHA-256 value of your key.',
        'Reservations, contributions and comments are also deleted when the owner deletes the wish or the list.',
        'one key applies to all shared lists',
        'It expires after 365 days, and every successful visit extends it.',
      ],
    ],
  ] as const)('keeps the guest and pledge claims in %s', (locale, clauses) => {
    const text = textOf('privacy', locale)
    for (const clause of clauses) {
      expect(text).toContain(clause)
    }
  })

  // The claims of the MCP token section, see docs/adr/0002-mcp-server.md. A change of what the
  // server stores or counts there changes these clauses in the same commit.
  it.each([
    [
      'de',
      [
        'den SHA-256-Wert des Tokens, nie das Token selbst',
        'Der Assistent sieht keine Reservierungen, Beteiligungen, Kommentare oder Namen von Gästen.',
        'jeden Werkzeugaufruf eines gültigen Tokens auf',
        'Sie können bis zu 10 Token gleichzeitig haben',
        'ein neues widerruft kein anderes',
        'mit einem widerrufenen oder abgelaufenen Token wird abgewiesen',
        'zeichnet der Server den Zeitpunkt, das Token und den Grund (widerrufen oder abgelaufen) auf, ohne das Token selbst',
        'Höchstens 60 solche Aufzeichnungen je Token und Minute legt der Server an',
        'mit einem Token, das der Server nicht kennt, hinterlässt keine Aufzeichnung',
        'Die Aufzeichnungen enthalten keine IP-Adresse und keinen Inhalt eines Wunsches.',
        'je Token (höchstens 60 pro Minute)',
        'je IP-Adresse (höchstens 10 in 15 Minuten)',
        'Löschen Sie Ihr Konto, werden sie mit gelöscht.',
      ],
    ],
    [
      'en',
      [
        'the SHA-256 value of the token, never the token itself',
        'The assistant cannot see reservations, contributions, comments or the names of guests.',
        'every tool call of a valid token',
        'You can have up to 10 tokens at a time',
        'a new one revokes no other',
        'A request with a revoked or expired token is refused before any tool runs',
        'the server records the time, the token and the reason (revoked or expired), without the token itself',
        'The server makes at most 60 such records per token and minute',
        'A request with a token the server does not know leaves no record',
        'The records hold no IP address and no content of a wish.',
        'per token (at most 60 per minute)',
        'per IP address (at most 10 in 15 minutes)',
        'Deleting your account deletes them with it.',
      ],
    ],
  ] as const)('keeps the API token claims in %s', (locale, clauses) => {
    const text = textOf('privacy', locale)
    for (const clause of clauses) {
      expect(text).toContain(clause)
    }
  })

  it.each([
    [
      'de',
      [
        'Eine Registrierung gilt erst mit dem ersten gültigen Code als bestätigt.',
        'älter als 24 Stunden sind und zu denen keine Liste gehört',
        'nur als Argon2id-Hash und nie im Klartext',
        'Das TOTP-Geheimnis liegt in der Datenbank unverschlüsselt.',
        'nach 2 Stunden ohne Nutzung, spätestens nach 12 Stunden',
        'Die Seite hält ein CSRF-Token',
        'je Adresse (5 pro Minute), je Anmeldename und Adresse (10 in 15 Minuten) und je Anmeldename allein (100 pro Stunde)',
        'nur dann ein Konto für sie an, wenn die Registrierung geöffnet ist',
        'openid, profile und email',
        'der Server akzeptiert es höchstens 10 Minuten',
        'Die Zuordnung erfolgt allein über Aussteller und Subject, nie über die E-Mail-Adresse.',
      ],
    ],
    [
      'en',
      [
        'A registration counts as confirmed only with the first valid code.',
        'are older than 24 hours and have no list',
        'only as an Argon2id hash and never in plain text',
        'The TOTP secret is stored unencrypted in the database.',
        'after 2 hours without use, after 12 hours at the latest',
        'The page keeps a CSRF token',
        'per address (5 per minute), per sign in name and address (10 in 15 minutes) and per sign in name alone (100 per hour)',
        'creates an account for it only if registration is open',
        'openid, profile and email',
        'the server accepts it for 10 minutes at most',
        'The match is made by issuer and subject alone, never by email address.',
      ],
    ],
  ] as const)('keeps the account and sign in claims in %s', (locale, clauses) => {
    const text = textOf('privacy', locale)
    for (const clause of clauses) {
      expect(text).toContain(clause)
    }
  })

  it.each([
    [
      'de',
      [
        'mehr als 300 pro Minute',
        'nach den ersten 64 Bit der Adresse',
        'bis zu 100000 Einträge',
        'spätestens bei einer der nächsten Anfragen entfernt',
        'Der Server räumt nicht von sich aus auf, sondern nur, wenn eine Anfrage eintrifft',
        'Programmierschnittstelle unter /api',
        'Für Seitenaufrufe und die zugehörigen Dateien gilt sie nicht.',
      ],
    ],
    [
      'en',
      [
        'more than 300 per minute',
        'by the first 64 bits of the address',
        'up to 100000 entries',
        'removed at the latest at one of the next requests',
        'The server does not tidy up on its own, only when a request arrives',
        'programming interface under /api',
        'It does not apply to page views and the files that belong to them.',
      ],
    ],
  ] as const)('keeps the rate limit claims in %s', (locale, clauses) => {
    const text = textOf('privacy', locale)
    for (const clause of clauses) {
      expect(text).toContain(clause)
    }
  })

  it.each([
    [
      'de',
      'spätestens bei einer der nächsten Anfragen entfernt',
      /bei der nächsten Anfrage entfernt/,
    ],
    ['en', 'removed at the latest at one of the next requests', /removed at the next request/],
  ] as const)(
    'says an entry of a counter goes at the latest at one of the next requests, in both counters in %s',
    (locale, sentence, wrong) => {
      const text = textOf('privacy', locale)
      // One sentence for the general limit and one for the limits of the password routes.
      expect(text.split(sentence)).toHaveLength(3)
      expect(text).not.toMatch(wrong)
    },
  )

  it.each([
    [
      'de',
      [
        'Ohne Ihren Sprachwechsel wird es nicht gesetzt.',
        'Es ist für Skripte der Seite lesbar',
        'Unser Server liest es nur, um Sie beim Aufruf der Adressen des Impressums und der Datenschutzerklärung ohne Sprachangabe (/imprint und /privacy) in die gewählte Sprache zu leiten.',
        'außer auf den Seiten des Impressums und der Datenschutzerklärung, deren Sprache der Pfad (/de oder /en) bestimmt',
        'Beim nächsten Besuch liest Ihr Browser die Wahl dort wieder aus.',
        'Die Wahl wird nicht an unseren Server gesendet.',
        'Außer den genannten Cookies und diesem Schlüssel speichern wir keine weiteren Informationen in Ihrem Endgerät, greifen nicht auf dort gespeicherte Informationen zu',
        'Der Abruf eines Bildes setzt kein Cookie und schreibt nichts in die Datenbank.',
        'Ein Link, der nichts öffnet, setzt kein Cookie.',
      ],
    ],
    [
      'en',
      [
        'Without your language change it is not set.',
        'Scripts of the page can read it',
        'Our server reads it only to send you to the chosen language when you open the addresses of the imprint and the privacy policy without a language (/imprint and /privacy).',
        'except on the pages of the imprint and the privacy policy, whose language is set by the path (/de or /en)',
        'On your next visit your browser reads the choice from there.',
        'The choice is not sent to our server.',
        'Except for the cookies named above and this key, we store no further information in your end device, do not access information stored there',
        'Fetching a picture sets no cookie and writes nothing to the database.',
        'A link that opens nothing sets no cookie.',
      ],
    ],
  ] as const)('keeps the client storage and server behaviour claims in %s', (locale, clauses) => {
    const text = textOf('privacy', locale)
    for (const clause of clauses) {
      expect(text).toContain(clause)
    }
  })

  it.each([
    [
      'de',
      [
        'eine zufällige, von unserem Server vergebene Anfrage-Kennung',
        'alle Seiten der Anwendung (etwa Listen, Wünsche, Anmeldung und geteilte Listen) tragen dasselbe Muster „/“',
        'die Seiten des Impressums und der Datenschutzerklärung je ein eigenes',
        'bei einer Adresse, die es nicht gibt, „/“ oder „/api/“',
        'In keinem Fall die vollständige aufgerufene Adresse mit allen enthaltenen Parametern, Kennungen oder dem Link-Schlüssel einer geteilten Liste',
      ],
      /ein fester Platzhalter|bei einem Seitenaufruf, welche Seite/,
    ],
    [
      'en',
      [
        'a random request ID assigned by our server',
        'all pages of the application (such as lists, wishes, sign in and shared lists) carry the same pattern “/”',
        'the pages of the imprint and the privacy policy one of their own each',
        'for an address that does not exist “/” or “/api/”',
        'Never the full address that was opened with all the parameters, IDs or the link key of a shared list it contains',
      ],
      /a fixed placeholder|for a page view, which page/,
    ],
  ] as const)(
    'states what the application log records as the route in %s',
    (locale, clauses, old) => {
      const text = textOf('privacy', locale)
      for (const clause of clauses) {
        expect(text).toContain(clause)
      }
      // The first draft claimed every page and every unknown address told its own pattern.
      expect(text).not.toMatch(old)
    },
  )

  it.each([
    [
      'de',
      [
        'spätestens nach 30 Tagen automatisch gelöscht',
        'nach 14 Monaten automatisch gelöscht',
        'Die Website wird auf eigener Hardware in Deutschland betrieben.',
        'IP-Adresse in voller Länge',
        'Nicht erfasst werden im Zugriffsprotokoll der Anwendung der Browsertyp Ihres Geräts (User-Agent) und eine etwaige Referrer-URL.',
        'gekürzt auf das Netz /24 (IPv4) bzw. /48 (IPv6)',
        'aufgerufene Seite als Routenmuster der Website',
        'eine geteilte Liste erscheint als Startseite',
        '„Do Not Track“ (DNT) oder „Global Privacy Control“ (GPC)',
        'Protokoll, Domain und gegebenenfalls Port, ohne Pfad und Parameter',
        'Anfragen aus privaten Adressbereichen',
      ],
    ],
    [
      'en',
      [
        'automatically deleted after 30 days at the latest',
        'automatically deleted after 14 months',
        'The website runs on our own hardware in Germany.',
        'the full IP address',
        'The application’s access log does not record the browser type of your device (user agent) and any referrer URL.',
        'shortened to the network /24 (IPv4) or /48 (IPv6)',
        'the page opened, as the route pattern of the website',
        'a shared list appears as the start page',
        '“Do Not Track” (DNT) or “Global Privacy Control” (GPC)',
        'protocol, domain and, where applicable, port, without path and parameters',
        'requests from private address ranges',
      ],
    ],
  ] as const)('keeps the operator promises and the statistics claims in %s', (locale, clauses) => {
    const text = textOf('privacy', locale)
    for (const clause of clauses) {
      expect(text).toContain(clause)
    }
  })

  it.each(locales)('names the legal bases of the template in %s', (locale) => {
    const text = textOf('privacy', locale)
    const bases =
      locale === 'de'
        ? ['Art. 6 Abs. 1 lit. b DSGVO', 'Art. 6 Abs. 1 lit. f DSGVO', 'Art. 21 DSGVO']
        : ['Art. 6(1)(b) GDPR', 'Art. 6(1)(f) GDPR', 'Art. 21 GDPR']
    for (const basis of bases) {
      expect(text).toContain(basis)
    }
  })

  it.each([
    [
      'de',
      [
        /Hetzner|Cloudflare|Google|Instagram|Facebook|WhatsApp|LinkedIn|GitHub/,
        /Sentry|Matomo|Plausible/,
        /Streitbeilegung|Verbraucherschlichtung/,
        /Kontaktdatei|contact\.json|vCard/i,
        /307|404|Statuscode 4/,
        /Wenn die Besucherstatistik eingeschaltet ist/,
        /Es gibt kein Konto|ohne Konto gibt|keine Inhalte ein, und es werden keine/,
        /nicht modifiziert|Not Modified|304/,
        /TikTok|Twitter/,
      ],
    ],
    [
      'en',
      [
        /Hetzner|Cloudflare|Google|Instagram|Facebook|WhatsApp|LinkedIn|GitHub/,
        /Sentry|Matomo|Plausible/,
        /dispute resolution|consumer arbitration/i,
        /contact file|contact\.json|vCard/i,
        /307|404|status code 4/,
        /When visitor statistics are switched on/,
        /There is no account|without an account.*enters no content|no content is stored/,
        /Not Modified|304/,
        /TikTok|Twitter/,
      ],
    ],
  ] as const)('keeps out what this site has no basis for in %s', (locale, forbidden) => {
    const text = textOf('privacy', locale)
    for (const pattern of forbidden) {
      expect(text).not.toMatch(pattern)
    }
  })

  it('sets the formal address in German and never the informal one', () => {
    const text = textOf('privacy', 'de')
    expect(text).toMatch(/\bIhre\b/)
    expect(text).not.toMatch(/\b(du|dich|dein|deine|deinen|deinem|deiner)\b/i)
  })
})
