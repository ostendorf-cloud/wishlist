<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { GovueLegalPage, useLanguage } from '@ostendorf-cloud/govue'

// The privacy text of this site. It states what the code does today and
// nothing else: the access log of the server (internal/webapp/webapp.go,
// middleware.AccessLog with the client address, no user agent), the two
// storage of govue (useTheme in local storage, the language layer in the
// cookie govue-language, chosen in web/src/i18n/index.ts), no
// resource from another host, the page view counting of govue's analytics
// package (internal/webapp, see AGENTS.md "Page view counting"), worded as
// ostendorf.tech words it, plus the operator's facts the code cannot show
// (own hardware in Germany, 30 days of logs, 14 months of Umami data, the
// legal bases), and the owner account: login, Argon2id hash,
// TOTP secret and counter in owner_credentials (migration 0002,
// internal/store/account.go), the deletion of unconfirmed registrations after
// 24 hours at the next registration, the cookie __Host-session and its
// lifetimes (govue session defaults, internal/auth), the CSRF token held in
// memory by web/src/api/auth.ts, and the rate limiters of internal/auth and
// internal/webapp, and the guest cookie __Host-guest of internal/guest
// (identity.go: random key, 365 days, renewed on each visit, only its SHA-256
// value reaches the store), what a guest stores through it: a reservation
// (key hash, wish, quantity, time), a pledge to a group gift (key hash, wish,
// amount in cents, optional name, time, shown to the other guests, never to the
// owner) and a comment (text, optional author name,
// time, key hash, visibility owner), both on delete cascade of the wish
// (internal/guest/actions.go, internal/store/guest.go). The owner reads the
// comments of a wish and answers one (internal/webapp/owner/comments.go): the
// answer is a comment row of the owner with reply_to naming the guest's comment
// (migration 0004, delete cascade), and the guest side shows it only to the
// guest whose key hash is on that comment. The owner never gets the key hash.
// The guest delivery of an uploaded wish picture (internal/guest/picture.go: no
// cookie, no write) is part of the guest side too. The sign in through an
// identity provider (internal/auth/oidc.go,
// internal/auth/AGENTS.md): the cookie __Host-login (govue session.Codec, 10
// minutes), the table owner_identities (issuer, subject, migration 0003), the
// scopes of govue's oidc.DefaultScopes, the provider's username or email and
// the ID token in the memory of the session, and the rule that an unknown
// identity creates an owner only while registration is open. The provider is
// not named: it is the operator's choice, and its own privacy statement is the
// operator's to link (open question in the pull request of issue 23).
// Change a number here when its constant changes.
// Sections that must grow with later issues are listed in the pull request,
// never in this text. Both languages say the same.
const { locale } = useLanguage()
</script>

<template>
  <GovueLegalPage page="privacy" back-href="/" :skip-link="false">
    <div v-if="locale === 'de'" class="flex flex-col gap-4 text-text" lang="de">
      <h2 class="text-xl font-semibold">Verantwortlicher</h2>
      <p>
        Simon Ostendorf<br />
        Frankenstr. 8<br />
        52070 Aachen<br />
        E-Mail:
        <a class="text-accent-text hover:underline" href="mailto:info@my-wishes.de"
          >info@my-wishes.de</a
        >
      </p>

      <h2 class="text-xl font-semibold">Aufruf dieser Website</h2>
      <p>
        Bei jedem Aufruf schreibt der Server eine Zeile in sein Protokoll. Sie enthält den
        Zeitpunkt, die HTTP-Methode, das Muster der angefragten Route (nicht die vollständige
        Adresse mit ihren Parametern), den Statuscode, die Größe und die Dauer der Antwort sowie die
        IP-Adresse des Besuchers (hinter einem vertrauenswürdigen Proxy aus dessen
        Weiterleitungsangabe) sowie eine zufällig erzeugte Kennung der Anfrage. Den User-Agent Ihres
        Browsers protokolliert der Server nicht.
      </p>
      <p>
        Diese Protokolle (das Anwendungsprotokoll und das Protokoll des vorgeschalteten Ingress)
        werden nach 30 Tagen gelöscht. Die Verarbeitung erfolgt auf Grundlage von Art. 6 Abs. 1 lit.
        f DSGVO. Wir haben ein berechtigtes Interesse am sicheren und stabilen Betrieb dieser
        Website.
      </p>
      <p>
        Für Anfragen an die Programmierschnittstelle unter /api begrenzt der Server die Anzahl der
        Anfragen je Adresse. Dazu hält er die Adressen der Verbindungen, bis zu 100000 gleichzeitig,
        nur im Arbeitsspeicher.
      </p>
      <p>
        Wenn Sie /imprint oder /privacy aufrufen, leitet der Server Sie auf die deutsche oder die
        englische Seite weiter. Dafür liest er die Kopfzeile Accept-Language Ihres Browsers und,
        falls vorhanden, ein Cookie mit dem Namen govue-language. Dieses Cookie entsteht nur, wenn
        Sie selbst die Sprache umschalten (siehe „Speicher in Ihrem Browser“). Der Server speichert
        dabei nichts.
      </p>

      <h2 class="text-xl font-semibold">Hosting</h2>
      <p>
        Diese Website wird auf eigener Hardware in Deutschland betrieben, im Haus des Betreibers.
        Einen Hosting-Anbieter setzen wir nicht ein, und für das Hosting gibt es keinen
        Auftragsverarbeiter.
      </p>

      <h2 id="umami" class="text-xl font-semibold">Besucherstatistik mit Umami</h2>
      <p>
        Wir zählen die Aufrufe von Seiten auf dem Server mit der Open-Source-Software Umami. Wir
        betreiben Umami selbst auf eigener Hardware in Deutschland. Zweck ist die anonyme Messung
        von Reichweite und Stabilität dieser Website. Umami läuft nicht in Ihrem Browser: Es wird
        kein Skript in der Seite geladen, kein Cookie gesetzt und nichts auf Ihrem Endgerät
        gespeichert oder ausgelesen. Stattdessen meldet unser Webserver jeden Aufruf einer Seite an
        Umami, mit den Angaben, die Ihr Browser beim Aufruf ohnehin an uns übermittelt:
      </p>
      <ul class="list-disc pl-6">
        <li>
          aufgerufene Seite als Routenmuster der Website, nicht als angefragter Pfad und ohne
          angehängte Parameter (ohne Seitentitel); Kennungen aus der Adresse werden nicht gemeldet
        </li>
        <li>
          Herkunft der Referrer URL (Protokoll, Domain und gegebenenfalls Port, ohne Pfad und
          Parameter), sofern Sie von einer anderen Website kommen und Ihr Browser sie übermittelt
        </li>
        <li>bevorzugte Sprache Ihres Browsers</li>
        <li>Browsertyp und Browserversion sowie verwendetes Betriebssystem (User-Agent)</li>
        <li>
          IP-Adresse, gekürzt auf das Netz /24 (IPv4) bzw. /48 (IPv6); die vollständige IP-Adresse
          erhält Umami nicht
        </li>
      </ul>
      <p>
        Aus der gekürzten IP-Adresse ermittelt Umami Land, Region und Stadt. Aus gekürzter
        IP-Adresse, User-Agent, einem geheimen Schlüssel und dem laufenden Monat bildet Umami eine
        pseudonyme Kennung, um die Seitenaufrufe eines Besuchs zusammenzufassen; die Kennung
        wechselt deshalb jeden Monat. Die IP-Adresse und den vollständigen User-Agent speichert
        Umami nicht, sondern nur die daraus abgeleiteten Angaben (Land, Region, Stadt, Browser,
        Betriebssystem) zusammen mit der pseudonymen Kennung. Eine Zusammenführung mit anderen Daten
        oder eine Identifizierung einzelner Besucher findet nicht statt.
      </p>
      <p>
        Nicht erfasst werden Aufrufe, bei denen Ihr Browser das Signal „Do Not Track“ (DNT) oder
        „Global Privacy Control“ (GPC) sendet, sowie Aufrufe, die Ihr Browser nur vorab lädt. Die
        Programmierschnittstelle unter /api und Dateien wie Skripte und Bilder werden nicht gezählt.
      </p>
      <p>Die Statistikdaten werden nach 14 Monaten automatisch gelöscht.</p>
      <p>
        Die Verarbeitung erfolgt auf Grundlage von Art. 6 Abs. 1 lit. f DSGVO. Wir haben ein
        berechtigtes Interesse an der anonymen Messung von Reichweite und Stabilität unserer
        Website. Sie können der Verarbeitung jederzeit widersprechen, indem Sie in Ihrem Browser „Do
        Not Track“ oder „Global Privacy Control“ aktivieren, oder indem Sie uns kontaktieren.
      </p>

      <h2 class="text-xl font-semibold">Speicher in Ihrem Browser</h2>
      <p>
        Diese Website lädt keine Inhalte von anderen Websites nach. Sie setzt höchstens vier
        Cookies: govue-language, nur wenn Sie die Sprache umschalten, __Host-session, nur wenn Sie
        sich anmelden, __Host-login, nur kurzzeitig während einer Anmeldung über einen externen
        Identitätsanbieter, und __Host-guest, nur wenn Sie den Link zu einer geteilten Liste öffnen
        (siehe unten).
      </p>
      <p>
        Das Cookie govue-language enthält nur den Code der gewählten Sprache (de oder en). Es dient
        allein dazu, Ihre Wahl beim nächsten Besuch zu erhalten. Es ist für Skripte der Seite
        lesbar, gilt nur für diese Domain, hat SameSite Lax, wird über HTTPS nur mit dem Attribut
        Secure gesetzt und läuft nach einem Jahr ab. Ihr Browser sendet es mit jeder Anfrage an
        diese Website. Der Server wertet es nur aus, wenn Sie /imprint oder /privacy aufrufen, damit
        die Weiterleitung in Ihrer Sprache erfolgt. Die Seite selbst wählt ihre Sprache in der
        Reihenfolge Ihrer Auswahl, der Sprache Ihres Browsers und Deutsch.
      </p>
      <p>
        Wenn Sie den Farbmodus umschalten, speichert die Seite diese Auswahl im lokalen Speicher
        Ihres Browsers, damit sie beim nächsten Besuch erhalten bleibt. Der Server liest diesen
        Eintrag nicht.
      </p>

      <h2 class="text-xl font-semibold">Konto und Anmeldung</h2>
      <p>
        Wer Listen verwalten möchte, kann ein Konto als Besitzerin oder Besitzer anlegen, solange
        die Registrierung geöffnet ist. Sie kann geschlossen sein. Als Anmeldename fragt das
        Formular nach Ihrer E-Mail-Adresse. Der Server prüft das Format nicht. Das Konto ist durch
        ein Passwort und durch einen Code aus einer Authenticator-App (TOTP) gesichert. Ohne Konto
        ist keine Anmeldung möglich.
      </p>
      <p>
        Die Daten Ihres Kontos verarbeiten wir auf Grundlage von Art. 6 Abs. 1 lit. b DSGVO, zur
        Erfüllung des Vertrags über das Konto, das Sie angefordert haben.
      </p>
      <p>
        Der Server speichert in der Datenbank: den Anmeldenamen so, wie Sie ihn eingeben, und ein
        zweites Mal in Kleinbuchstaben, damit eine Adresse nicht zwei Konten ergibt, das Passwort
        nur als Argon2id-Hash und nie im Klartext, das TOTP-Geheimnis, einen Zähler des zuletzt
        verwendeten Codes, der die erneute Verwendung eines Codes verhindert, und den Zeitpunkt der
        Anlage. Dazu kommen eine interne Nummer des Kontos, eine zufällige Kennung und eine
        Markierung, mit der ein Konto gesperrt werden kann. Die Markierung setzt derzeit nichts. Das
        TOTP-Geheimnis liegt in der Datenbank unverschlüsselt.
      </p>
      <p>
        Eine Registrierung gilt erst mit dem ersten gültigen Code als bestätigt. Bei der nächsten
        Registrierung löscht der Server automatisch Konten, die nie bestätigt wurden, älter als 24
        Stunden sind und zu denen keine Liste gehört. Bis dahin kann ein solches Konto länger als 24
        Stunden bestehen.
      </p>
      <p>
        Wenn Sie sich anmelden oder Ihre Registrierung bestätigen, setzt der Server das Cookie
        __Host-session. Es ist technisch notwendig, damit Sie angemeldet bleiben. Es enthält nur
        eine Kennung, ist für Skripte der Seite nicht lesbar (HttpOnly), wird nur über HTTPS
        gesendet (Secure), gilt nur für diese Domain und hat SameSite Lax. Es hat kein Ablaufdatum
        und Ihr Browser löscht es beim Schließen. Der Server beendet die Sitzung nach 2 Stunden ohne
        Nutzung, spätestens nach 12 Stunden. Die Sitzung mit der Kennung, der Kontonummer und dem
        Anmeldenamen liegt nur im Arbeitsspeicher des Servers. Beim Abmelden entfernt der Server sie
        und das Cookie. Ein Neustart des Servers beendet alle Sitzungen.
      </p>
      <p>
        Die Seite hält ein CSRF-Token, das der Server für Ihre Sitzung erzeugt, nur im
        Arbeitsspeicher. Es wird nicht im Browser gespeichert.
      </p>
      <p>
        Wenn der Betreiber einen externen Identitätsanbieter (OpenID Connect) eingerichtet hat,
        bietet die Anmeldeseite zusätzlich die Anmeldung über diesen Anbieter an. Dann leitet Ihr
        Browser Sie zur Anmeldung auf die Seite des Anbieters weiter. Dort geben Sie Ihre Daten beim
        Anbieter ein, nicht bei uns. Der Server ruft den Anbieter außerdem selbst ab, um die
        Anmeldung zu prüfen. Er fordert dabei die Angaben openid, profile und email an. Welche Daten
        der Anbieter verarbeitet, regelt dessen eigene Datenschutzerklärung.
      </p>
      <p>
        Für diese Anmeldung setzt der Server beim Start das Cookie __Host-login. Es ist technisch
        notwendig, enthält einen signierten Zustand der Anmeldung (Prüfwerte gegen Fälschung und
        Wiederholung), ist für Skripte der Seite nicht lesbar (HttpOnly), wird nur über HTTPS
        gesendet (Secure), gilt nur für diese Domain und hat SameSite Lax. Es hat kein Ablaufdatum,
        der Server akzeptiert es höchstens 10 Minuten und entfernt es, sobald der Anbieter Sie
        zurückleitet. Danach setzt der Server das Cookie __Host-session wie oben beschrieben.
      </p>
      <p>
        Meldet sich eine Identität erstmals an, legt der Server nur dann ein Konto für sie an, wenn
        die Registrierung geöffnet ist. Ist sie geschlossen, wird die Anmeldung abgelehnt und nichts
        gespeichert. Für ein solches Konto speichert der Server in der Datenbank den Aussteller
        (Issuer) des Anbieters, die Kennung Ihrer Identität beim Anbieter (Subject) und den
        Zeitpunkt der Verknüpfung, zusammen mit einer internen Kontonummer, einer zufälligen Kennung
        und einem Benutzernamen der Form owner-Nummer. Ihre E-Mail-Adresse und Ihren Namen vom
        Anbieter speichert der Server nicht in der Datenbank. Die Zuordnung erfolgt allein über
        Aussteller und Subject, nie über die E-Mail-Adresse. Die Daten verarbeiten wir auf Grundlage
        von Art. 6 Abs. 1 lit. b DSGVO. Sie werden mit dem Konto gelöscht.
      </p>
      <p>
        Die Sitzung im Arbeitsspeicher des Servers enthält bei dieser Anmeldung zusätzlich den
        Benutzernamen oder, falls er fehlt, die E-Mail-Adresse, die der Anbieter übermittelt, und
        das ID-Token des Anbieters. Das ID-Token dient allein dazu, dem Anbieter beim Abmelden
        mitzuteilen, welche Anmeldung endet. Es gelangt nur beim Abmelden in Ihren Browser, und zwar
        als Teil der Abmelde-Adresse des Anbieters (Parameter id_token_hint). Ihr Browser sendet es
        an die Abmeldeseite des Anbieters, soweit dieser eine hat, und wir speichern es dort nicht.
        Beim Abmelden entfernt der Server die Sitzung. Die Abmeldung beim Anbieter selbst liegt in
        dessen Verantwortung.
      </p>
      <p>
        Für die Routen zum Registrieren, Bestätigen und Anmelden begrenzt der Server die Versuche
        mehrfach: je Adresse (5 pro Minute), je Anmeldename und Adresse (10 in 15 Minuten) und je
        Anmeldename allein (100 pro Stunde). Er hält dafür die Adressen der Verbindungen und die
        Anmeldenamen, diese nur als SHA-256-Wert, bis zu 100000 Einträge je Zähler, nur im
        Arbeitsspeicher. Ein Eintrag wird bei der nächsten Anfrage entfernt, nachdem sein Zähler
        wieder voll aufgefüllt ist (nach etwa einer Minute, 15 Minuten oder einer Stunde, je nach
        Zähler), oder bei einem Neustart des Servers. Der Server räumt nicht von sich aus auf,
        sondern nur, wenn eine Anfrage eintrifft.
      </p>
      <p>
        Wer kein Konto hat, gibt auf dieser Website keine Inhalte ein, und es werden keine von ihm
        gespeichert.
      </p>

      <h2 class="text-xl font-semibold">Inhalte Ihres Kontos</h2>
      <p>
        Mit einem Konto können Sie Listen und Wünsche anlegen. Der Server speichert sie in der
        Datenbank, bis Sie sie löschen. Zu einer Liste gehören: Titel, Anlass, Datum des
        Ereignisses, Begrüßungstext, die Markierung, ob sie archiviert ist, sowie der Zeitpunkt der
        Anlage und der letzten Änderung. Zu einem Wunsch gehören: Titel, Beschreibung,
        Internetadresse, Adresse eines Bildes, Geschäft, Preis mit Währung, Priorität, Anzahl, die
        Markierung, ob es ein gemeinsames Geschenk ist, die Reihenfolge in der Liste, die
        Markierung, ob er archiviert ist, sowie der Zeitpunkt der Anlage und der letzten Änderung.
        Diese Angaben tragen Sie selbst ein oder übernehmen sie aus dem Import eines Produktlinks,
        den Sie selbst auslösen (siehe unten).
      </p>
      <p>
        Wenn Sie im Wunschformular einen Produktlink importieren, ruft der Server diesen Link ab,
        und nur diesen. Leitet das Geschäft auf eine andere Adresse weiter, folgt der Server bis zu
        drei solcher Weiterleitungen. Bei dem Abruf sendet der Server weder Cookies noch Daten Ihres
        Kontos. Das Geschäft sieht die Adresse des Servers, nicht Ihre. Aus der abgerufenen Seite
        entnimmt der Server Titel, Beschreibung, Name des Geschäfts, Preis mit Währung und die
        Adresse eines Bildes. Das Formular übernimmt sie nur in Felder, die noch leer sind. Die
        Bildadresse zeigt es nicht an, es speichert sie mit dem Wunsch. Gespeichert wird erst, wenn
        Sie den Wunsch speichern. Die abgerufene Seite selbst speichert der Server nicht. Das Bild
        selbst ruft der Server weder ab noch speichert er es, er speichert nur dessen Adresse.
      </p>
      <p>
        Ist das Hochladen von Bildern eingerichtet, können Sie zu einem Wunsch ein Bild von Ihrem
        Gerät hochladen (PNG, JPEG, GIF oder WebP, höchstens 5 MiB). Der Server prüft die Bytes,
        speichert das Bild in einem Objektspeicher und liefert es über diese Website aus, an Sie und
        an die Gäste einer geteilten Liste, zu der der Wunsch gehört (siehe unten). Der Dateiname
        wird nicht gespeichert. Das Bild bleibt unverändert, Angaben im Bild selbst, etwa
        Aufnahmeort oder Kameradaten, bleiben also erhalten. Die Adresse eines Bildes aus einem
        früheren Import wird beim Hochladen entfernt. Das Bild bleibt, bis Sie es ersetzen oder
        entfernen oder den Wunsch oder die Liste löschen.
      </p>
      <p>
        Scheitert der Abruf, schreibt der Server eine Zeile in sein Protokoll mit dem Namen des
        Rechners aus dem Link (der Host) und einem groben Grund, zum Beispiel Zeitüberschreitung
        oder Adresse nicht erreichbar. Pfad, Parameter und Inhalt der Seite stehen nicht darin. Für
        diese Abrufe zählt der Server außerdem je Konto die Anfragen (höchstens 10 pro Minute). Er
        hält dafür die Kontonummer, bis zu 10000 Einträge, nur im Arbeitsspeicher. Ein Neustart des
        Servers setzt die Zähler zurück.
      </p>
      <p>
        Die Zeile Ihres Kontos in der Datenbank enthält außerdem einen Benutzernamen der Form
        owner-Nummer, der ohne Ihre Anmeldedaten vergeben wird, und den Zeitpunkt der letzten
        Nutzung. Die Sitzung im Arbeitsspeicher enthält zusätzlich den Zeitpunkt ihrer Ausstellung,
        der letzten Nutzung und ihres Ablaufs.
      </p>
      <p>
        Zu einer Liste kann die Besitzerin oder der Besitzer einen Link zum Teilen erzeugen. Der
        Link enthält eine zufällige Kennung. Die Besitzerin oder der Besitzer kann ihn jederzeit
        widerrufen und eine neue Kennung erzeugen, wodurch die alte ungültig wird.
      </p>

      <h2 class="text-xl font-semibold">Geteilte Listen als Gast</h2>
      <p>
        Wer den Link zu einer geteilten Liste öffnet, braucht kein Konto und gibt nichts ein. Der
        Server zeigt die Liste mit ihren Wünschen: Titel, Anlass, Datum, Begrüßungstext, den Namen
        der Besitzerin oder des Besitzers und die Angaben zu den Wünschen. Eine Anmeldung ist dafür
        nicht nötig, und eine angemeldete Sitzung wird auf dieser Seite nur gelesen, um der
        Besitzerin oder dem Besitzer einer Liste diese Liste unter dem eigenen Link nicht zu zeigen.
      </p>
      <p>
        Hat die Besitzerin oder der Besitzer zu einem Wunsch ein Bild hochgeladen, liefert der
        Server dieses Bild an jeden aus, der den Link der Liste kennt. Der Abruf eines Bildes setzt
        kein Cookie und schreibt nichts in die Datenbank.
      </p>
      <p>
        Damit der Server Sie bei einem späteren Besuch wiedererkennt, setzt er beim Öffnen einer
        gültigen Liste das Cookie __Host-guest. Es enthält nur einen zufällig erzeugten Schlüssel
        und keine Angabe zu Ihrer Person. Es ist für Skripte der Seite nicht lesbar (HttpOnly), wird
        nur über HTTPS gesendet (Secure), gilt nur für diese Domain und hat SameSite Lax. Sein Pfad
        ist /, deshalb gilt ein Schlüssel für alle geteilten Listen, die Sie mit diesem Browser
        öffnen. Es läuft nach 365 Tagen ab, und jeder erfolgreiche Besuch verlängert es. Ein Link,
        der nichts öffnet, setzt kein Cookie. Den Schlüssel gibt der Server nur als SHA-256-Wert an
        die Datenbank weiter. Sie können das Cookie jederzeit in Ihrem Browser löschen, dann sieht
        Sie der Server beim nächsten Besuch als neuen Gast und Sie können frühere Reservierungen und
        Kommentare mit diesem Browser nicht mehr zurücknehmen oder löschen.
      </p>
      <p>
        Wenn Sie einen Wunsch reservieren, speichert der Server in der Datenbank den SHA-256-Wert
        Ihres Schlüssels, den Wunsch, die Anzahl und den Zeitpunkt. Einen Namen verlangt die
        Reservierung nicht. Andere Gäste derselben Liste sehen nur, dass der Wunsch vergeben ist.
        Die Besitzerin oder der Besitzer der Liste erfährt nicht, dass reserviert wurde und von wem,
        und die Antworten für die Besitzerin oder den Besitzer enthalten keine Angabe dazu. Sie
        können Ihre Reservierung jederzeit wieder freigeben, dann wird die Zeile gelöscht.
      </p>
      <p>
        Wenn Sie sich an einem gemeinsamen Geschenk beteiligen, speichert der Server den
        SHA-256-Wert Ihres Schlüssels, den Wunsch, den Betrag in Cent, den Namen, den Sie freiwillig
        dazu angeben, und den Zeitpunkt. Andere Gäste derselben Liste sehen Betrag und Namen. Die
        Besitzerin oder der Besitzer der Liste erfährt weder, dass es Beteiligungen gibt, noch deren
        Beträge, Namen oder Summe. Solange die Liste offen ist, können Sie Ihre Beteiligung ändern.
        Sie können sie jederzeit zurücknehmen, auch wenn die Liste geschlossen ist. Erst die
        Rücknahme löscht die Zeile.
      </p>
      <p>
        Wenn Sie einen Kommentar zu einem Wunsch schreiben, speichert der Server den Text, den
        Namen, den Sie freiwillig dazu angeben, den Zeitpunkt, den Wunsch und den SHA-256-Wert Ihres
        Schlüssels. Andere Gäste derselben Liste sehen Text, Namen und Zeitpunkt. Die Besitzerin
        oder der Besitzer der Liste kann Ihren Kommentar lesen, mit dem Namen, den Sie angegeben
        haben, und dem Zeitpunkt, aber ohne den Schlüssel und ohne zu erfahren, ob Sie einen Wunsch
        reserviert haben. Die Besitzerin oder der Besitzer kann darauf antworten. Die Antwort wird
        mit Bezug auf Ihren Kommentar gespeichert und nur dem Gast angezeigt, der den Kommentar
        geschrieben hat, nicht den anderen Gästen. Das Formular weist vor dem Absenden darauf hin.
        Geben Sie keine Angaben ein, die Sie nicht teilen möchten. Sie können Ihren Kommentar mit
        diesem Browser jederzeit löschen, dann wird auch die Antwort darauf gelöscht.
        Reservierungen, Beteiligungen und Kommentare werden außerdem gelöscht, wenn die Besitzerin
        oder der Besitzer den Wunsch oder die Liste löscht.
      </p>
      <p>
        Die Verarbeitung erfolgt auf Grundlage von Art. 6 Abs. 1 lit. f DSGVO. Wir haben ein
        berechtigtes Interesse daran, Gäste einer geteilten Liste bei einem späteren Besuch
        wiederzuerkennen und ihnen zu ermöglichen, Wünsche abzustimmen und sich darüber
        auszutauschen. Ein Link, der unbekannt, widerrufen oder fehlerhaft ist, führt immer zur
        selben Antwort, ohne Hinweis auf den Grund.
      </p>

      <h2 class="text-xl font-semibold">Ihre Rechte</h2>
      <p>
        Sie haben das Recht auf Auskunft über Ihre personenbezogenen Daten, auf Berichtigung, auf
        Löschung, auf Einschränkung der Verarbeitung, auf Datenübertragbarkeit und auf Widerspruch
        gegen die Verarbeitung. Schreiben Sie dazu an die oben genannte E-Mail-Adresse. Außerdem
        haben Sie das Recht, sich bei einer Datenschutzaufsichtsbehörde zu beschweren, etwa in dem
        Mitgliedstaat Ihres gewöhnlichen Aufenthaltsorts, Ihres Arbeitsplatzes oder des Orts des
        mutmaßlichen Verstoßes.
      </p>
    </div>

    <div v-else class="flex flex-col gap-4 text-text" lang="en">
      <p class="text-text-muted">
        The German text is the legally binding one.
        <a class="text-accent-text hover:underline" href="/de/privacy">View the German version</a>
      </p>

      <h2 class="text-xl font-semibold">Controller</h2>
      <p>
        Simon Ostendorf<br />
        Frankenstr. 8<br />
        52070 Aachen, Germany<br />
        Email:
        <a class="text-accent-text hover:underline" href="mailto:info@my-wishes.de"
          >info@my-wishes.de</a
        >
      </p>

      <h2 class="text-xl font-semibold">Visiting this website</h2>
      <p>
        On every request the server writes one line to its log. It holds the time, the HTTP method,
        the pattern of the requested route (not the full address with its parameters), the status
        code, the size and the duration of the response, the IP address of the visitor (behind a
        trusted proxy, taken from the forwarding header of that proxy) and a randomly generated id
        of the request. The server does not log the user agent of your browser.
      </p>
      <p>
        These logs (the application log and the log of the ingress in front of it) are deleted after
        30 days. The processing is based on Art. 6(1)(f) GDPR. We have a legitimate interest in the
        secure and stable operation of this website.
      </p>
      <p>
        For requests to the programming interface under /api, the server limits the number of
        requests per address. For that it keeps the addresses of the connections, up to 100000 at a
        time, in memory only.
      </p>
      <p>
        When you open /imprint or /privacy, the server redirects you to the German or the English
        page. For that it reads the Accept-Language header of your browser and, if present, a cookie
        named govue-language. That cookie exists only when you switch the language yourself (see
        "Storage in your browser"). The server stores nothing in doing so.
      </p>

      <h2 class="text-xl font-semibold">Hosting</h2>
      <p>
        This website is operated on our own hardware in Germany, at the operator's home. We use no
        hosting provider, and there is no processor for hosting.
      </p>

      <h2 id="umami" class="text-xl font-semibold">Visitor statistics with Umami</h2>
      <p>
        We count page views on the server with the open-source software Umami. We operate Umami
        ourselves on our own hardware in Germany. The purpose is the anonymous measurement of the
        reach and stability of this website. Umami does not run in your browser: no script is loaded
        in the page, no cookie is set, and nothing is stored on or read from your device. Instead,
        our web server reports every page request to Umami, using the information your browser
        transmits to us in any case when making the request:
      </p>
      <ul class="list-disc pl-6">
        <li>
          the page requested, as the website's route pattern rather than the requested path and
          without any attached parameters (without the page title); identifiers in the address are
          not reported
        </li>
        <li>
          the origin of the referrer URL (protocol, domain and, where present, port, without path
          and parameters), where you come from another website and your browser transmits it
        </li>
        <li>your browser's preferred language</li>
        <li>browser type and version, and operating system used (user agent)</li>
        <li>
          IP address, shortened to the /24 network (IPv4) or the /48 network (IPv6); Umami does not
          receive the full IP address
        </li>
      </ul>
      <p>
        Umami derives the country, region and city from the shortened IP address. From the shortened
        IP address, the user agent, a secret key and the current month, Umami forms a pseudonymous
        identifier to group together the page views of one visit; the identifier therefore changes
        every month. Umami does not store the IP address or the full user agent, only the
        information derived from them (country, region, city, browser, operating system) together
        with the pseudonymous identifier. No merging with other data, and no identification of
        individual visitors, takes place.
      </p>
      <p>
        Requests where your browser sends the "Do Not Track" (DNT) or "Global Privacy Control" (GPC)
        signal are not recorded, nor are requests your browser merely preloads. The programming
        interface under /api and files such as scripts and images are not counted.
      </p>
      <p>The statistics data is automatically deleted after 14 months.</p>
      <p>
        This processing is based on Art. 6(1)(f) GDPR. We have a legitimate interest in the
        anonymous measurement of the reach and stability of our website. You can object to this
        processing at any time by activating "Do Not Track" or "Global Privacy Control" in your
        browser, or by contacting us.
      </p>

      <h2 class="text-xl font-semibold">Storage in your browser</h2>
      <p>
        This website loads no content from other websites. It sets at most four cookies:
        govue-language, only when you switch the language, __Host-session, only when you sign in,
        __Host-login, only briefly during a sign in through an external identity provider, and
        __Host-guest, only when you open the link to a shared list (see below).
      </p>
      <p>
        The cookie govue-language holds only the code of the chosen language (de or en). Its sole
        purpose is to keep your choice for your next visit. Scripts of the page can read it, it
        applies to this domain only, it has SameSite Lax, it is set with the Secure attribute over
        HTTPS, and it expires after one year. Your browser sends it with every request to this
        website. The server evaluates it only when you open /imprint or /privacy, so that the
        redirect goes to your language. The page itself picks its language in the order of your
        choice, your browser's language and German.
      </p>
      <p>
        When you switch the color mode, the page keeps that choice in the local storage of your
        browser, so it is still there on your next visit. The server does not read this entry.
      </p>

      <h2 class="text-xl font-semibold">Account and sign in</h2>
      <p>
        Anyone who wants to manage lists can create an owner account while registration is open.
        Registration can be closed. As the login, the form asks for your email address. The server
        does not check the format. The account is secured by a password and by a code from an
        authenticator app (TOTP). Without an account, signing in is not possible.
      </p>
      <p>
        We process the data of your account on the basis of Art. 6(1)(b) GDPR, to perform the
        contract for the account you asked for.
      </p>
      <p>
        The server stores in the database: the login as you enter it and a second time in lower
        case, so that one address cannot become two accounts, the password only as an Argon2id hash
        and never in plain text, the TOTP secret, a counter of the code used last, which prevents a
        code from being used again, and the time of creation. It also stores an internal number of
        the account, a random identifier and a flag that can block an account. Nothing sets that
        flag at the moment. The TOTP secret is stored unencrypted in the database.
      </p>
      <p>
        A registration counts as confirmed with the first valid code. At the next registration, the
        server automatically deletes accounts that were never confirmed, are older than 24 hours and
        have no list. Until then, such an account can exist for longer than 24 hours.
      </p>
      <p>
        When you sign in or confirm your registration, the server sets the cookie __Host-session. It
        is strictly necessary to keep you signed in. It holds only an identifier, cannot be read by
        scripts of the page (HttpOnly), is sent over HTTPS only (Secure), applies to this domain
        only and has SameSite Lax. It has no expiry date and your browser deletes it when it closes.
        The server ends the session after 2 hours without use and after 12 hours at the latest. The
        session with the identifier, the account number and the login is held in the memory of the
        server only. At sign out the server removes it and the cookie. A restart of the server ends
        all sessions.
      </p>
      <p>
        The page holds a CSRF token that the server creates for your session in memory only. It is
        not stored in the browser.
      </p>
      <p>
        If the operator has set up an external identity provider (OpenID Connect), the sign in page
        also offers signing in through that provider. Your browser then sends you to the page of the
        provider, where you enter your details with the provider, not with us. The server also
        contacts the provider itself to check the sign in. It asks for the scopes openid, profile
        and email. The provider's own privacy statement governs what the provider processes.
      </p>
      <p>
        For this sign in, the server sets the cookie __Host-login when it starts. It is strictly
        necessary, holds a signed state of the sign in (check values against forgery and replay),
        cannot be read by scripts of the page (HttpOnly), is sent over HTTPS only (Secure), applies
        to this domain only and has SameSite Lax. It has no expiry date, the server accepts it for
        10 minutes at most and removes it as soon as the provider sends you back. After that, the
        server sets the cookie __Host-session as described above.
      </p>
      <p>
        When an identity signs in for the first time, the server creates an account for it only if
        registration is open. If it is closed, the sign in is refused and nothing is stored. For
        such an account the server stores in the database the issuer of the provider, the identifier
        of your identity at the provider (subject) and the time of the link, together with an
        internal account number, a random identifier and a username of the form owner-number. The
        server does not store your email address or your name from the provider in the database. An
        identity is matched by issuer and subject only, never by email address. We process this data
        on the basis of Art. 6(1)(b) GDPR. It is deleted with the account.
      </p>
      <p>
        For this sign in, the session in the memory of the server also holds the username or, if
        missing, the email address that the provider sends, and the ID token of the provider. The ID
        token serves only to tell the provider at sign out which sign in ends. It reaches your
        browser only at sign out, as part of the sign out address of the provider (the parameter
        id_token_hint). Your browser sends it to the sign out page of the provider, where the
        provider has one, and we do not store it there. At sign out the server removes the session.
        Signing out at the provider itself is the provider's responsibility.
      </p>
      <p>
        For the routes to register, confirm and sign in, the server limits attempts in several ways:
        per address (5 per minute), per login and address (10 per 15 minutes) and per login alone
        (100 per hour). For that it keeps the addresses of the connections and the logins, the
        latter only as a SHA-256 value, up to 100000 entries per counter, in memory only. An entry
        is removed at the next request after its counter has refilled completely (after about one
        minute, 15 minutes or one hour, depending on the counter), or at a restart of the server.
        The server does not tidy up on its own, only when a request arrives.
      </p>
      <p>
        Anyone without an account enters no content on this website, and none is stored from them.
      </p>

      <h2 class="text-xl font-semibold">Content of your account</h2>
      <p>
        With an account you can create lists and wishes. The server stores them in the database
        until you delete them. A list holds: title, occasion, date of the event, greeting, the flag
        whether it is archived, and the time of creation and of the last change. A wish holds:
        title, description, web address, address of a picture, shop, price with currency, priority,
        quantity, the flag whether it is a group gift, the order in the list, the flag whether it is
        archived, and the time of creation and of the last change. You enter these details yourself,
        or take them over from the import of a product link that you start yourself (see below).
      </p>
      <p>
        When you import a product link in the wish form, the server fetches that link, and only that
        link. If the shop redirects to another address, the server follows up to three such
        redirects. The server sends neither cookies nor data of your account with the request. The
        shop sees the address of the server, not yours. From the fetched page the server takes the
        title, description, name of the shop, price with currency and the address of a picture. The
        form takes them over only into fields that are still empty. It does not show the picture
        address, and it saves it with the wish. Nothing is saved until you save the wish. The server
        does not store the fetched page itself. It neither fetches nor stores the picture itself,
        only its address.
      </p>
      <p>
        If picture upload is set up, you can upload a picture from your device for a wish (PNG,
        JPEG, GIF or WebP, 5 MiB at most). The server checks the bytes, stores the picture in an
        object store and delivers it through this website, to you and to the guests of a shared list
        that holds the wish (see below). The file name is not stored. The picture is kept unchanged,
        so details inside it, such as the place or the camera data, stay. The address of a picture
        from an earlier import is removed when you upload. The picture stays until you replace or
        remove it or delete the wish or the list.
      </p>
      <p>
        If the fetch fails, the server writes one line to its log with the host name from the link
        (the host) and a coarse reason, for example a timeout or an unreachable address. The path,
        the parameters and the content of the page are not in it. For these fetches the server also
        counts the requests per account (at most 10 per minute). For that it keeps the account
        number, up to 10000 entries, in memory only. A restart of the server resets the counters.
      </p>
      <p>
        The row of your account in the database also holds a username of the form owner-number,
        which is assigned without your sign in details, and the time of the last use. The session in
        memory also holds the time it was issued, the time of last use and the time it expires.
      </p>
      <p>
        The owner can create a link to share a list. The link holds a random identifier. The owner
        can revoke it at any time, and can create a new identifier, which makes the old one invalid.
      </p>

      <h2 class="text-xl font-semibold">Shared lists as a guest</h2>
      <p>
        Anyone who opens the link to a shared list needs no account and enters nothing. The server
        shows the list with its wishes: title, occasion, date, greeting, the name of the owner and
        the details of the wishes. No sign in is needed for it, and a signed in session is read on
        that page only to keep the owner of a list from seeing that list under their own link.
      </p>
      <p>
        If the owner has uploaded a picture for a wish, the server delivers that picture to anyone
        who knows the link of the list. Fetching a picture sets no cookie and writes nothing to the
        database.
      </p>
      <p>
        So that the server can recognise you on a later visit, it sets the cookie __Host-guest when
        you open a valid list. It holds only a randomly generated key and no detail about you. It
        cannot be read by scripts of the page (HttpOnly), is sent over HTTPS only (Secure), applies
        to this domain only and has SameSite Lax. Its path is /, so one key covers all shared lists
        you open with this browser. It expires after 365 days, and every successful visit extends
        it. A link that opens nothing sets no cookie. The server passes the key on to the database
        only as a SHA-256 value. You can delete the cookie in your browser at any time. The server
        then sees you as a new guest on your next visit, and you can no longer release earlier
        reservations or delete earlier comments with this browser.
      </p>
      <p>
        When you reserve a wish, the server stores in the database the SHA-256 value of your key,
        the wish, the quantity and the time. The reservation asks for no name. Other guests of the
        same list see only that the wish is taken. The owner of the list does not learn that a
        reservation exists or who made it, and the answers sent to the owner hold no detail about
        it. You can release your reservation at any time, and the row is then deleted.
      </p>
      <p>
        When you chip in for a group gift, the server stores the SHA-256 value of your key, the
        wish, the amount in cents, the name you may add voluntarily and the time. Other guests of
        the same list see the amount and the name. The owner of the list does not learn that pledges
        exist, nor their amounts, names or sum. You can change your pledge while the list is open.
        You can withdraw it at any time, also when the list is closed. Only the withdrawal deletes
        the row.
      </p>
      <p>
        When you write a comment on a wish, the server stores the text, the name you may add
        voluntarily, the time, the wish and the SHA-256 value of your key. Other guests of the same
        list see the text, the name and the time. The owner of the list can read your comment, with
        the name you gave and the time, but without your key and without learning whether you
        reserved a wish. The owner can answer it. The answer is stored with a reference to your
        comment and shown only to the guest who wrote the comment, not to the other guests. The form
        points this out before you send. Do not enter anything you do not want to share. You can
        delete your comment with this browser at any time, and the answer to it is deleted with it.
        Reservations, pledges and comments are also deleted when the owner deletes the wish or the
        list.
      </p>
      <p>
        This processing is based on Art. 6(1)(f) GDPR. We have a legitimate interest in recognising
        guests of a shared list on a later visit and in letting them coordinate on wishes and talk
        about them. A link that is unknown, revoked or malformed always leads to the same answer,
        with no hint of the reason.
      </p>

      <h2 class="text-xl font-semibold">Your rights</h2>
      <p>
        You have the right of access to your personal data, to rectification, to erasure, to
        restriction of processing, to data portability and to object to processing. Write to the
        email address above to use them. You also have the right to lodge a complaint with a data
        protection supervisory authority, for example in the member state of your habitual
        residence, your place of work or the place of the alleged infringement.
      </p>
    </div>
  </GovueLegalPage>
</template>
