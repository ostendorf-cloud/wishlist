<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import OperatorAddress from './OperatorAddress.vue'
import OperatorContact from './OperatorContact.vue'
import OperatorUnavailable from './OperatorUnavailable.vue'
import OperatorLine from './OperatorLine.vue'
import { STORAGE, useOperator } from './operator'

// Read once when the page is set up. The prerender gets the tokens of operator.Fill.
const { operator } = useOperator()
</script>

<template>
  <div class="flex flex-col gap-6 text-text">
    <p class="text-text-muted">Rechtlich verbindlich ist die deutsche Fassung.</p>

    <p class="text-text-muted">
      Kurz vorab: Diese Website setzt Cookies nur, wenn Sie die Sprache wechseln, sich anmelden oder
      den Link zu einer geteilten Liste öffnen (siehe Abschnitt „Cookies“), und zeigt kein
      Cookie-Banner. Wenn Sie die Farbdarstellung umstellen, speichert Ihr Browser diese Wahl in
      seinem lokalen Speicher auf Ihrem Gerät. Ihr Browser lädt keine Dienste von Drittanbietern und
      alle Inhalte ausschließlich von unserem eigenen Server. Wir setzen keine Werbedienste ein.
      Seitenaufrufe zählt unser Server mit unserem eigenen Umami, das wir auf eigener Hardware in
      Deutschland betreiben, ohne Skript in Ihrem Browser (siehe „Besucherstatistik mit Umami“).
    </p>

    <section class="flex flex-col gap-4">
      <h2 class="text-xl font-semibold text-text">1. Datenschutz auf einen Blick</h2>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Allgemeine Hinweise</h3>
        <p>
          Die folgenden Hinweise geben einen einfachen Überblick darüber, was mit Ihren
          personenbezogenen Daten passiert, wenn Sie diese Website besuchen. Personenbezogene Daten
          sind alle Daten, mit denen Sie persönlich identifiziert werden können. Ausführliche
          Informationen zum Thema Datenschutz entnehmen Sie unserer unter diesem Text aufgeführten
          Datenschutzerklärung.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Datenerfassung auf dieser Website</h3>

        <h4 class="font-semibold text-text">
          Wer ist verantwortlich für die Datenerfassung auf dieser Website?
        </h4>
        <p>
          Die Datenverarbeitung auf dieser Website erfolgt durch den Websitebetreiber. Dessen
          Kontaktdaten können Sie dem Abschnitt „Hinweis zur verantwortlichen Stelle“ in dieser
          Datenschutzerklärung entnehmen.
        </p>

        <h4 class="font-semibold text-text">Wie erfassen wir Ihre Daten?</h4>
        <p>
          Ihre Daten werden zum einen dadurch erhoben, dass Sie uns diese mitteilen. Hierbei kann es
          sich z. B. um Daten handeln, die Sie bei der Anmeldung, in Ihren Listen und Wünschen oder
          als Gast in einer geteilten Liste eingeben, oder um Daten, die Sie uns per E-Mail senden.
        </p>
        <p>
          Andere Daten werden automatisch beim Besuch der Website durch unsere IT-Systeme erfasst.
          Das sind vor allem technische Daten (z. B. Internetbrowser, Betriebssystem oder Uhrzeit
          des Seitenaufrufs). Die Erfassung dieser Daten erfolgt automatisch, sobald Sie diese
          Website betreten.
        </p>

        <h4 class="font-semibold text-text">Wofür nutzen wir Ihre Daten?</h4>
        <p>
          Ein Teil der Daten wird erhoben, um eine fehlerfreie Bereitstellung der Website zu
          gewährleisten. Die Daten Ihres Kontos und Ihrer Listen nutzen wir, um Ihnen die Verwaltung
          Ihrer Listen zu ermöglichen. Die Daten der Gäste einer geteilten Liste nutzen wir, damit
          sie Wünsche abstimmen und sich darüber austauschen können. Aus den Seitenaufrufen
          erstellen wir außerdem eine pseudonyme Besucherstatistik (siehe „Besucherstatistik mit
          Umami“).
        </p>

        <h4 class="font-semibold text-text">Welche Rechte haben Sie bezüglich Ihrer Daten?</h4>
        <p>
          Sie haben jederzeit das Recht, unentgeltlich Auskunft über Herkunft, Empfänger und Zweck
          Ihrer gespeicherten personenbezogenen Daten zu erhalten. Sie haben außerdem ein Recht, die
          Berichtigung oder Löschung dieser Daten zu verlangen. Wenn Sie eine Einwilligung zur
          Datenverarbeitung erteilt haben, können Sie diese Einwilligung jederzeit für die Zukunft
          widerrufen. Außerdem haben Sie das Recht, unter bestimmten Umständen die Einschränkung der
          Verarbeitung Ihrer personenbezogenen Daten zu verlangen. Des Weiteren steht Ihnen ein
          Beschwerderecht bei der zuständigen Aufsichtsbehörde zu.
        </p>
        <p>
          Hierzu sowie zu weiteren Fragen zum Thema Datenschutz können Sie sich jederzeit an uns
          wenden.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Analyse-Tools und Tools von Drittanbietern</h3>
        <p>
          Beim Besuch dieser Website werden die aufgerufenen Seiten statistisch ausgewertet. Das
          geschieht mit der Open-Source-Software Umami, die wir selbst auf eigener Hardware in
          Deutschland betreiben; es werden dafür keine Cookies gesetzt, kein Skript in Ihrem Browser
          ausgeführt und keine Daten an Dritte übermittelt. Werbedienste und Tools von
          Drittanbietern setzen wir nicht ein. Details finden Sie im Abschnitt „Besucherstatistik
          mit Umami“.
        </p>
      </div>
    </section>

    <section class="flex flex-col gap-4">
      <h2 class="text-xl font-semibold text-text">2. Hosting</h2>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Hosting auf eigener Hardware</h3>
        <p>
          Wir hosten die Inhalte unserer Website selbst. Die Website wird auf eigener Hardware in
          Deutschland betrieben. Einen Hosting-Anbieter und einen Auftragsverarbeiter für das
          Hosting gibt es nicht; die beim Besuch der Website anfallenden Daten (siehe
          „Server-Log-Dateien“) werden auf dieser Hardware verarbeitet.
        </p>
        <p>
          Der Betrieb erfolgt auf Grundlage von Art. 6 Abs. 1 lit. f DSGVO. Wir haben ein
          berechtigtes Interesse an einer möglichst zuverlässigen und datensparsamen Darstellung
          unserer Website.
        </p>
      </div>
    </section>

    <section class="flex flex-col gap-4">
      <h2 class="text-xl font-semibold text-text">
        3. Allgemeine Hinweise und Pflichtinformationen
      </h2>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Datenschutz</h3>
        <p>
          Die Betreiber dieser Seiten nehmen den Schutz Ihrer persönlichen Daten sehr ernst. Wir
          behandeln Ihre personenbezogenen Daten vertraulich und entsprechend den gesetzlichen
          Datenschutzvorschriften sowie dieser Datenschutzerklärung.
        </p>
        <p>
          Wenn Sie diese Website benutzen, werden verschiedene personenbezogene Daten erhoben.
          Personenbezogene Daten sind Daten, mit denen Sie persönlich identifiziert werden können.
          Die vorliegende Datenschutzerklärung erläutert, welche Daten wir erheben und wofür wir sie
          nutzen. Sie erläutert auch, wie und zu welchem Zweck das geschieht.
        </p>
        <p>
          Wir weisen darauf hin, dass die Datenübertragung im Internet (z. B. bei der Kommunikation
          per E-Mail) Sicherheitslücken aufweisen kann. Ein lückenloser Schutz der Daten vor dem
          Zugriff durch Dritte ist nicht möglich.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 id="responsible" class="text-lg font-semibold text-text">
          Hinweis zur verantwortlichen Stelle
        </h3>
        <p>Die verantwortliche Stelle für die Datenverarbeitung auf dieser Website ist:</p>
        <OperatorUnavailable v-if="!operator" locale="de" />
        <template v-else>
          <OperatorAddress :operator="operator" />
          <OperatorContact :operator="operator" locale="de" />
          <OperatorLine v-if="operator.dataProtection" field="dataProtection"
            ><p>Datenschutz: {{ operator.dataProtection }}</p></OperatorLine
          >
        </template>
        <p>
          Verantwortliche Stelle ist die natürliche oder juristische Person, die allein oder
          gemeinsam mit anderen über die Zwecke und Mittel der Verarbeitung von personenbezogenen
          Daten (z. B. Namen, E-Mail-Adressen o. Ä.) entscheidet.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Speicherdauer</h3>
        <p>
          Soweit innerhalb dieser Datenschutzerklärung keine speziellere Speicherdauer genannt
          wurde, verbleiben Ihre personenbezogenen Daten bei uns, bis der Zweck für die
          Datenverarbeitung entfällt. Wenn Sie ein berechtigtes Löschersuchen geltend machen oder
          eine Einwilligung zur Datenverarbeitung widerrufen, werden Ihre Daten gelöscht, sofern wir
          keine anderen rechtlich zulässigen Gründe für die Speicherung Ihrer personenbezogenen
          Daten haben (z. B. steuer- oder handelsrechtliche Aufbewahrungsfristen); im letztgenannten
          Fall erfolgt die Löschung nach Fortfall dieser Gründe.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">
          Allgemeine Hinweise zu den Rechtsgrundlagen der Datenverarbeitung auf dieser Website
        </h3>
        <p>
          Sofern Sie in die Datenverarbeitung eingewilligt haben, verarbeiten wir Ihre
          personenbezogenen Daten auf Grundlage von Art. 6 Abs. 1 lit. a DSGVO bzw. Art. 9 Abs. 2
          lit. a DSGVO, sofern besondere Datenkategorien nach Art. 9 Abs. 1 DSGVO verarbeitet
          werden. Im Falle einer ausdrücklichen Einwilligung in die Übertragung personenbezogener
          Daten in Drittstaaten erfolgt die Datenverarbeitung außerdem auf Grundlage von Art. 49
          Abs. 1 lit. a DSGVO. Sofern Sie in die Speicherung von Cookies oder in den Zugriff auf
          Informationen in Ihr Endgerät (z. B. via Device-Fingerprinting) eingewilligt haben,
          erfolgt die Datenverarbeitung zusätzlich auf Grundlage von § 25 Abs. 1 TDDDG. Die
          Einwilligung ist jederzeit widerrufbar. Sind Ihre Daten zur Vertragserfüllung oder zur
          Durchführung vorvertraglicher Maßnahmen erforderlich, verarbeiten wir Ihre Daten auf
          Grundlage des Art. 6 Abs. 1 lit. b DSGVO. Des Weiteren verarbeiten wir Ihre Daten, sofern
          diese zur Erfüllung einer rechtlichen Verpflichtung erforderlich sind auf Grundlage von
          Art. 6 Abs. 1 lit. c DSGVO. Die Datenverarbeitung kann ferner auf Grundlage unseres
          berechtigten Interesses nach Art. 6 Abs. 1 lit. f DSGVO erfolgen. Über die jeweils im
          Einzelfall einschlägigen Rechtsgrundlagen wird in den folgenden Absätzen dieser
          Datenschutzerklärung informiert.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Empfänger von personenbezogenen Daten</h3>
        <p>
          Im Rahmen unserer Geschäftstätigkeit arbeiten wir mit verschiedenen externen Stellen
          zusammen. Dabei ist teilweise auch eine Übermittlung von personenbezogenen Daten an diese
          externen Stellen erforderlich. Wir geben personenbezogene Daten nur dann an externe
          Stellen weiter, wenn dies im Rahmen einer Vertragserfüllung erforderlich ist, wenn wir
          gesetzlich hierzu verpflichtet sind (z. B. Weitergabe von Daten an Steuerbehörden), wenn
          wir ein berechtigtes Interesse nach Art. 6 Abs. 1 lit. f DSGVO an der Weitergabe haben
          oder wenn eine sonstige Rechtsgrundlage die Datenweitergabe erlaubt. Beim Einsatz von
          Auftragsverarbeitern geben wir personenbezogene Daten unserer Kunden nur auf Grundlage
          eines gültigen Vertrags über Auftragsverarbeitung weiter. Im Falle einer gemeinsamen
          Verarbeitung wird ein Vertrag über gemeinsame Verarbeitung geschlossen.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">
          Widerruf Ihrer Einwilligung zur Datenverarbeitung
        </h3>
        <p>
          Viele Datenverarbeitungsvorgänge sind nur mit Ihrer ausdrücklichen Einwilligung möglich.
          Sie können eine bereits erteilte Einwilligung jederzeit widerrufen. Die Rechtmäßigkeit der
          bis zum Widerruf erfolgten Datenverarbeitung bleibt vom Widerruf unberührt.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">
          Widerspruchsrecht gegen die Datenerhebung in besonderen Fällen sowie gegen Direktwerbung
          (Art. 21 DSGVO)
        </h3>
        <p class="uppercase">
          Wenn die Datenverarbeitung auf Grundlage von Art. 6 Abs. 1 lit. e oder f DSGVO erfolgt,
          haben Sie jederzeit das Recht, aus Gründen, die sich aus Ihrer besonderen Situation
          ergeben, gegen die Verarbeitung Ihrer personenbezogenen Daten Widerspruch einzulegen; dies
          gilt auch für ein auf diese Bestimmungen gestütztes Profiling. Die jeweilige
          Rechtsgrundlage, auf denen eine Verarbeitung beruht, entnehmen Sie dieser
          Datenschutzerklärung. Wenn Sie Widerspruch einlegen, werden wir Ihre betroffenen
          personenbezogenen Daten nicht mehr verarbeiten, es sei denn, wir können zwingende
          schutzwürdige Gründe für die Verarbeitung nachweisen, die Ihre Interessen, Rechte und
          Freiheiten überwiegen oder die Verarbeitung dient der Geltendmachung, Ausübung oder
          Verteidigung von Rechtsansprüchen (Widerspruch nach Art. 21 Abs. 1 DSGVO).
        </p>
        <p class="uppercase">
          Werden Ihre personenbezogenen Daten verarbeitet, um Direktwerbung zu betreiben, so haben
          Sie das Recht, jederzeit Widerspruch gegen die Verarbeitung Sie betreffender
          personenbezogenen Daten zum Zwecke derartiger Werbung einzulegen; dies gilt auch für das
          Profiling, soweit es mit solcher Direktwerbung in Verbindung steht. Wenn Sie
          widersprechen, werden Ihre personenbezogenen Daten anschließend nicht mehr zum Zwecke der
          Direktwerbung verwendet (Widerspruch nach Art. 21 Abs. 2 DSGVO).
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">
          Beschwerderecht bei der zuständigen Aufsichtsbehörde
        </h3>
        <p>
          Im Falle von Verstößen gegen die DSGVO steht den Betroffenen ein Beschwerderecht bei einer
          Aufsichtsbehörde, insbesondere in dem Mitgliedstaat ihres gewöhnlichen Aufenthalts, ihres
          Arbeitsplatzes oder des Orts des mutmaßlichen Verstoßes zu. Das Beschwerderecht besteht
          unbeschadet anderweitiger verwaltungsrechtlicher oder gerichtlicher Rechtsbehelfe.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Recht auf Datenübertragbarkeit</h3>
        <p>
          Sie haben das Recht, Daten, die wir auf Grundlage Ihrer Einwilligung oder in Erfüllung
          eines Vertrags automatisiert verarbeiten, an sich oder an einen Dritten in einem gängigen,
          maschinenlesbaren Format aushändigen zu lassen. Sofern Sie die direkte Übertragung der
          Daten an einen anderen Verantwortlichen verlangen, erfolgt dies nur, soweit es technisch
          machbar ist.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Auskunft, Berichtigung und Löschung</h3>
        <p>
          Sie haben im Rahmen der geltenden gesetzlichen Bestimmungen jederzeit das Recht auf
          unentgeltliche Auskunft über Ihre gespeicherten personenbezogenen Daten, deren Herkunft
          und Empfänger und den Zweck der Datenverarbeitung und ggf. ein Recht auf Berichtigung oder
          Löschung dieser Daten. Hierzu sowie zu weiteren Fragen zum Thema personenbezogene Daten
          können Sie sich jederzeit an uns wenden.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Recht auf Einschränkung der Verarbeitung</h3>
        <p>
          Sie haben das Recht, die Einschränkung der Verarbeitung Ihrer personenbezogenen Daten zu
          verlangen. Hierzu können Sie sich jederzeit an uns wenden. Das Recht auf Einschränkung der
          Verarbeitung besteht in folgenden Fällen:
        </p>
        <ul class="flex list-disc flex-col gap-2 pl-6">
          <li>
            Wenn Sie die Richtigkeit Ihrer bei uns gespeicherten personenbezogenen Daten bestreiten,
            benötigen wir in der Regel Zeit, um dies zu überprüfen. Für die Dauer der Prüfung haben
            Sie das Recht, die Einschränkung der Verarbeitung Ihrer personenbezogenen Daten zu
            verlangen.
          </li>
          <li>
            Wenn die Verarbeitung Ihrer personenbezogenen Daten unrechtmäßig geschah/geschieht,
            können Sie statt der Löschung die Einschränkung der Datenverarbeitung verlangen.
          </li>
          <li>
            Wenn wir Ihre personenbezogenen Daten nicht mehr benötigen, Sie sie jedoch zur Ausübung,
            Verteidigung oder Geltendmachung von Rechtsansprüchen benötigen, haben Sie das Recht,
            statt der Löschung die Einschränkung der Verarbeitung Ihrer personenbezogenen Daten zu
            verlangen.
          </li>
          <li>
            Wenn Sie einen Widerspruch nach Art. 21 Abs. 1 DSGVO eingelegt haben, muss eine Abwägung
            zwischen Ihren und unseren Interessen vorgenommen werden. Solange noch nicht feststeht,
            wessen Interessen überwiegen, haben Sie das Recht, die Einschränkung der Verarbeitung
            Ihrer personenbezogenen Daten zu verlangen.
          </li>
        </ul>
        <p>
          Wenn Sie die Verarbeitung Ihrer personenbezogenen Daten eingeschränkt haben, dürfen diese
          Daten – von ihrer Speicherung abgesehen – nur mit Ihrer Einwilligung oder zur
          Geltendmachung, Ausübung oder Verteidigung von Rechtsansprüchen oder zum Schutz der Rechte
          einer anderen natürlichen oder juristischen Person oder aus Gründen eines wichtigen
          öffentlichen Interesses der Europäischen Union oder eines Mitgliedstaats verarbeitet
          werden.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">SSL- bzw. TLS-Verschlüsselung</h3>
        <p>
          Diese Seite nutzt aus Sicherheitsgründen und zum Schutz der Übertragung, etwa der Anfragen
          Ihres Browsers an uns, eine SSL- bzw. TLS-Verschlüsselung. Eine verschlüsselte Verbindung
          erkennen Sie daran, dass die Adresszeile des Browsers von „http://“ auf „https://“
          wechselt und an dem Schloss-Symbol in Ihrer Browserzeile.
        </p>
        <p>
          Wenn die SSL- bzw. TLS-Verschlüsselung aktiviert ist, können die Daten, die Sie an uns
          übermitteln, nicht von Dritten mitgelesen werden.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Widerspruch gegen Werbe-E-Mails</h3>
        <p>
          Der Nutzung von im Rahmen der Impressumspflicht veröffentlichten Kontaktdaten zur
          Übersendung von nicht ausdrücklich angeforderter Werbung und Informationsmaterialien wird
          hiermit widersprochen. Die Betreiber der Seiten behalten sich ausdrücklich rechtliche
          Schritte im Falle der unverlangten Zusendung von Werbeinformationen, etwa durch
          Spam-E-Mails, vor.
        </p>
      </div>
    </section>

    <section class="flex flex-col gap-4">
      <h2 class="text-xl font-semibold text-text">4. Datenerfassung auf dieser Website</h2>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Cookies</h3>
        <p>
          Diese Website setzt höchstens vier Cookies: <code>{{ STORAGE.languageCookie }}</code>, nur
          wenn Sie die Sprache über den Link in der Kopfzeile wechseln,
          <code>{{ STORAGE.sessionCookie }}</code>, nur wenn Sie sich anmelden,
          <code>{{ STORAGE.loginCookie }}</code>, nur kurzzeitig während einer Anmeldung über einen
          externen Identitätsanbieter, und <code>{{ STORAGE.guestCookie }}</code>, nur wenn Sie den
          Link zu einer geteilten Liste öffnen. Die drei letztgenannten beschreiben die Abschnitte
          „Konto und Anmeldung“, „Anmeldung über einen Identitätsanbieter“ und „Geteilte Listen als
          Gast“.
        </p>
        <p>
          Das Cookie <code>{{ STORAGE.languageCookie }}</code> enthält nur den Code der gewählten
          Sprache (de oder en) und gilt ein Jahr. Es dient allein dazu, Ihre Wahl beim nächsten
          Besuch zu erhalten. Es ist für Skripte der Seite lesbar, gilt nur für diese Domain, hat
          SameSite Lax und wird über HTTPS nur mit dem Attribut Secure gesetzt. Ihr Browser sendet
          es mit jeder Anfrage an diese Website. Unser Server liest es nur, um Sie beim Aufruf der
          Adressen des Impressums und der Datenschutzerklärung ohne Sprachangabe (/imprint und
          /privacy) in die gewählte Sprache zu leiten. Die Seite selbst wählt ihre Sprache in der
          Reihenfolge Ihrer Auswahl, der Sprache Ihres Browsers und Deutsch, außer auf den Seiten
          des Impressums und der Datenschutzerklärung, deren Sprache der Pfad (/de oder /en)
          bestimmt. Es dient keiner Wiedererkennung und keiner Statistik. Ohne Ihren Sprachwechsel
          wird es nicht gesetzt. Es setzt nur Ihre ausdrückliche Wahl um, deshalb fragen wir dafür
          keine Einwilligung ab. Sie können das Cookie jederzeit in den Einstellungen Ihres Browsers
          löschen.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Lokaler Speicher (Farbdarstellung)</h3>
        <p>
          Wenn Sie über den Schalter in der Kopfzeile die Farbdarstellung wählen (hell, dunkel oder
          wie das System), speichert Ihr Browser diese Wahl im lokalen Speicher (localStorage) auf
          Ihrem Gerät, unter dem Schlüssel „{{ STORAGE.themeKey }}“. Beim nächsten Besuch liest Ihr
          Browser die Wahl dort wieder aus. Die Wahl wird nicht an unseren Server gesendet. Sie
          können sie in den Einstellungen Ihres Browsers löschen. Außer den genannten Cookies und
          diesem Schlüssel speichern wir keine weiteren Informationen in Ihrem Endgerät, greifen
          nicht auf dort gespeicherte Informationen zu und setzen auch kein Device-Fingerprinting im
          Browser ein.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Server-Log-Dateien</h3>
        <p>
          Bei jedem Aufruf dieser Website schreibt unsere Anwendung (unser Webserver) automatisch
          eine Protokollzeile, das Zugriffsprotokoll der Anwendung. Darin festgehalten werden:
        </p>
        <ul class="flex list-disc flex-col gap-2 pl-6">
          <li>Zeitpunkt der Anfrage</li>
          <li>
            IP-Adresse in voller Länge. Hinter dem vorgeschalteten Ingress ist das die Adresse, die
            dieser als Ihre meldet.
          </li>
          <li>
            eine zufällige, von unserem Server vergebene Anfrage-Kennung, mit der sich
            zusammengehörige Protokollzeilen einer einzelnen Anfrage zuordnen lassen
          </li>
          <li>Anfragemethode (z. B. GET)</li>
          <li>
            was angefragt wurde, als internes Muster der Route: alle Seiten der Anwendung (etwa
            Listen, Wünsche, Anmeldung und geteilte Listen) tragen dasselbe Muster „/“, die Seiten
            des Impressums und der Datenschutzerklärung je ein eigenes (z. B. „das Impressum auf
            Deutsch“), bei der Programmierschnittstelle unter /api der jeweilige Endpunkt mit
            Platzhaltern statt der Kennungen, bei einer Adresse, die es nicht gibt, „/“ oder
            „/api/“. In keinem Fall die vollständige aufgerufene Adresse mit allen enthaltenen
            Parametern, Kennungen oder dem Link-Schlüssel einer geteilten Liste
          </li>
          <li>HTTP-Statuscode und übertragene Datenmenge</li>
          <li>Bearbeitungsdauer der Anfrage</li>
        </ul>
        <p>
          Nicht erfasst werden im Zugriffsprotokoll der Anwendung der Browsertyp Ihres Geräts
          (User-Agent) und eine etwaige Referrer-URL.
        </p>
        <p>
          Zusätzlich erhebt und speichert der vorgeschaltete Ingress (der Reverse-Proxy, über den
          Ihre Anfrage zu unserer Anwendung gelangt) automatisch Informationen in einem eigenen
          Zugriffsprotokoll, die Ihr Browser an uns übermittelt. Dies sind:
        </p>
        <ul class="flex list-disc flex-col gap-2 pl-6">
          <li>IP-Adresse</li>
          <li>Datum und Uhrzeit der Serveranfrage</li>
          <li>
            Anfragezeile (aufgerufene Seite bzw. Datei mit etwaigen Parametern, Anfragemethode und
            Protokollversion)
          </li>
          <li>HTTP-Statuscode und übertragene Datenmenge</li>
          <li>Browsertyp und Browserversion sowie verwendetes Betriebssystem (User-Agent)</li>
          <li>Referrer URL, sofern Ihr Browser sie übermittelt</li>
        </ul>
        <p>Eine Zusammenführung dieser Daten mit anderen Datenquellen wird nicht vorgenommen.</p>
        <p>
          Die Erfassung dieser Daten erfolgt auf Grundlage von Art. 6 Abs. 1 lit. f DSGVO. Der
          Websitebetreiber hat ein berechtigtes Interesse an der technisch fehlerfreien Darstellung,
          der Sicherheit und der Optimierung seiner Website sowie an der Abwehr von Missbrauch –
          hierzu müssen die Server-Log-Files erfasst werden. Wir verarbeiten die Log-Daten, um den
          Betrieb der Website sicherzustellen, Fehler zu analysieren und Missbrauch abzuwehren.
          Dieses Interesse haben wir gegen Ihre Rechte und Interessen abgewogen; die Daten werden
          auf das dafür Erforderliche beschränkt.
        </p>
        <p>
          Beide Log-Dateien, das Zugriffsprotokoll der Anwendung und das des Ingress, werden nur für
          einen begrenzten Zeitraum aufbewahrt und spätestens nach 30 Tagen automatisch gelöscht.
          Die einzige Ausnahme von diesen 30 Tagen: Log-Dateien, deren weitere Aufbewahrung zu
          Beweiszwecken erforderlich ist, sind bis zur endgültigen Klärung des jeweiligen Vorfalls
          von der Löschung ausgenommen.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Ratenbegrenzung</h3>
        <p>
          Um unsere Website vor Überlastung und Missbrauch zu schützen, begrenzen wir, wie viele
          Anfragen eine einzelne IP-Adresse innerhalb kurzer Zeit an uns stellen kann. Dazu zählt
          unser Server für jede Adresse, wie viele Anfragen kurz zuvor eingegangen sind; stellt eine
          Adresse zu viele Anfragen (mehr als 300 pro Minute), werden weitere Anfragen von ihr
          kurzzeitig abgewiesen. Bei IPv6 zählt er je Netz, nach den ersten 64 Bit der Adresse.
        </p>
        <p>
          Dieser Zähler existiert ausschließlich im Arbeitsspeicher unseres Servers. Er wird nicht
          auf Festplatte geschrieben und nicht an Dritte übermittelt. Der Server hält bis zu 100000
          Einträge. Ein Eintrag wird spätestens bei einer der nächsten Anfragen entfernt, nachdem
          sein Zähler wieder voll aufgefüllt ist (nach etwa einer Minute), oder bei einem Neustart
          des Servers. Der Server räumt nicht von sich aus auf, sondern nur, wenn eine Anfrage
          eintrifft; eine darüberhinausgehende Aufbewahrung findet nicht statt.
        </p>
        <p>
          Diese Ratenbegrenzung gilt für Anfragen an die Programmierschnittstelle unter /api, die
          Ihr Browser bei der Nutzung der Website stellt (Anmeldung, Listen, Wünsche, geteilte
          Listen und Bilder). Für Seitenaufrufe und die zugehörigen Dateien gilt sie nicht. Für die
          Routen zum Registrieren, Bestätigen und Anmelden gelten zusätzlich strengere Grenzen
          (siehe „Konto und Anmeldung“).
        </p>
        <p>
          Die Verarbeitung erfolgt auf Grundlage von Art. 6 Abs. 1 lit. f DSGVO. Wir haben ein
          berechtigtes Interesse daran, unsere Website vor Überlastung und missbräuchlichen
          Zugriffen zu schützen.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 id="umami" class="text-lg font-semibold text-text">Besucherstatistik mit Umami</h3>
        <p>
          Um zu verstehen, welche Inhalte unserer Website gelesen werden und wie Besucher zu uns
          finden, erstellen wir eine Besucherstatistik mit der Open-Source-Software Umami. Umami
          betreiben wir selbst auf eigener Hardware in Deutschland (siehe „Hosting auf eigener
          Hardware“). Unsere Website zählt Seitenaufrufe auf dem Server mit Umami; die Daten werden
          nicht an Dritte übermittelt.
        </p>
        <p>
          Umami läuft nicht in Ihrem Browser: Es wird kein Skript geladen, kein Cookie gesetzt und
          nichts auf Ihrem Endgerät gespeichert oder ausgelesen. Stattdessen meldet unser Webserver
          Aufrufe einer Seite an Umami, mit den Angaben, die Ihr Browser beim Aufruf ohnehin an uns
          übermittelt:
        </p>
        <ul class="flex list-disc flex-col gap-2 pl-6">
          <li>
            aufgerufene Seite als Routenmuster der Website, nicht als angefragter Pfad und ohne
            angehängte Parameter (ohne Seitentitel). Kennungen und der Link-Schlüssel einer
            geteilten Liste werden nicht gemeldet: eine geteilte Liste erscheint als Startseite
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
          <li>der Hostname dieser Website und die Kennung der Website bei Umami</li>
        </ul>
        <p>
          Aus der gekürzten IP-Adresse ermittelt Umami Land, Region und Stadt. Aus gekürzter
          IP-Adresse, User-Agent, einem geheimen Schlüssel und dem laufenden Monat bildet Umami eine
          pseudonyme Kennung, um die Seitenaufrufe eines Besuchs zusammenzufassen; die Kennung
          wechselt jeden Monat. Die IP-Adresse und den vollständigen User-Agent speichert Umami
          nicht, sondern nur die daraus abgeleiteten Angaben (Land, Region, Stadt, Browser,
          Betriebssystem) zusammen mit der pseudonymen Kennung. Eine Zusammenführung mit anderen
          Daten oder eine Identifizierung einzelner Besucher findet nicht statt.
        </p>
        <p>
          Gezählt wird, nachdem eine HTML-Seite erfolgreich ausgeliefert wurde. Weiterleitungen,
          Fehlerseiten, die Programmierschnittstelle unter /api und Dateien wie Skripte und Bilder
          werden nicht gezählt. Nicht erfasst werden außerdem Aufrufe, bei denen Ihr Browser das
          Signal „Do Not Track“ (DNT) oder „Global Privacy Control“ (GPC) sendet, Aufrufe, die Ihr
          Browser nur vorab lädt, Aufrufe, die Ihr Browser als etwas anderes als einen Seitenaufruf
          kennzeichnet (zum Beispiel Abrufe durch ein Skript oder in einem eingebetteten Rahmen),
          Aufrufe durch Bots und Anfragen aus privaten Adressbereichen.
        </p>
        <p>
          Die Statistikdaten werden nach 14 Monaten automatisch gelöscht. In den Sicherungskopien
          der Datenbank bleiben sie danach noch bis zu 15 Tage erhalten.
        </p>
        <p>
          Die Verarbeitung erfolgt auf Grundlage von Art. 6 Abs. 1 lit. f DSGVO. Wir haben ein
          berechtigtes Interesse daran, die Nutzung unserer Website statistisch auszuwerten, um
          unser Angebot zu verbessern, ohne dabei Daten unserer Besucher an Dritte weiterzugeben.
          Wir zählen, um zu verstehen, wie die Website genutzt wird. Dieses Interesse haben wir
          gegen Ihre Rechte und Interessen abgewogen; die Daten werden auf das dafür Erforderliche
          beschränkt. Sie können der Verarbeitung jederzeit widersprechen, indem Sie in Ihrem
          Browser „Do Not Track“ oder „Global Privacy Control“ aktivieren, oder indem Sie uns
          kontaktieren.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Konto und Anmeldung</h3>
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
          verwendeten Codes, der die erneute Verwendung eines Codes verhindert, und den Zeitpunkt
          der Anlage. Dazu kommen eine interne Nummer des Kontos, eine zufällige Kennung und eine
          Markierung, mit der ein Konto gesperrt werden kann. Die Markierung setzt derzeit nichts.
          Das TOTP-Geheimnis liegt in der Datenbank unverschlüsselt.
        </p>
        <p>
          Eine Registrierung gilt erst mit dem ersten gültigen Code als bestätigt. Bei der nächsten
          Registrierung löscht der Server automatisch Konten, die nie bestätigt wurden, älter als 24
          Stunden sind und zu denen keine Liste gehört. Bis dahin kann ein solches Konto länger als
          24 Stunden bestehen.
        </p>
        <p>
          Wenn Sie sich anmelden oder Ihre Registrierung bestätigen, setzt der Server das Cookie
          <code>{{ STORAGE.sessionCookie }}</code>. Es ist technisch notwendig, damit Sie angemeldet
          bleiben. Es enthält nur eine Kennung, ist für Skripte der Seite nicht lesbar (HttpOnly),
          wird nur über HTTPS gesendet (Secure), gilt nur für diese Domain und hat SameSite Lax. Es
          hat kein Ablaufdatum und Ihr Browser löscht es beim Schließen. Der Server beendet die
          Sitzung nach 2 Stunden ohne Nutzung, spätestens nach 12 Stunden. Die Sitzung mit der
          Kennung, der Kontonummer und dem Anmeldenamen liegt nur im Arbeitsspeicher des Servers.
          Beim Abmelden entfernt der Server sie und das Cookie. Ein Neustart des Servers beendet
          alle Sitzungen.
        </p>
        <p>
          Die Seite hält ein CSRF-Token, das der Server für Ihre Sitzung erzeugt, nur im
          Arbeitsspeicher. Es wird nicht im Browser gespeichert.
        </p>
        <p>
          Für die Routen zum Registrieren, Bestätigen und Anmelden begrenzt der Server die Versuche
          mehrfach: je Adresse (5 pro Minute), je Anmeldename und Adresse (10 in 15 Minuten) und je
          Anmeldename allein (100 pro Stunde). Er hält dafür die Adressen der Verbindungen und die
          Anmeldenamen, diese nur als SHA-256-Wert, bis zu 100000 Einträge je Zähler, nur im
          Arbeitsspeicher. Ein Eintrag wird spätestens bei einer der nächsten Anfragen entfernt,
          nachdem sein Zähler wieder voll aufgefüllt ist (nach etwa einer Minute, 15 Minuten oder
          einer Stunde, je nach Zähler), oder bei einem Neustart des Servers. Der Server räumt nicht
          von sich aus auf, sondern nur, wenn eine Anfrage eintrifft.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Anmeldung über einen Identitätsanbieter</h3>
        <p>
          Wenn der Betreiber einen externen Identitätsanbieter (OpenID Connect) eingerichtet hat,
          bietet die Anmeldeseite zusätzlich die Anmeldung über diesen Anbieter an. Dann leitet Ihr
          Browser Sie zur Anmeldung auf die Seite des Anbieters weiter. Dort geben Sie Ihre Daten
          beim Anbieter ein, nicht bei uns. Der Server ruft den Anbieter außerdem selbst ab, um die
          Anmeldung zu prüfen. Er fordert dabei die Angaben openid, profile und email an. Welche
          Daten der Anbieter verarbeitet, regelt dessen eigene Datenschutzerklärung.
        </p>
        <p>
          Für diese Anmeldung setzt der Server beim Start das Cookie
          <code>{{ STORAGE.loginCookie }}</code>. Es ist technisch notwendig, enthält einen
          signierten Zustand der Anmeldung (Prüfwerte gegen Fälschung und Wiederholung), ist für
          Skripte der Seite nicht lesbar (HttpOnly), wird nur über HTTPS gesendet (Secure), gilt nur
          für diese Domain und hat SameSite Lax. Es hat kein Ablaufdatum, der Server akzeptiert es
          höchstens 10 Minuten und entfernt es, sobald der Anbieter Sie zurückleitet. Danach setzt
          der Server das Cookie <code>{{ STORAGE.sessionCookie }}</code> wie oben beschrieben.
        </p>
        <p>
          Meldet sich eine Identität erstmals an, legt der Server nur dann ein Konto für sie an,
          wenn die Registrierung geöffnet ist. Ist sie geschlossen, wird die Anmeldung abgelehnt und
          nichts gespeichert. Für ein solches Konto speichert der Server in der Datenbank den
          Aussteller (Issuer) des Anbieters, die Kennung Ihrer Identität beim Anbieter (Subject) und
          den Zeitpunkt der Verknüpfung, zusammen mit einer internen Kontonummer, einer zufälligen
          Kennung und einem Benutzernamen der Form owner-Nummer. Ihre E-Mail-Adresse und Ihren Namen
          vom Anbieter speichert der Server nicht in der Datenbank. Die Zuordnung erfolgt allein
          über Aussteller und Subject, nie über die E-Mail-Adresse. Die Daten verarbeiten wir auf
          Grundlage von Art. 6 Abs. 1 lit. b DSGVO. Sie werden mit dem Konto gelöscht.
        </p>
        <p>
          Die Sitzung im Arbeitsspeicher des Servers enthält bei dieser Anmeldung zusätzlich den
          Benutzernamen oder, falls er fehlt, die E-Mail-Adresse, die der Anbieter übermittelt, und
          das ID-Token des Anbieters. Das ID-Token dient allein dazu, dem Anbieter beim Abmelden
          mitzuteilen, welche Anmeldung endet. Es gelangt nur beim Abmelden in Ihren Browser, und
          zwar als Teil der Abmelde-Adresse des Anbieters (Parameter id_token_hint). Ihr Browser
          sendet es an die Abmeldeseite des Anbieters, soweit dieser eine hat, und wir speichern es
          dort nicht. Beim Abmelden entfernt der Server die Sitzung. Die Abmeldung beim Anbieter
          selbst liegt in dessen Verantwortung.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Inhalte Ihres Kontos</h3>
        <p>
          Mit einem Konto können Sie Listen und Wünsche anlegen. Der Server speichert sie in der
          Datenbank, bis Sie sie löschen. Zu einer Liste gehören: Titel, Anlass, Datum des
          Ereignisses, Begrüßungstext, die Markierung, ob sie archiviert ist, sowie der Zeitpunkt
          der Anlage und der letzten Änderung. Zu einem Wunsch gehören: Titel, Beschreibung,
          Internetadresse, Adresse eines Bildes, Geschäft, Preis mit Währung, Priorität, Anzahl, die
          Reihenfolge in der Liste, die Markierung, ob er archiviert ist, sowie der Zeitpunkt der
          Anlage und der letzten Änderung. Diese Angaben tragen Sie selbst ein oder übernehmen sie
          aus dem Import eines Produktlinks, den Sie selbst auslösen (siehe unten).
        </p>
        <p>
          Die Zeile Ihres Kontos in der Datenbank enthält außerdem einen Benutzernamen der Form
          owner-Nummer, der ohne Ihre Anmeldedaten vergeben wird, und den Zeitpunkt der letzten
          Nutzung. Die Sitzung im Arbeitsspeicher enthält zusätzlich den Zeitpunkt ihrer
          Ausstellung, der letzten Nutzung und ihres Ablaufs.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Import eines Produktlinks</h3>
        <p>
          Wenn Sie im Wunschformular einen Produktlink importieren, ruft der Server diesen Link ab,
          und nur diesen. Leitet das Geschäft auf eine andere Adresse weiter, folgt der Server bis
          zu drei solcher Weiterleitungen. Bei dem Abruf sendet der Server weder Cookies noch Daten
          Ihres Kontos. Das Geschäft sieht die Adresse des Servers, nicht Ihre. Aus der abgerufenen
          Seite entnimmt der Server Titel, Beschreibung, Name des Geschäfts, Preis mit Währung und
          die Adresse eines Bildes. Das Formular übernimmt sie nur in Felder, die noch leer sind.
          Die Bildadresse zeigt es nicht an, es speichert sie mit dem Wunsch. Gespeichert wird erst,
          wenn Sie den Wunsch speichern. Die abgerufene Seite selbst speichert der Server nicht. Das
          Bild selbst ruft der Server weder ab noch speichert er es, er speichert nur dessen
          Adresse.
        </p>
        <p>
          Scheitert der Abruf, schreibt der Server eine Zeile in sein Protokoll mit dem Namen des
          Rechners aus dem Link (der Host) und einem groben Grund, zum Beispiel Zeitüberschreitung
          oder Adresse nicht erreichbar. Pfad, Parameter und Inhalt der Seite stehen nicht darin.
          Für diese Abrufe zählt der Server außerdem je Konto die Anfragen (höchstens 10 pro
          Minute). Er hält dafür die Kontonummer, bis zu 10000 Einträge, nur im Arbeitsspeicher. Ein
          Neustart des Servers setzt die Zähler zurück.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Bilder zu Wünschen</h3>
        <p>
          Ist das Hochladen von Bildern eingerichtet, können Sie zu einem Wunsch ein Bild von Ihrem
          Gerät hochladen (PNG, JPEG, GIF oder WebP, höchstens 5 MiB). Der Server prüft die Bytes,
          speichert das Bild in einem Objektspeicher und liefert es über diese Website aus, an Sie
          und an die Gäste einer geteilten Liste, zu der der Wunsch gehört (siehe unten). Der
          Dateiname wird nicht gespeichert. Das Bild bleibt unverändert, Angaben im Bild selbst,
          etwa Aufnahmeort oder Kameradaten, bleiben also erhalten. Die Adresse eines Bildes aus
          einem früheren Import wird beim Hochladen entfernt. Das Bild bleibt, bis Sie es ersetzen
          oder entfernen oder den Wunsch oder die Liste löschen.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">API-Token für einen Assistenten</h3>
        <p>
          Mit einem Konto können Sie ein API-Token erzeugen, mit dem ein Assistent Ihrer Wahl Ihre
          Listen lesen und, wenn Sie es erlauben, Wünsche darauf hinzufügen, ändern und entfernen
          kann. Sie können bis zu 10 Token gleichzeitig haben, etwa eines je Assistent, und ein
          neues widerruft kein anderes. Der Server speichert in der Datenbank den SHA-256-Wert des
          Tokens, nie das Token selbst, den Namen, den Sie ihm geben, ob es nur lesen oder auch
          schreiben darf, den Zeitpunkt der Erstellung, das Ablaufdatum (90 Tage, wenn Sie nichts
          anderes wählen) und den Zeitpunkt des Widerrufs. Der Assistent sieht keine Reservierungen,
          Beteiligungen, Kommentare oder Namen von Gästen. Ein widerrufenes Token und seine
          Aufzeichnungen werden entfernt, wenn Sie ein späteres Token erzeugen, frühestens 90 Tage
          nach dem Widerruf. Löschen Sie Ihr Konto, werden sie mit gelöscht.
        </p>
        <p>
          Der Server zeichnet jeden Werkzeugaufruf eines gültigen Tokens auf: den Zeitpunkt, das
          Token, den Namen des Werkzeugs (etwa add_item), die Nummer der betroffenen Liste oder des
          Wunsches und das Ergebnis (erledigt, abgelehnt oder fehlgeschlagen). Eine Anfrage mit
          einem widerrufenen oder abgelaufenen Token wird abgewiesen, bevor ein Werkzeug läuft. Dazu
          zeichnet der Server den Zeitpunkt, das Token und den Grund (widerrufen oder abgelaufen)
          auf, ohne das Token selbst. Höchstens 60 solche Aufzeichnungen je Token und Minute legt
          der Server an. Diese Aufzeichnung kann in seltenen Fällen ausfallen, etwa bei hoher Last.
          Eine Anfrage mit einem Token, das der Server nicht kennt, hinterlässt keine Aufzeichnung.
          Die Aufzeichnungen enthalten keine IP-Adresse und keinen Inhalt eines Wunsches. Sie dienen
          dazu nachzuvollziehen, was ein Token getan hat und wann es abgewiesen wurde, werden in der
          App nicht angezeigt und nicht an Dritte weitergegeben.
        </p>
        <p>
          Zum Schutz des Zugangs zählt der Server die Aufrufe je Token (höchstens 60 pro Minute) und
          die Anfragen mit fehlendem oder ungültigem Token je IP-Adresse (höchstens 10 in 15
          Minuten). Diese Zähler existieren ausschließlich im Arbeitsspeicher des Servers, je bis zu
          10000 Einträge. Ein Neustart des Servers setzt sie zurück.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Link zum Teilen einer Liste</h3>
        <p>
          Zu einer Liste kann die Besitzerin oder der Besitzer einen Link zum Teilen erzeugen. Der
          Link enthält eine zufällige Kennung. Die Besitzerin oder der Besitzer kann ihn jederzeit
          widerrufen und eine neue Kennung erzeugen, wodurch die alte ungültig wird.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Geteilte Listen als Gast</h3>
        <p>
          Wer den Link zu einer geteilten Liste öffnet, braucht kein Konto und muss zum Öffnen
          nichts eingeben. Der Server zeigt die Liste mit ihren Wünschen: Titel, Anlass, Datum,
          Begrüßungstext, den Namen der Besitzerin oder des Besitzers und die Angaben zu den
          Wünschen. Eine Anmeldung ist dafür nicht nötig, und eine angemeldete Sitzung wird auf
          dieser Seite nur gelesen, um der Besitzerin oder dem Besitzer einer Liste diese Liste
          unter dem eigenen Link nicht zu zeigen.
        </p>
        <p>
          Hat die Besitzerin oder der Besitzer zu einem Wunsch ein Bild hochgeladen, liefert der
          Server dieses Bild an jeden aus, der den Link der Liste kennt. Der Abruf eines Bildes
          setzt kein Cookie und schreibt nichts in die Datenbank.
        </p>
        <p>
          Damit der Server Sie bei einem späteren Besuch wiedererkennt, setzt er beim Öffnen einer
          gültigen Liste das Cookie <code>{{ STORAGE.guestCookie }}</code>. Es enthält nur einen
          zufällig erzeugten Schlüssel und keine Angabe zu Ihrer Person. Es ist für Skripte der
          Seite nicht lesbar (HttpOnly), wird nur über HTTPS gesendet (Secure), gilt nur für diese
          Domain und hat SameSite Lax. Sein Pfad ist /, deshalb gilt ein Schlüssel für alle
          geteilten Listen, die Sie mit diesem Browser öffnen. Es läuft nach 365 Tagen ab, und jeder
          erfolgreiche Besuch verlängert es. Ein Link, der nichts öffnet, setzt kein Cookie. Den
          Schlüssel gibt der Server nur als SHA-256-Wert an die Datenbank weiter. Sie können das
          Cookie jederzeit in Ihrem Browser löschen, dann sieht Sie der Server beim nächsten Besuch
          als neuen Gast und Sie können frühere Reservierungen und Kommentare mit diesem Browser
          nicht mehr zurücknehmen oder löschen.
        </p>
        <p>
          Wenn Sie einen Wunsch reservieren, speichert der Server in der Datenbank den SHA-256-Wert
          Ihres Schlüssels, den Wunsch, die Anzahl und den Zeitpunkt. Einen Namen verlangt die
          Reservierung nicht. Andere Gäste derselben Liste sehen nur, dass der Wunsch vergeben ist.
          Die Besitzerin oder der Besitzer der Liste erfährt nicht, dass reserviert wurde und von
          wem, und die Antworten für die Besitzerin oder den Besitzer enthalten keine Angabe dazu.
          Sie können Ihre Reservierung jederzeit wieder freigeben, dann wird die Zeile gelöscht.
        </p>
        <p>
          Wenn Sie sich an einem Wunsch beteiligen, speichert der Server den SHA-256-Wert Ihres
          Schlüssels, den Wunsch, den Betrag in Cent, den Namen, den Sie freiwillig dazu angeben,
          und den Zeitpunkt. Andere Gäste derselben Liste sehen Betrag und Namen. Die Besitzerin
          oder der Besitzer der Liste erfährt weder, dass es Beteiligungen gibt, noch deren Beträge,
          Namen oder Summe. Solange die Liste offen ist, können Sie Ihre Beteiligung ändern. Sie
          können sie jederzeit zurücknehmen, auch wenn die Liste geschlossen ist. Erst die Rücknahme
          löscht die Zeile.
        </p>
        <p>
          Wenn Sie einen Kommentar zu einem Wunsch schreiben, speichert der Server den Text, den
          Namen, den Sie freiwillig dazu angeben, den Zeitpunkt, den Wunsch und den SHA-256-Wert
          Ihres Schlüssels. Andere Gäste derselben Liste sehen Text, Namen und Zeitpunkt. Die
          Besitzerin oder der Besitzer der Liste kann Ihren Kommentar lesen, mit dem Namen, den Sie
          angegeben haben, und dem Zeitpunkt, aber ohne den Schlüssel und ohne zu erfahren, ob Sie
          einen Wunsch reserviert haben. Die Besitzerin oder der Besitzer kann darauf antworten. Die
          Antwort wird mit Bezug auf Ihren Kommentar gespeichert und nur dem Gast angezeigt, der den
          Kommentar geschrieben hat, nicht den anderen Gästen. Das Formular weist vor dem Absenden
          darauf hin. Geben Sie keine Angaben ein, die Sie nicht teilen möchten. Sie können Ihren
          Kommentar mit diesem Browser jederzeit löschen, dann wird auch die Antwort darauf
          gelöscht. Reservierungen, Beteiligungen und Kommentare werden außerdem gelöscht, wenn die
          Besitzerin oder der Besitzer den Wunsch oder die Liste löscht.
        </p>
        <p>
          Die Verarbeitung erfolgt auf Grundlage von Art. 6 Abs. 1 lit. f DSGVO. Wir haben ein
          berechtigtes Interesse daran, Gäste einer geteilten Liste bei einem späteren Besuch
          wiederzuerkennen und ihnen zu ermöglichen, Wünsche abzustimmen und sich darüber
          auszutauschen. Ein Link, der unbekannt, widerrufen oder fehlerhaft ist, führt immer zur
          selben Antwort, ohne Hinweis auf den Grund.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Anfrage per E-Mail oder Telefon</h3>
        <p>
          Wenn Sie uns per E-Mail oder Telefon kontaktieren, wird Ihre Anfrage inklusive aller
          daraus hervorgehenden personenbezogenen Daten (Name, Telefonnummer, Anfrage) zum Zwecke
          der Bearbeitung Ihres Anliegens bei uns gespeichert und verarbeitet. Diese Daten geben wir
          nicht ohne Ihre Einwilligung weiter.
        </p>
        <p>
          Die Verarbeitung dieser Daten erfolgt auf Grundlage von Art. 6 Abs. 1 lit. b DSGVO, sofern
          Ihre Anfrage mit der Erfüllung eines Vertrags zusammenhängt oder zur Durchführung
          vorvertraglicher Maßnahmen erforderlich ist. In allen übrigen Fällen beruht die
          Verarbeitung auf unserem berechtigten Interesse an der effektiven Bearbeitung der an uns
          gerichteten Anfragen (Art. 6 Abs. 1 lit. f DSGVO) oder auf Ihrer Einwilligung (Art. 6 Abs.
          1 lit. a DSGVO) sofern diese abgefragt wurde; die Einwilligung ist jederzeit widerrufbar.
        </p>
        <p>
          Die von Ihnen an uns per Kontaktanfragen übersandten Daten verbleiben bei uns, bis Sie uns
          zur Löschung auffordern, Ihre Einwilligung zur Speicherung widerrufen oder der Zweck für
          die Datenspeicherung entfällt (z. B. nach abgeschlossener Bearbeitung Ihres Anliegens).
          Zwingende gesetzliche Bestimmungen – insbesondere gesetzliche Aufbewahrungsfristen –
          bleiben unberührt.
        </p>
      </div>
    </section>

    <section class="flex flex-col gap-4">
      <h2 class="text-xl font-semibold text-text">5. Links auf andere Websites</h2>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Links zu anderen Anbietern</h3>
        <p>
          Auf dieser Website verlinken wir selbst auf keine anderen Anbieter. Zu einem Wunsch kann
          die Besitzerin oder der Besitzer einer Liste eine Internetadresse eintragen, meist die
          eines Geschäfts. Sie erscheint in der Liste als Link, auch für Gäste einer geteilten
          Liste. Plugins oder andere Elemente dieser Anbieter sind auf unserer Website nicht
          eingebunden, sodass beim Besuch unserer Website keine Daten an diese Anbieter übermittelt
          werden. Erst wenn Sie einen solchen Link anklicken, öffnet er sich in einem neuen Tab; ab
          dann gelten die Datenschutzbestimmungen des jeweiligen Anbieters. Für den Inhalt dieser
          Seiten sind deren Betreiber verantwortlich.
        </p>
        <p>
          Die Links zur Telefonnummer und zur E-Mail-Adresse öffnen die Telefon- bzw. Mailanwendung
          Ihres Geräts. Dabei werden von dieser Website keine Daten übermittelt.
        </p>
      </div>
    </section>
  </div>
</template>
