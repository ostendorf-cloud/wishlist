// Content, all rights reserved. See NOTICE.

// The own sections of the privacy page of my-wishes, and what the browser stores for the app and the
// documentation beyond the shared text of the library. They describe the code as it is: a change of
// what the app stores, shows or deletes changes this text in both languages. The German text is the
// binding one.

export interface PrivacySection {
  id: string
  title: string
  paragraphs: readonly string[]
}

export const privacySections: Record<'de-DE' | 'en-US', readonly PrivacySection[]> = {
  'de-DE': [
    {
      id: 'scope',
      title: 'Geltungsbereich',
      paragraphs: [
        'Diese Datenschutzerklärung gilt für die Startseite, die App und die Dokumentation von my-wishes. In der App führen Personen mit einem Konto Wunschlisten. Gäste öffnen eine Liste über einen Link und brauchen kein Konto.',
      ],
    },
    {
      id: 'account',
      title: 'Konto und Anmeldung',
      paragraphs: [
        'Zu einem Konto speichern wir Ihre E-Mail-Adresse und den Zeitpunkt, zu dem das Konto angelegt und zuletzt geändert wurde. Wenn Sie ein Passwort festlegen, speichern wir davon nur einen Hash, also einen Prüfwert, der das Passwort nicht enthält.',
        'Wenn Sie sich über einen Anmeldedienst anmelden, leitet Ihr Browser Sie dorthin weiter. Der Name des Dienstes steht auf der Schaltfläche der Anmeldeseite. Der Dienst erfährt, dass Sie sich bei my-wishes anmelden. Wir erhalten von ihm Ihre E-Mail-Adresse, die Angabe, ob sie bestätigt ist, und eine Kennung Ihres Kontos bei diesem Dienst. Wenn die Anmeldung auf eine Gruppe beschränkt ist, prüfen wir auch diese Angabe und speichern sie nicht. Wir speichern die Adresse des Dienstes und die Kennung, damit wir Ihr Konto bei der nächsten Anmeldung wiederfinden.',
        'Wenn Sie den zweiten Faktor einschalten, speichern wir seinen geheimen Schlüssel verschlüsselt und die Wiederherstellungscodes nur als Hash. Dazu speichern wir, wann ein Wiederherstellungscode benutzt wurde, die Zahl der Fehlversuche und eine Sperre, die daraus folgt.',
        'Für jede Anmeldung speichern wir eine Sitzung mit Beginn und Ablauf. Die Schlüssel der Sitzung stehen bei uns nur als Hash. Die Sitzung endet, wenn Sie sich abmelden, und spätestens nach einer festen Zeit, in der Voreinstellung nach 30 Tagen. Wenn Sie Ihr Passwort ändern oder zurücksetzen oder den zweiten Faktor einschalten, enden auch Sitzungen früher. Abgelaufene Sitzungen löscht der Server automatisch.',
        'Wir verarbeiten diese Daten, um Ihnen das Konto bereitzustellen und es vor fremdem Zugriff zu schützen. Grundlage ist Art. 6 Abs. 1 lit. b DSGVO.',
        'Sie können Ihr Konto in den Einstellungen der App selbst löschen. Damit löschen wir Ihre Anmeldedaten, Listen, Wünsche und API-Tokens und alles, was Gäste auf Ihren Listen eingetragen haben. Sicherungskopien, die vorher entstanden sind, können die Daten noch enthalten.',
      ],
    },
    {
      id: 'lists',
      title: 'Listen und Wünsche',
      paragraphs: [
        'Wir speichern, was Sie zu Ihren Listen und Wünschen eingeben: bei einer Liste Titel, Anlass, Datum und Grußtext, bei einem Wunsch Titel, Beschreibung, Link, Shop, Preis, Priorität, Anzahl und Bild. Andere sehen eine Liste erst, wenn Sie den Gästelink einschalten. Dann sieht sie jede Person, die den Link hat. Wenn Sie den Link ausschalten oder die Liste archivieren, öffnet der Link sie nicht mehr.',
        'Eine Liste oder ein Wunsch bleibt gespeichert, bis Sie sie oder ihn löschen. Damit löschen wir auch die Einträge der Gäste dazu. Archivieren löscht nichts. Grundlage ist Art. 6 Abs. 1 lit. b DSGVO.',
      ],
    },
    {
      id: 'pictures',
      title: 'Bilder und Shop-Links',
      paragraphs: [
        'Ein Bild, das Sie hochladen, speichern wir unverändert, auch mit Angaben in der Datei wie dem Aufnahmeort. Gäste können es sehen, solange die Liste geteilt ist. Wenn Sie das Bild ersetzen, entfernen oder den Wunsch, die Liste oder das Konto löschen, löscht der Server auch die Datei. Gelingt ihm das nicht, bleibt die Datei im Speicher, ist über die App aber nicht mehr abrufbar.',
        'Wenn Sie einen Wunsch aus einem Shop-Link ausfüllen lassen, ruft unser Server die Seite des Shops und ihr Bild ab. Der Shop erhält dabei die Adresse unseres Servers und die Spracheinstellung Ihres Browsers, aber nicht Ihre IP-Adresse. Das Bild speichern wir. Benutzt kein Wunsch es, löscht der Server es nach 24 Stunden. Schlägt der Abruf fehl, steht der Name des Shop-Servers in unserem Protokoll.',
      ],
    },
    {
      id: 'guests',
      title: 'Was Gäste eingeben',
      paragraphs: [
        'Als Gast brauchen Sie kein Konto. Wenn Sie einen Wunsch übernehmen, speichern wir die Anzahl, den Stand („übernommen“ oder „gekauft“) und den Namen, falls Sie einen angeben. Bei einer Geldzusage speichern wir den Betrag und den Namen, falls Sie einen angeben. Es wird kein Geld über my-wishes gezahlt. Bei einem Kommentar speichern wir den Text und den Namen, falls Sie einen angeben, und die Antworten darauf. Zu jedem Eintrag speichern wir den Zeitpunkt und den Hash eines zufälligen Schlüssels aus dem Cookie „__Host-wishlist_guest“. Daran erkennt die App Ihre Einträge wieder.',
        'Andere Gäste der Liste sehen, wie viele Stücke eines Wunsches noch offen sind, aber nicht, wer ihn übernommen hat. Geldzusagen sehen sie mit Betrag und Namen. Einen Kommentar und die Antworten darauf sehen nur Sie und die Person, der die Liste gehört.',
        'Solange die Liste geteilt ist und Sie das Cookie noch haben, können Sie eine Übernahme zurückgeben, eine Zusage zurückziehen und einen Kommentar löschen. Damit löschen wir den Eintrag. Sonst bleibt er gespeichert, bis der Wunsch, die Liste oder das Konto gelöscht wird. Kommentare kann auch die Person löschen, der die Liste gehört. Eine automatische Frist gibt es nicht. Wenn Sie das Cookie nicht mehr haben, schreiben Sie uns.',
        'Wir verarbeiten diese Daten, damit niemand dasselbe Geschenk zweimal kauft und Gäste Fragen stellen können. Grundlage ist unser berechtigtes Interesse daran nach Art. 6 Abs. 1 lit. f DSGVO.',
      ],
    },
    {
      id: 'surprise',
      title: 'Was die Person nicht sieht, der die Liste gehört',
      paragraphs: [
        'Die App zeigt der Person, der die Liste gehört, in ihrem Konto weder Übernahmen noch Geldzusagen, auch nicht, dass es welche gibt. Das ist fest eingebaut und lässt sich nicht umstellen. Bei einem Kommentar sieht sie den Text, den Zeitpunkt und den angegebenen Namen.',
        'Die Regel hat Grenzen. Wer den Gästelink der eigenen Liste öffnet, sieht dort dasselbe wie jeder Gast: die offenen Stücke und die Geldzusagen mit Namen. Wir als Betreiber können die Einträge in der Datenbank lesen.',
      ],
    },
    {
      id: 'assistants',
      title: 'API-Tokens und Assistenten',
      paragraphs: [
        'Sie können einem Programm, etwa einem KI-Assistenten, mit einem API-Token Zugriff auf Ihre Listen und Wünsche geben. Das Programm erhält dann deren Inhalt, aber nicht, was Gäste übernommen oder zugesagt haben. Wir speichern den Namen des Tokens, seinen Hash, die Art des Zugriffs und die Zeitpunkte, zu denen es angelegt, zuletzt benutzt und widerrufen wurde. Auch ein widerrufenes Token bleibt gespeichert, bis Sie Ihr Konto löschen. Lehnt der Server einen Aufruf ab, speichern wir 90 Tage lang Zeitpunkt, Token, Werkzeug und Grund, damit Sie es in der App nachsehen können. Grundlage ist Art. 6 Abs. 1 lit. b DSGVO.',
      ],
    },
    {
      id: 'mail-and-address',
      title: 'E-Mails und IP-Adresse',
      paragraphs: [
        'Die App verschickt keine E-Mails, weder an Sie noch an Gäste.',
        'Um Anmeldungen, Einträge von Gästen und Aufrufe mit einem ungültigen API-Token zu begrenzen, zählt der Server sie je IP-Adresse. Die Adresse steht dafür nur im Arbeitsspeicher und nicht in der Datenbank. Grundlage ist unser berechtigtes Interesse am Schutz vor Missbrauch nach Art. 6 Abs. 1 lit. f DSGVO.',
      ],
    },
    {
      id: 'cookies',
      title: 'Cookies',
      paragraphs: [
        'Die Startseite setzt keine Cookies. Die App setzt diese Cookies: „__Host-wishlist_session“ hält Sie angemeldet, und „__Host-wishlist_csrf“ schützt Ihre Eingaben vor Anfragen fremder Seiten. Beide setzt der Server bei der Anmeldung. Sie gelten so lange wie die Sitzung und werden beim Abmelden gelöscht. „__Host-wishlist_oidc“ gilt höchstens 10 Minuten und merkt sich während der Anmeldung über einen Anmeldedienst, zu welcher Anfrage die Antwort gehört.',
        '„__Host-wishlist_guest“ enthält den zufälligen Schlüssel, an dem die App Ihre Einträge als Gast wiedererkennt. Der Server setzt es, wenn Sie eine geteilte Liste öffnen. Es gilt 365 Tage. Diese Cookies sind für die Funktionen nötig, die Sie aufrufen (§ 25 Abs. 2 Nr. 2 TDDDG).',
        'Die API-Referenz der Dokumentation setzt zwei Cookies, die ein Jahr gelten, wenn Sie dort eine Auswahl treffen: „duxt-request-sample“ für die Programmiersprache der Beispiele und „duxt-request-body-view“ für die Ansicht der Eingabe. Sie können alle Cookies in den Einstellungen Ihres Browsers löschen.',
      ],
    },
  ],
  'en-US': [
    {
      id: 'scope',
      title: 'Scope',
      paragraphs: [
        'This privacy policy applies to the start page, the app and the documentation of my-wishes. In the app, people with an account keep wish lists. Guests open a list through a link and need no account.',
      ],
    },
    {
      id: 'account',
      title: 'Account and sign-in',
      paragraphs: [
        'For an account we store your email address and the time at which the account was created and last changed. If you set a password, we store only a hash of it, a check value that does not contain the password.',
        'If you sign in through a sign-in service, your browser takes you there. The name of the service is on the button of the sign-in page. The service learns that you sign in to my-wishes. From it we receive your email address, whether it is confirmed, and an identifier of your account at this service. If the sign-in is limited to a group, we check that information too and do not store it. We store the address of the service and the identifier, so that we find your account at the next sign-in.',
        'If you turn on the second factor, we store its secret key encrypted and the recovery codes only as hashes. We also store when a recovery code was used, the number of failed attempts and a lock that follows from them.',
        'For each sign-in we store a session with its start and its end. We hold the keys of the session only as hashes. The session ends when you sign out, and at the latest after a fixed time, 30 days by default. If you change or reset your password or turn on the second factor, sessions also end earlier. The server deletes expired sessions automatically.',
        'We process this data to provide the account to you and to protect it against access by others. The basis is Art. 6(1)(b) GDPR.',
        'You can delete your account yourself in the settings of the app. This deletes your sign-in data, lists, wishes and API tokens, and everything guests entered on your lists. Backups made before that can still contain the data.',
      ],
    },
    {
      id: 'lists',
      title: 'Lists and wishes',
      paragraphs: [
        'We store what you enter for your lists and wishes: for a list the title, the occasion, the date and the greeting, for a wish the title, the description, the link, the shop, the price, the priority, the quantity and the picture. Others see a list only after you turn on the guest link. Then everyone who has the link sees it. If you turn the link off or archive the list, the link no longer opens it.',
        'A list or a wish stays stored until you delete it. This also deletes what guests entered for it. Archiving deletes nothing. The basis is Art. 6(1)(b) GDPR.',
      ],
    },
    {
      id: 'pictures',
      title: 'Pictures and shop links',
      paragraphs: [
        'We store a picture you upload unchanged, including information in the file such as the place where it was taken. Guests can see it while the list is shared. If you replace or remove the picture, or delete the wish, the list or the account, the server also deletes the file. If that fails, the file stays in the storage, but it can no longer be opened through the app.',
        "If you have a wish filled in from a shop link, our server fetches the page of the shop and its picture. The shop receives the address of our server and the language setting of your browser, but not your IP address. We store the picture. If no wish uses it, the server deletes it after 24 hours. If the fetch fails, the name of the shop's server is in our log.",
      ],
    },
    {
      id: 'guests',
      title: 'What guests enter',
      paragraphs: [
        'As a guest you need no account. If you take a wish, we store the quantity, the state ("taken" or "bought") and the name, if you give one. For a pledge of money we store the amount and the name, if you give one. No money is paid through my-wishes. For a comment we store the text and the name, if you give one, and the answers to it. With each entry we store its time and the hash of a random key from the cookie "__Host-wishlist_guest". The app recognizes your entries by it.',
        'Other guests of the list see how many pieces of a wish are still open, but not who took it. They see pledges with the amount and the name. Only you and the person who owns the list see a comment and the answers to it.',
        'While the list is shared and you still have the cookie, you can give a wish back, withdraw a pledge and delete a comment. This deletes the entry. Otherwise it stays stored until the wish, the list or the account is deleted. The person who owns the list can delete comments too. There is no automatic deadline. If you no longer have the cookie, write to us.',
        'We process this data so that nobody buys the same gift twice and guests can ask questions. The basis is our legitimate interest in this under Art. 6(1)(f) GDPR.',
      ],
    },
    {
      id: 'surprise',
      title: 'What the owner of the list does not see',
      paragraphs: [
        'In their account, the app shows the person who owns the list neither what guests took nor what they pledged, not even that there is anything. This is built in and cannot be changed. For a comment they see the text, the time and the name that was given.',
        'The rule has limits. Whoever opens the guest link of their own list sees there what every guest sees: the open pieces and the pledges with their names. We as the operator can read the entries in the database.',
      ],
    },
    {
      id: 'assistants',
      title: 'API tokens and assistants',
      paragraphs: [
        'With an API token you can give a program, such as an AI assistant, access to your lists and wishes. The program then receives their content, but not what guests took or pledged. We store the name of the token, its hash, the kind of access and the times at which it was created, last used and revoked. A revoked token also stays stored until you delete your account. If the server refuses a call, we store the time, the token, the tool and the reason for 90 days, so that you can look it up in the app. The basis is Art. 6(1)(b) GDPR.',
      ],
    },
    {
      id: 'mail-and-address',
      title: 'Emails and IP address',
      paragraphs: [
        'The app sends no emails, neither to you nor to guests.',
        'To limit sign-ins, entries of guests and calls with an invalid API token, the server counts them per IP address. For this the address is only in the working memory and not in the database. The basis is our legitimate interest in protection against abuse under Art. 6(1)(f) GDPR.',
      ],
    },
    {
      id: 'cookies',
      title: 'Cookies',
      paragraphs: [
        'The start page sets no cookies. The app sets these cookies: "__Host-wishlist_session" keeps you signed in, and "__Host-wishlist_csrf" protects your entries against requests of other sites. The server sets both when you sign in. They last as long as the session and are deleted when you sign out. "__Host-wishlist_oidc" lasts at most 10 minutes and remembers, during a sign-in through a sign-in service, which request the answer belongs to.',
        '"__Host-wishlist_guest" holds the random key by which the app recognizes your entries as a guest. The server sets it when you open a shared list. It lasts 365 days. These cookies are necessary for the functions you call up (Section 25(2) no. 2 TDDDG).',
        'The API reference of the documentation sets two cookies that last one year when you make a choice there: "duxt-request-sample" for the programming language of the examples and "duxt-request-body-view" for the view of the input. You can delete all cookies in the settings of your browser.',
      ],
    },
  ],
}

export const browserStorage: Record<'de-DE' | 'en-US', readonly string[]> = {
  'de-DE': [
    'Die App und die Dokumentation von my-wishes setzen außerdem die Cookies, die im Abschnitt „Cookies“ stehen.',
    'Die Dokumentation speichert die Sprache nicht, sie steht in der Adresse der Seite. Dafür legt sie eigene Einträge im lokalen Speicher an. Schon beim ersten Aufruf speichert Ihr Browser unter „nuxt-color-mode“ die Farbdarstellung, unter „duxt:recent-pages“ die Adressen und Titel der Seiten, die Sie zuletzt gelesen haben, und unter „duxt:announcements“ die Hinweise, die Sie geschlossen haben. Wenn Sie die Suche öffnen, speichert Ihr Browser den Suchindex unter Schlüsseln, die mit „content_“ beginnen. Die Suche läuft in Ihrem Browser, und Ihre Suchbegriffe werden nicht an unseren Server gesendet. Die Einträge bleiben gespeichert, bis Sie sie in den Einstellungen Ihres Browsers löschen.',
  ],
  'en-US': [
    'The app and the documentation of my-wishes also set the cookies named in the section "Cookies".',
    'The documentation does not store the language, it is in the address of the page. It creates entries of its own in the local storage. From the first visit on, your browser stores the color scheme under "nuxt-color-mode", the addresses and titles of the pages you read last under "duxt:recent-pages", and the notices you have closed under "duxt:announcements". If you open the search, your browser stores the search index under keys that start with "content_". The search runs in your browser, and your search terms are not sent to our server. The entries stay stored until you delete them in the settings of your browser.',
  ],
}
