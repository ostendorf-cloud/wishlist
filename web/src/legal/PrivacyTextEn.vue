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
    <p class="text-text-muted">
      This English text is a convenience translation. The German version is the legally binding one.
      <a class="text-accent-text hover:underline" href="/de/privacy" lang="de" hreflang="de"
        >View the German version</a
      >
    </p>

    <p class="text-text-muted">
      In short: this website sets cookies only when you change the language, sign in or open the
      link to a shared list (see the section “Cookies”), and shows no cookie banner. If you change
      the colour scheme, your browser stores this choice in its local storage on your device. Your
      browser loads no services from third parties and all content only from our own server. We use
      no advertising services. Our server counts page views with our own Umami, which we run on our
      own hardware in Germany, without a script in your browser (see “Visitor statistics with
      Umami”).
    </p>

    <section class="flex flex-col gap-4">
      <h2 class="text-xl font-semibold text-text">1. Data protection at a glance</h2>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">General information</h3>
        <p>
          The following notes give a simple overview of what happens to your personal data when you
          visit this website. Personal data is all data with which you can be personally identified.
          For detailed information on data protection, please see our privacy policy below this
          text.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Data collection on this website</h3>

        <h4 class="font-semibold text-text">
          Who is responsible for data collection on this website?
        </h4>
        <p>
          Data on this website is processed by the website operator. You can find the operator’s
          contact details in the section “Note on the responsible party” in this privacy policy.
        </p>

        <h4 class="font-semibold text-text">How do we collect your data?</h4>
        <p>
          On the one hand, your data is collected when you provide it to us. This can be, for
          example, data you enter when you sign in, in your lists and wishes or as a guest in a
          shared list, or data you send us by email.
        </p>
        <p>
          Other data is collected automatically by our IT systems when you visit the website. This
          is mainly technical data (for example the internet browser, the operating system or the
          time of the page view). This data is collected automatically as soon as you enter this
          website.
        </p>

        <h4 class="font-semibold text-text">What do we use your data for?</h4>
        <p>
          Part of the data is collected to ensure that the website is provided without errors. We
          use the data of your account and your lists to let you manage your lists. We use the data
          of the guests of a shared list so that they can coordinate wishes and talk about them. We
          also build pseudonymous visitor statistics from the page views (see “Visitor statistics
          with Umami”).
        </p>

        <h4 class="font-semibold text-text">What rights do you have regarding your data?</h4>
        <p>
          You have the right at any time to receive information free of charge about the origin,
          recipients and purpose of your stored personal data. You also have the right to request
          that this data be corrected or deleted. If you have given consent to data processing, you
          can withdraw this consent at any time with effect for the future. You also have the right
          to request the restriction of the processing of your personal data under certain
          circumstances. Furthermore, you have the right to lodge a complaint with the competent
          supervisory authority.
        </p>
        <p>
          You can contact us at any time about this and about further questions on data protection.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Analysis tools and tools from third parties</h3>
        <p>
          When you visit this website, the pages you open are evaluated statistically. This is done
          with the open source software Umami, which we run ourselves on our own hardware in
          Germany; no cookies are set for it, no script runs in your browser and no data is passed
          to third parties. We use no advertising services and no tools from third parties. You can
          find details in the section “Visitor statistics with Umami”.
        </p>
      </div>
    </section>

    <section class="flex flex-col gap-4">
      <h2 class="text-xl font-semibold text-text">2. Hosting</h2>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Hosting on our own hardware</h3>
        <p>
          We host the content of our website ourselves. The website runs on our own hardware in
          Germany. There is no hosting provider and no processor for the hosting; the data that
          arises when you visit the website (see “Server log files”) is processed on this hardware.
        </p>
        <p>
          The operation is based on Art. 6(1)(f) GDPR. We have a legitimate interest in presenting
          our website as reliably and with as little data as possible.
        </p>
      </div>
    </section>

    <section class="flex flex-col gap-4">
      <h2 class="text-xl font-semibold text-text">
        3. General information and mandatory information
      </h2>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Data protection</h3>
        <p>
          The operators of these pages take the protection of your personal data very seriously. We
          treat your personal data as confidential and in accordance with the statutory data
          protection regulations and this privacy policy.
        </p>
        <p>
          When you use this website, various personal data is collected. Personal data is data with
          which you can be personally identified. This privacy policy explains which data we collect
          and what we use it for. It also explains how and for what purpose this happens.
        </p>
        <p>
          We point out that data transmission on the internet (for example communication by email)
          can have security gaps. Complete protection of data against access by third parties is not
          possible.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 id="responsible" class="text-lg font-semibold text-text">
          Note on the responsible party
        </h3>
        <p>The party responsible for data processing on this website is:</p>
        <OperatorUnavailable v-if="!operator" locale="en" />
        <template v-else>
          <OperatorAddress :operator="operator" />
          <OperatorContact :operator="operator" locale="en" />
          <OperatorLine v-if="operator.dataProtection" field="dataProtection"
            ><p>Data protection: {{ operator.dataProtection }}</p></OperatorLine
          >
        </template>
        <p>
          The responsible party is the natural or legal person who, alone or jointly with others,
          decides on the purposes and means of the processing of personal data (for example names,
          email addresses or the like).
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Storage period</h3>
        <p>
          Unless a more specific storage period is stated within this privacy policy, your personal
          data remains with us until the purpose for the data processing no longer applies. If you
          assert a justified request for deletion or withdraw your consent to data processing, your
          data will be deleted, unless we have other legally permissible reasons for storing your
          personal data (for example retention periods under tax or commercial law); in the latter
          case the deletion takes place once these reasons no longer apply.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">
          General information on the legal bases of data processing on this website
        </h3>
        <p>
          If you have consented to data processing, we process your personal data on the basis of
          Art. 6(1)(a) GDPR or Art. 9(2)(a) GDPR, if special categories of data under Art. 9(1) GDPR
          are processed. In the case of explicit consent to the transfer of personal data to third
          countries, the data processing is also based on Art. 49(1)(a) GDPR. If you have consented
          to the storage of cookies or to the access to information in your end device (for example
          via device fingerprinting), the data processing is additionally based on Section 25(1)
          TDDDG. You can withdraw your consent at any time. If your data is required to perform a
          contract or to carry out pre-contractual measures, we process your data on the basis of
          Art. 6(1)(b) GDPR. We also process your data if this is necessary to comply with a legal
          obligation, on the basis of Art. 6(1)(c) GDPR. The data processing can also be based on
          our legitimate interest under Art. 6(1)(f) GDPR. The legal bases that apply in each case
          are stated in the following paragraphs of this privacy policy.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Recipients of personal data</h3>
        <p>
          In the course of our business activities we work with various external parties. In some
          cases this also requires the transfer of personal data to these external parties. We pass
          on personal data to external parties only if this is necessary to perform a contract, if
          we are legally obliged to do so (for example passing data to tax authorities), if we have
          a legitimate interest in the transfer under Art. 6(1)(f) GDPR or if another legal basis
          permits the transfer. When we use processors, we pass on personal data of our customers
          only on the basis of a valid data processing contract. In the case of joint processing, a
          joint processing agreement is concluded.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">
          Withdrawal of your consent to data processing
        </h3>
        <p>
          Many data processing operations are only possible with your explicit consent. You can
          withdraw consent you have already given at any time. The lawfulness of the data processing
          carried out until the withdrawal remains unaffected by the withdrawal.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">
          Right to object to data collection in special cases and to direct advertising (Art. 21
          GDPR)
        </h3>
        <p class="uppercase">
          If the data processing is based on Art. 6(1)(e) or (f) GDPR, you have the right at any
          time to object to the processing of your personal data on grounds relating to your
          particular situation; this also applies to profiling based on these provisions. The
          respective legal basis on which processing is based can be found in this privacy policy.
          If you object, we will no longer process your personal data concerned, unless we can
          demonstrate compelling legitimate grounds for the processing that override your interests,
          rights and freedoms, or the processing serves the establishment, exercise or defence of
          legal claims (objection under Art. 21(1) GDPR).
        </p>
        <p class="uppercase">
          If your personal data is processed for direct advertising, you have the right to object at
          any time to the processing of personal data concerning you for the purpose of such
          advertising; this also applies to profiling to the extent that it is related to such
          direct advertising. If you object, your personal data will subsequently no longer be used
          for direct advertising (objection under Art. 21(2) GDPR).
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">
          Right to lodge a complaint with the competent supervisory authority
        </h3>
        <p>
          In the event of violations of the GDPR, data subjects have the right to lodge a complaint
          with a supervisory authority, in particular in the member state of their habitual
          residence, their place of work or the place of the alleged violation. The right to lodge a
          complaint exists without prejudice to any other administrative or judicial remedies.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Right to data portability</h3>
        <p>
          You have the right to have data that we process automatically on the basis of your consent
          or in performance of a contract handed over to you or to a third party in a commonly used,
          machine-readable format. If you request the direct transfer of the data to another
          controller, this will only be done where technically feasible.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Information, correction and deletion</h3>
        <p>
          Within the scope of the applicable statutory provisions, you have the right at any time to
          free information about your stored personal data, its origin and recipients and the
          purpose of the data processing and, where applicable, a right to correction or deletion of
          this data. You can contact us at any time about this and about further questions on
          personal data.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Right to restriction of processing</h3>
        <p>
          You have the right to request the restriction of the processing of your personal data. You
          can contact us at any time about this. The right to restriction of processing exists in
          the following cases:
        </p>
        <ul class="flex list-disc flex-col gap-2 pl-6">
          <li>
            If you dispute the accuracy of your personal data stored by us, we usually need time to
            verify this. For the duration of the verification, you have the right to request the
            restriction of the processing of your personal data.
          </li>
          <li>
            If the processing of your personal data was or is unlawful, you can request the
            restriction of the data processing instead of deletion.
          </li>
          <li>
            If we no longer need your personal data, but you need it to exercise, defend or assert
            legal claims, you have the right to request the restriction of the processing of your
            personal data instead of deletion.
          </li>
          <li>
            If you have lodged an objection under Art. 21(1) GDPR, a balancing of your interests and
            ours must be carried out. As long as it has not been determined whose interests prevail,
            you have the right to request the restriction of the processing of your personal data.
          </li>
        </ul>
        <p>
          If you have restricted the processing of your personal data, this data may – apart from
          its storage – only be processed with your consent or for the establishment, exercise or
          defence of legal claims or to protect the rights of another natural or legal person or for
          reasons of important public interest of the European Union or of a member state.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">SSL or TLS encryption</h3>
        <p>
          For security reasons and to protect the transmission, for example the requests your
          browser sends to us, this site uses SSL or TLS encryption. You can recognise an encrypted
          connection by the address bar of the browser changing from “http://” to “https://” and by
          the lock symbol in your browser bar.
        </p>
        <p>
          If SSL or TLS encryption is active, the data you send to us cannot be read by third
          parties.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Objection to advertising emails</h3>
        <p>
          We hereby object to the use of contact data published under the imprint obligation for
          sending advertising and information material that was not expressly requested. The
          operators of the pages expressly reserve the right to take legal action in the event of
          the unsolicited sending of advertising information, for example through spam emails.
        </p>
      </div>
    </section>

    <section class="flex flex-col gap-4">
      <h2 class="text-xl font-semibold text-text">4. Data collection on this website</h2>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Cookies</h3>
        <p>
          This website sets at most four cookies: <code>{{ STORAGE.languageCookie }}</code>, only if
          you change the language with the link in the header,
          <code>{{ STORAGE.sessionCookie }}</code>, only if you sign in,
          <code>{{ STORAGE.loginCookie }}</code>, only briefly during a sign in through an external
          identity provider, and <code>{{ STORAGE.guestCookie }}</code>, only if you open the link
          to a shared list. The sections “Account and sign in”, “Sign in through an identity
          provider” and “Shared lists as a guest” describe the last three.
        </p>
        <p>
          The cookie <code>{{ STORAGE.languageCookie }}</code> contains only the code of the chosen
          language (de or en) and is valid for one year. It serves only to keep your choice for the
          next visit. Scripts of the page can read it, it applies only to this domain, has SameSite
          Lax and is set over HTTPS only with the Secure attribute. Your browser sends it to this
          website with every request. Our server reads it only to send you to the chosen language
          when you open the addresses of the imprint and the privacy policy without a language
          (/imprint and /privacy). The page itself chooses its language in the order of your choice,
          your browser’s language and German, except on the pages of the imprint and the privacy
          policy, whose language is set by the path (/de or /en). It serves no recognition and no
          statistics. Without your language change it is not set. It only carries out your explicit
          choice, which is why we do not ask for consent for it. You can delete the cookie at any
          time in your browser settings.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Local storage (colour scheme)</h3>
        <p>
          If you choose the colour scheme with the switch in the header (light, dark or like the
          system), your browser stores this choice in its local storage (localStorage) on your
          device, under the key “{{ STORAGE.themeKey }}”. On your next visit your browser reads the
          choice from there. The choice is not sent to our server. You can delete it in your browser
          settings. Except for the cookies named above and this key, we store no further information
          in your end device, do not access information stored there and do not use device
          fingerprinting in the browser.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Server log files</h3>
        <p>
          With every visit to this website, our application (our web server) automatically writes a
          log line, the application’s access log. It records:
        </p>
        <ul class="flex list-disc flex-col gap-2 pl-6">
          <li>time of the request</li>
          <li>
            the full IP address. Behind the upstream ingress, this is the address the ingress
            reports as yours.
          </li>
          <li>
            a random request ID assigned by our server, which links the log lines of a single
            request
          </li>
          <li>request method (for example GET)</li>
          <li>
            what was requested, as an internal route pattern: all pages of the application (such as
            lists, wishes, sign in and shared lists) carry the same pattern “/”, the pages of the
            imprint and the privacy policy one of their own each (for example “the imprint in
            German”), for the programming interface under /api the respective endpoint with
            placeholders instead of IDs, for an address that does not exist “/” or “/api/”. Never
            the full address that was opened with all the parameters, IDs or the link key of a
            shared list it contains
          </li>
          <li>HTTP status code and amount of data transferred</li>
          <li>processing time of the request</li>
        </ul>
        <p>
          The application’s access log does not record the browser type of your device (user agent)
          and any referrer URL.
        </p>
        <p>
          In addition, the upstream ingress (the reverse proxy through which your request reaches
          our application) automatically collects and stores information that your browser sends to
          us in its own access log. This is:
        </p>
        <ul class="flex list-disc flex-col gap-2 pl-6">
          <li>IP address</li>
          <li>date and time of the server request</li>
          <li>
            request line (page or file requested with any parameters, request method and protocol
            version)
          </li>
          <li>HTTP status code and amount of data transferred</li>
          <li>browser type and version and the operating system used (user agent)</li>
          <li>referrer URL, if your browser sends it</li>
        </ul>
        <p>This data is not merged with other data sources.</p>
        <p>
          This data is collected on the basis of Art. 6(1)(f) GDPR. The website operator has a
          legitimate interest in the technically error-free presentation, the security and the
          optimisation of its website and in the defence against abuse – for this the server log
          files must be recorded. We process the log data to ensure the operation of the website, to
          analyse errors and to defend against abuse. We have weighed this interest against your
          rights and interests; the data is limited to what is necessary for this.
        </p>
        <p>
          Both log files, the application’s access log and that of the ingress, are kept only for a
          limited time and are automatically deleted after 30 days at the latest. The only exception
          to these 30 days: log files whose further retention is necessary as evidence are excluded
          from deletion until the respective incident has been finally clarified.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Rate limiting</h3>
        <p>
          To protect our website from overload and abuse, we limit how many requests a single IP
          address can send to us within a short time. For this, our server counts for each address
          how many requests arrived shortly before; if an address sends too many requests (more than
          300 per minute), further requests from it are rejected for a short time. For IPv6 it
          counts per network, by the first 64 bits of the address.
        </p>
        <p>
          This counter exists only in the working memory of our server. It is not written to disk
          and not passed to third parties. The server keeps up to 100000 entries. An entry is
          removed at the latest at one of the next requests after its counter has refilled
          completely (after about a minute), or when the server restarts. The server does not tidy
          up on its own, only when a request arrives; no retention beyond that takes place.
        </p>
        <p>
          This rate limit applies to requests to the programming interface under /api that your
          browser makes while you use the website (sign in, lists, wishes, shared lists and
          pictures). It does not apply to page views and the files that belong to them. Stricter
          limits apply in addition to the routes for registering, confirming and signing in (see
          “Account and sign in”).
        </p>
        <p>
          The processing is based on Art. 6(1)(f) GDPR. We have a legitimate interest in protecting
          our website from overload and abusive access.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 id="umami" class="text-lg font-semibold text-text">Visitor statistics with Umami</h3>
        <p>
          To understand which content of our website is read and how visitors find us, we compile
          visitor statistics with the open source software Umami. We run Umami ourselves on our own
          hardware in Germany (see “Hosting on our own hardware”). Our website counts page views on
          the server with Umami; the data is not passed to third parties.
        </p>
        <p>
          Umami does not run in your browser: no script is loaded, no cookie is set and nothing is
          stored or read on your end device. Instead, our web server reports page views to Umami,
          with the details your browser sends to us anyway when you open the page:
        </p>
        <ul class="flex list-disc flex-col gap-2 pl-6">
          <li>
            the page opened, as the route pattern of the website, not as the requested path and
            without attached parameters (without the page title). IDs and the link key of a shared
            list are not reported: a shared list appears as the start page
          </li>
          <li>
            the origin of the referrer URL (protocol, domain and, where applicable, port, without
            path and parameters), if you come from another website and your browser sends it
          </li>
          <li>your browser’s preferred language</li>
          <li>browser type and version and the operating system used (user agent)</li>
          <li>
            IP address, shortened to the network /24 (IPv4) or /48 (IPv6); Umami does not receive
            the full IP address
          </li>
          <li>the host name of this website and the ID of the website at Umami</li>
        </ul>
        <p>
          From the shortened IP address, Umami determines country, region and city. From the
          shortened IP address, user agent, a secret key and the current month, Umami forms a
          pseudonymous identifier to group the page views of one visit; the identifier changes every
          month. Umami does not store the IP address or the full user agent, only the details
          derived from them (country, region, city, browser, operating system) together with the
          pseudonymous identifier. No merging with other data and no identification of individual
          visitors takes place.
        </p>
        <p>
          A view is counted after an HTML page has been delivered successfully. Redirects, error
          pages, the programming interface under /api and files such as scripts and images are not
          counted. Also not recorded are views where your browser sends the signal “Do Not Track”
          (DNT) or “Global Privacy Control” (GPC), views that your browser only preloads, views that
          your browser marks as something other than a page view (for example fetches by a script or
          in an embedded frame), views by bots and requests from private address ranges.
        </p>
        <p>
          The statistics data is automatically deleted after 14 months. It then remains in the
          database backups for up to 15 more days.
        </p>
        <p>
          The processing is based on Art. 6(1)(f) GDPR. We have a legitimate interest in evaluating
          the use of our website statistically in order to improve our offer, without passing data
          of our visitors to third parties. We count to understand how the website is used. We have
          weighed this interest against your rights and interests; the data is limited to what is
          necessary for this. You can object to the processing at any time by turning on “Do Not
          Track” or “Global Privacy Control” in your browser, or by contacting us.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Account and sign in</h3>
        <p>
          Anyone who wants to manage lists can create an account as an owner, as long as
          registration is open. It can be closed. As the sign in name, the form asks for your email
          address. The server does not check the format. The account is secured by a password and a
          code from an authenticator app (TOTP). Without an account, no sign in is possible.
        </p>
        <p>
          We process the data of your account on the basis of Art. 6(1)(b) GDPR, to perform the
          contract about the account you requested.
        </p>
        <p>
          The server stores in the database: the sign in name as you enter it, and a second time in
          lower case so that one address cannot create two accounts, the password only as an
          Argon2id hash and never in plain text, the TOTP secret, a counter of the last code used,
          which prevents a code from being used again, and the time of creation. In addition there
          are an internal account number, a random ID and a flag with which an account can be
          blocked. The flag currently sets nothing. The TOTP secret is stored unencrypted in the
          database.
        </p>
        <p>
          A registration counts as confirmed only with the first valid code. At the next
          registration, the server automatically deletes accounts that were never confirmed, are
          older than 24 hours and have no list. Until then, such an account can exist for longer
          than 24 hours.
        </p>
        <p>
          When you sign in or confirm your registration, the server sets the cookie
          <code>{{ STORAGE.sessionCookie }}</code>. It is technically necessary so that you stay
          signed in. It contains only an ID, cannot be read by scripts of the page (HttpOnly), is
          sent only over HTTPS (Secure), applies only to this domain and has SameSite Lax. It has no
          expiry date and your browser deletes it when you close it. The server ends the session
          after 2 hours without use, after 12 hours at the latest. The session with the ID, the
          account number and the sign in name exists only in the working memory of the server. When
          you sign out, the server removes it and the cookie. A restart of the server ends all
          sessions.
        </p>
        <p>
          The page keeps a CSRF token that the server creates for your session only in working
          memory. It is not stored in the browser.
        </p>
        <p>
          For the routes for registering, confirming and signing in, the server limits attempts
          several times: per address (5 per minute), per sign in name and address (10 in 15 minutes)
          and per sign in name alone (100 per hour). For this it keeps the addresses of the
          connections and the sign in names, these only as a SHA-256 value, up to 100000 entries per
          counter, only in working memory. An entry is removed at the latest at one of the next
          requests after its counter has refilled completely (after about a minute, 15 minutes or an
          hour, depending on the counter), or when the server restarts. The server does not tidy up
          on its own, only when a request arrives.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Sign in through an identity provider</h3>
        <p>
          If the operator has set up an external identity provider (OpenID Connect), the sign in
          page also offers signing in through this provider. Your browser then sends you to the
          provider’s page to sign in. There you enter your data with the provider, not with us. The
          server also calls the provider itself to verify the sign in. It requests the details
          openid, profile and email. The provider’s own privacy policy governs which data the
          provider processes.
        </p>
        <p>
          For this sign in, the server sets the cookie <code>{{ STORAGE.loginCookie }}</code> at the
          start. It is technically necessary, contains a signed state of the sign in (check values
          against forgery and replay), cannot be read by scripts of the page (HttpOnly), is sent
          only over HTTPS (Secure), applies only to this domain and has SameSite Lax. It has no
          expiry date, the server accepts it for 10 minutes at most and removes it as soon as the
          provider sends you back. After that the server sets the cookie
          <code>{{ STORAGE.sessionCookie }}</code> as described above.
        </p>
        <p>
          When an identity signs in for the first time, the server creates an account for it only if
          registration is open. If it is closed, the sign in is rejected and nothing is stored. For
          such an account, the server stores in the database the issuer of the provider, the ID of
          your identity at the provider (subject) and the time of the link, together with an
          internal account number, a random ID and a user name of the form owner-number. The server
          does not store your email address and your name from the provider in the database. The
          match is made by issuer and subject alone, never by email address. We process the data on
          the basis of Art. 6(1)(b) GDPR. It is deleted with the account.
        </p>
        <p>
          For this sign in, the session in the server’s working memory additionally contains the
          user name or, if it is missing, the email address that the provider sends, and the
          provider’s ID token. The ID token serves only to tell the provider, when you sign out,
          which sign in ends. It reaches your browser only when you sign out, as part of the
          provider’s sign out address (parameter id_token_hint). Your browser sends it to the
          provider’s sign out page, if the provider has one, and we do not store it there. When you
          sign out, the server removes the session. Signing out at the provider itself is the
          provider’s responsibility.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Content of your account</h3>
        <p>
          With an account you can create lists and wishes. The server stores them in the database
          until you delete them. A list consists of: title, occasion, date of the event, greeting
          text, the flag whether it is archived, and the time of creation and last change. A wish
          consists of: title, description, web address, address of a picture, shop, price with
          currency, priority, quantity, the position in the list, the flag whether it is archived,
          and the time of creation and last change. You enter this information yourself or take it
          from the import of a product link that you trigger yourself (see below).
        </p>
        <p>
          The row of your account in the database also contains a user name of the form
          owner-number, which is assigned without your sign in data, and the time of last use. The
          session in working memory additionally contains the time it was issued, last used and
          expires.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Import of a product link</h3>
        <p>
          If you import a product link in the wish form, the server fetches this link, and only this
          one. If the shop redirects to another address, the server follows up to three such
          redirects. During the fetch the server sends neither cookies nor data of your account. The
          shop sees the server’s address, not yours. From the page fetched, the server takes title,
          description, name of the shop, price with currency and the address of a picture. The form
          takes them over only into fields that are still empty. It does not display the picture
          address, it stores it with the wish. Storing happens only when you save the wish. The
          server does not store the page fetched. The server neither fetches nor stores the picture
          itself, it stores only its address.
        </p>
        <p>
          If the fetch fails, the server writes a line to its log with the name of the machine from
          the link (the host) and a rough reason, for example timeout or address not reachable.
          Path, parameters and content of the page are not in it. For these fetches the server also
          counts the requests per account (at most 10 per minute). For this it keeps the account
          number, up to 10000 entries, only in working memory. A restart of the server resets the
          counters.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Pictures for wishes</h3>
        <p>
          If uploading pictures is set up, you can upload a picture from your device for a wish
          (PNG, JPEG, GIF or WebP, at most 5 MiB). The server checks the bytes, stores the picture
          in an object store and delivers it through this website, to you and to the guests of a
          shared list that the wish belongs to (see below). The file name is not stored. The picture
          stays unchanged, so information in the picture itself, such as the place of recording or
          camera data, is kept. The address of a picture from an earlier import is removed on
          upload. The picture stays until you replace or remove it or delete the wish or the list.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">API token for an assistant</h3>
        <p>
          With an account you can create an API token that lets an assistant of your choice read
          your lists and, if you allow it, add, change and remove wishes on them. You can have up to
          10 tokens at a time, such as one per assistant, and a new one revokes no other. The server
          stores in the database the SHA-256 value of the token, never the token itself, the name
          you give it, whether it may only read or also write, the time of creation, the expiry (90
          days unless you choose otherwise) and the time of revocation. The assistant cannot see
          reservations, contributions, comments or the names of guests. A revoked token and its
          records are removed when you create a later token, at the earliest 90 days after the
          revocation. Deleting your account deletes them with it.
        </p>
        <p>
          The server records every tool call of a valid token: the time, the token, the name of the
          tool (such as add_item), the number of the list or wish concerned and the outcome (done,
          refused or failed). A request with a revoked or expired token is refused before any tool
          runs. For this the server records the time, the token and the reason (revoked or expired),
          without the token itself. The server makes at most 60 such records per token and minute.
          This record can fail in rare cases, such as under heavy load. A request with a token the
          server does not know leaves no record. The records hold no IP address and no content of a
          wish. They serve to trace what a token did and when it was refused, are not shown in the
          app and are not passed on to third parties.
        </p>
        <p>
          To protect the endpoint, the server counts calls per token (at most 60 per minute) and
          requests with a missing or invalid token per IP address (at most 10 in 15 minutes). These
          counters exist only in the working memory of the server, up to 10000 entries each. A
          restart of the server resets them.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Link for sharing a list</h3>
        <p>
          The owner can create a link for sharing for a list. The link contains a random ID. The
          owner can revoke it at any time and create a new ID, which makes the old one invalid.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Shared lists as a guest</h3>
        <p>
          Anyone who opens the link to a shared list needs no account and has to enter nothing to
          open it. The server shows the list with its wishes: title, occasion, date, greeting text,
          the name of the owner and the details of the wishes. No sign in is needed for this, and a
          signed in session is read on this page only so that the owner of a list is not shown this
          list under their own link.
        </p>
        <p>
          If the owner has uploaded a picture for a wish, the server delivers this picture to anyone
          who knows the link of the list. Fetching a picture sets no cookie and writes nothing to
          the database.
        </p>
        <p>
          So that the server can recognise you on a later visit, it sets the cookie
          <code>{{ STORAGE.guestCookie }}</code> when you open a valid list. It contains only a
          randomly generated key and no detail about you. It cannot be read by scripts of the page
          (HttpOnly), is sent only over HTTPS (Secure), applies only to this domain and has SameSite
          Lax. Its path is /, so one key applies to all shared lists you open with this browser. It
          expires after 365 days, and every successful visit extends it. A link that opens nothing
          sets no cookie. The server passes the key to the database only as a SHA-256 value. You can
          delete the cookie in your browser at any time. The server then sees you as a new guest on
          your next visit, and you can no longer withdraw or delete earlier reservations and
          comments with this browser.
        </p>
        <p>
          If you reserve a wish, the server stores in the database the SHA-256 value of your key,
          the wish, the quantity and the time. The reservation does not ask for a name. Other guests
          of the same list see only that the wish is taken. The owner of the list does not learn
          that something was reserved or by whom, and the answers for the owner contain no detail
          about it. You can release your reservation at any time, and the row is then deleted.
        </p>
        <p>
          If you contribute to a wish, the server stores the SHA-256 value of your key, the wish,
          the amount in cents, the name you give voluntarily and the time. Other guests of the same
          list see the amount and the name. The owner of the list learns neither that contributions
          exist nor their amounts, names or total. As long as the list is open, you can change your
          contribution. You can withdraw it at any time, even when the list is closed. Only the
          withdrawal deletes the row.
        </p>
        <p>
          If you write a comment on a wish, the server stores the text, the name you give
          voluntarily, the time, the wish and the SHA-256 value of your key. Other guests of the
          same list see text, name and time. The owner of the list can read your comment, with the
          name you gave and the time, but without the key and without learning whether you reserved
          a wish. The owner can reply to it. The reply is stored with a reference to your comment
          and shown only to the guest who wrote the comment, not to the other guests. The form
          points this out before you send it. Do not enter anything you do not want to share. You
          can delete your comment with this browser at any time, and the reply to it is then deleted
          as well. Reservations, contributions and comments are also deleted when the owner deletes
          the wish or the list.
        </p>
        <p>
          The processing is based on Art. 6(1)(f) GDPR. We have a legitimate interest in recognising
          guests of a shared list on a later visit and in letting them coordinate wishes and talk
          about them. A link that is unknown, revoked or malformed always leads to the same answer,
          without a hint about the reason.
        </p>
      </div>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Inquiry by email or phone</h3>
        <p>
          If you contact us by email or phone, your inquiry including all personal data arising from
          it (name, phone number, inquiry) is stored and processed by us for the purpose of handling
          your request. We do not pass this data on without your consent.
        </p>
        <p>
          This data is processed on the basis of Art. 6(1)(b) GDPR if your inquiry is related to the
          performance of a contract or is necessary to carry out pre-contractual measures. In all
          other cases the processing is based on our legitimate interest in the effective handling
          of the inquiries addressed to us (Art. 6(1)(f) GDPR) or on your consent (Art. 6(1)(a)
          GDPR) if it was requested; consent can be withdrawn at any time.
        </p>
        <p>
          The data you send us through contact requests remains with us until you ask us to delete
          it, withdraw your consent to storage or the purpose for the data storage no longer applies
          (for example after your request has been handled). Mandatory statutory provisions – in
          particular statutory retention periods – remain unaffected.
        </p>
      </div>
    </section>

    <section class="flex flex-col gap-4">
      <h2 class="text-xl font-semibold text-text">5. Links to other websites</h2>

      <div class="flex flex-col gap-3">
        <h3 class="text-lg font-semibold text-text">Links to other providers</h3>
        <p>
          On this website we ourselves link to no other providers. For a wish, the owner of a list
          can enter a web address, usually that of a shop. It appears in the list as a link, also
          for guests of a shared list. Plugins or other elements of these providers are not embedded
          on our website, so no data is passed to these providers when you visit our website. Only
          when you click such a link does it open in a new tab; from then on the privacy provisions
          of the respective provider apply. The operators of these pages are responsible for their
          content.
        </p>
        <p>
          The links for the phone number and the email address open the phone or mail application of
          your device. This website passes no data in doing so.
        </p>
      </div>
    </section>
  </div>
</template>
