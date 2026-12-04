// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import type { Catalogue } from './catalogue'

/**
 * The German catalogue. It is typed against en.ts: a missing or an extra key
 * fails the type check. It addresses the visitor with "du", like govue's
 * informal texts.
 */
export const de: Catalogue = {
  shell: {
    name: 'Wunschliste',
    home: 'Deine Listen',
    settings: 'Einstellungen',
    skip: 'Zum Inhalt springen',
  },

  auth: {
    loginTitle: 'Anmelden',
    loginLead:
      'Gib deine E-Mail-Adresse, dein Passwort und den Code aus deiner Authenticator-App ein.',
    signupLink: 'Konto anlegen',
    signupTitle: 'Konto anlegen',
    signupLead: 'Für den zweiten Schritt brauchst du eine Authenticator-App.',
    loginLink: 'Ich habe schon ein Konto',
    enrolTitle: 'Authenticator einrichten',
    enrolLead:
      'Füge dieses Geheimnis deiner Authenticator-App hinzu. Gib dann das Passwort und den ersten Code ein, um abzuschließen. Das Geheimnis wird nur einmal angezeigt.',
    signupClosedTitle: 'Die Registrierung ist geschlossen',
    signupClosed: 'Auf dieser Website lassen sich im Moment keine neuen Konten anlegen.',
    signOut: 'Abmelden',
    signOutFailed: 'Du konntest nicht abgemeldet werden',
    signOutFailedText: 'Bitte versuche es noch einmal.',
    // Der zweite Weg hinein, über den Identitätsanbieter des Betreibers. Ein
    // Fehlertext für jeden Grund, wie die eine Antwort des Servers.
    oidcSignIn: 'Mit Single Sign-on anmelden',
    oidcFailed: 'Die Anmeldung hat nicht geklappt',
    oidcFailedText:
      'Die Anmeldung über den Identitätsanbieter ist fehlgeschlagen. Versuche es noch einmal oder nutze dein eigenes Konto.',
    oidcLinked: 'Identität verknüpft',
    oidcLinkedText: 'Du kannst dich jetzt auch mit deinem Identitätsanbieter anmelden.',
    oidcLinkFailed: 'Die Identität wurde nicht verknüpft',
    oidcLinkFailedText:
      'Sie ließ sich deinem Konto nicht hinzufügen. Bitte versuche es noch einmal.',
  },

  common: {
    save: 'Speichern',
    saving: 'Wird gespeichert',
    cancel: 'Abbrechen',
    delete: 'Löschen',
    edit: 'Bearbeiten',
    back: 'Zurück',
    loading: 'Wird geladen',
    archive: 'Archivieren',
    unarchive: 'Zurückholen',
    retry: 'Noch einmal versuchen',
    optional: 'optional',
  },

  errors: {
    loadTitle: 'Das ließ sich nicht laden',
    signedOutTitle: 'Du bist nicht angemeldet',
    notFoundTitle: 'Nicht gefunden',
    generic: 'Etwas ist schiefgegangen. Bitte versuche es noch einmal.',
    saveFailed: 'Die Änderungen wurden nicht gespeichert',
    actionFailed: 'Das hat nicht geklappt',
  },

  apiErrors: {
    invalid_argument: 'Manche Eingaben sind nicht gültig. Prüfe sie und versuche es noch einmal.',
    unauthenticated: 'Melde dich an, um deine Listen zu sehen.',
    permission_denied: 'Diese Seite ist veraltet. Lade sie neu und versuche es noch einmal.',
    not_found: 'Diese Liste oder dieser Wunsch existiert nicht oder gehört dir nicht.',
    conflict:
      'Die Daten haben sich inzwischen geändert. Lade die Seite neu und versuche es noch einmal.',
    too_many_requests: 'Zu viele Anfragen. Warte einen Moment und versuche es noch einmal.',
    request_too_large: 'Die Anfrage war zu groß.',
    unsupported_media_type:
      'Der Server konnte die Anfrage nicht lesen. Lade die Seite neu und versuche es noch einmal.',
    unavailable: 'Der Dienst ist im Moment nicht erreichbar. Versuche es gleich noch einmal.',
    internal: 'Auf dem Server ist etwas schiefgegangen. Bitte versuche es noch einmal.',
    network: 'Der Server war nicht erreichbar. Prüfe deine Verbindung und versuche es noch einmal.',
    timeout: 'Der Server hat zu lange nicht geantwortet. Versuche es noch einmal.',
  },

  dashboard: {
    title: 'Deine Listen',
    lead: 'Eine Liste pro Anlass.',
    newList: 'Neue Liste',
    showArchived: 'Archivierte Listen anzeigen',
    emptyTitle: 'Noch keine Listen',
    emptyText: 'Lege eine Liste für einen Geburtstag, eine Hochzeit oder einen anderen Anlass an.',
    archivedBadge: 'Archiviert',
    sharedBadge: 'Geteilt',
    wishCountOne: '1 Wunsch',
    wishCountMany: '{n} Wünsche',
    on: 'Am {date}',
    openList: '{title} öffnen',
  },

  list: {
    addWish: 'Wunsch hinzufügen',
    editList: 'Liste bearbeiten',
    archiveList: 'Liste archivieren',
    unarchiveList: 'Liste zurückholen',
    deleteList: 'Liste löschen',
    showArchived: 'Archivierte Wünsche anzeigen',
    emptyTitle: 'Noch keine Wünsche',
    emptyText: 'Füge den ersten Wunsch zu dieser Liste hinzu.',
    archivedBadge: 'Archivierte Liste',
    wishesHeading: 'Wünsche',
    deleteTitle: 'Diese Liste löschen?',
    deleteText: 'Die Liste und alle ihre Wünsche werden endgültig entfernt.',
    deleted: 'Liste gelöscht',
    archived: 'Liste archiviert',
    unarchived: 'Liste zurückgeholt',
    guestsClosed: 'Gäste können von dieser Liste keine Wünsche übernehmen.',
    shareHeading: 'Gästelink',
    shareText: 'Wer diesen Link hat, kann die Liste lesen. Gäste brauchen kein Konto.',
    shareCreate: 'Gästelink erstellen',
    shareNew: 'Neuen Link erstellen',
    shareRevoke: 'Link widerrufen',
    shareCopy: 'Link kopieren',
    shareLinkLabel: 'Gästelink',
    shareCreated: 'Gästelink erstellt',
    shareRotated: 'Neuer Gästelink erstellt, der alte funktioniert nicht mehr',
    shareRevoked: 'Gästelink widerrufen',
    shareCopied: 'Link kopiert',
    shareCopyFailed: 'Der Link ließ sich nicht kopieren. Markiere ihn und kopiere ihn von Hand.',
  },

  guest: {
    notFoundTitle: 'Diese Liste ist nicht verfügbar',
    notFound: 'Der Link ist nicht mehr gültig, oder er war es nie.',
    from: 'Eine Liste von {name}',
    returning: 'Schön, dass du wieder da bist.',
    wishesHeading: 'Wünsche',
    emptyTitle: 'Noch keine Wünsche',
    emptyText: 'Die Besitzerin oder der Besitzer hat dieser Liste noch keinen Wunsch hinzugefügt.',
    open: 'Noch {n} offen',
    taken: 'Alles vergeben',
    mine: 'Du hast einen Teil davon übernommen',
    closed: 'Diese Liste ist geschlossen: Wünsche lassen sich nicht mehr übernehmen.',
    reserve: 'Diesen Wunsch übernehmen',
    release: 'Wieder freigeben',
    change: 'Anzahl ändern',
    quantity: 'Wie viele übernimmst du?',
    pledgesHeading: 'Beiträge',
    noPledges: 'Noch niemand hat sich beteiligt.',
    pledgeSummary: '{pledged} von {target} zugesagt',
    pledgeSummaryNoTarget: '{pledged} zugesagt',
    pledgeNameFor: '{name} hat {amount} zugesagt',
    pledgeAmount: 'Dein Betrag',
    pledgeAmountHint:
      'Zum Beispiel 25,00. Du kannst ihn ändern, solange die Liste offen ist, und jederzeit zurücknehmen.',
    pledgeName: 'Dein Name',
    pledgeNameHint:
      'Andere Gäste sehen deinen Namen und deinen Betrag. Lass den Namen leer, um anonym zu bleiben. Die Besitzerin oder der Besitzer sieht nichts davon.',
    pledgeSend: 'Beteiligen',
    pledgeChange: 'Meinen Betrag ändern',
    pledgeWithdraw: 'Meinen Beitrag zurücknehmen',
    pledgedToast: 'Beitrag gespeichert',
    withdrawnToast: 'Beitrag zurückgenommen',
    pledgeOver:
      'Die Beiträge liegen zusammen {over} über dem Preis. Das ist erlaubt, die Beträge bleiben wie sie sind.',
    pledgeOverTyped:
      'Mit diesem Betrag liegen die Beiträge zusammen {over} über dem Preis. Das ist erlaubt.',
    takenNote: 'Jemand hat diesen Wunsch ganz übernommen.',
    reservedToast: 'Wunsch übernommen',
    releasedToast: 'Wunsch freigegeben',
    commentsHeading: 'Kommentare',
    noComments: 'Noch keine Kommentare.',
    commentBody: 'Dein Kommentar',
    commentAuthor: 'Dein Name',
    commentAuthorHint:
      'Die Besitzerin oder der Besitzer und andere Gäste sehen ihn. Lass das Feld leer, um anonym zu bleiben.',
    commentWarning:
      'Achtung: Die Besitzerin oder der Besitzer der Liste kann diesen Kommentar lesen.',
    commentNote:
      'Andere Gäste können ihn auch lesen. Nur du siehst die Antwort der Besitzerin oder des Besitzers.',
    fromOwner: 'Die Besitzerin oder der Besitzer',
    commentSend: 'Kommentar senden',
    commentDelete: 'Kommentar löschen',
    commentDeleteFor: 'Kommentar von {name} löschen',
    commentPosted: 'Kommentar gesendet',
    commentDeleted: 'Kommentar gelöscht',
    anonymous: 'Ein Gast',
    you: 'Du',
    actionFailed: 'Das hat nicht geklappt',
    gone: 'Diese Liste oder dieser Wunsch ist nicht mehr verfügbar.',
    reasons: {
      taken: 'Jemand anderes hat diesen Wunsch in der Zwischenzeit übernommen.',
      closed: 'Diese Liste ist geschlossen: Wünsche lassen sich nicht mehr übernehmen.',
      has_pledge:
        'Gäste beteiligen sich an diesem Wunsch, deshalb lässt er sich nicht übernehmen. Du kannst dich auch beteiligen.',
      has_reservation:
        'Jemand hat diesen Wunsch übernommen, deshalb kann sich niemand daran beteiligen.',
      comment_limit:
        'Du hast schon viele Kommentare auf dieser Liste geschrieben. Versuche es später noch einmal.',
    },
  },

  wish: {
    archivedBadge: 'Archiviert',
    mostWanted: 'Ganz oben',
    idea: 'Idee',
    quantity: 'Gewünscht: {n}',
    visit: 'Link öffnen',
    moveUp: 'Nach oben',
    moveDown: 'Nach unten',
    moveToList: 'In eine andere Liste verschieben',
    moveTitle: 'In eine andere Liste verschieben',
    moveText: 'Der Wunsch kommt ans Ende der Liste, die du wählst.',
    moveTarget: 'Liste',
    moveConfirm: 'Verschieben',
    moveNoLists: 'Du hast keine andere Liste, in die sich dieser Wunsch verschieben ließe.',
    moved: 'Wunsch verschoben',
    archive: 'Archivieren',
    unarchive: 'Zurückholen',
    archived: 'Wunsch archiviert',
    unarchived: 'Wunsch zurückgeholt',
    deleteTitle: 'Diesen Wunsch löschen?',
    deleteText: 'Der Wunsch wird endgültig entfernt.',
    deleted: 'Wunsch gelöscht',
    forWish: '{action}: {title}',
    pictureAlt: 'Bild zu {title}',
    comments: 'Kommentare',
    commentsHide: 'Kommentare ausblenden',
    commentsHeading: 'Kommentare zu diesem Wunsch',
    commentsNote:
      'Du liest, was Gäste geschrieben haben, und den Namen, den sie gewählt haben. Du siehst nie, wer welchen Wunsch übernommen hat. Die Gäste wissen, dass du ihre Kommentare lesen kannst.',
    commentsEmpty: 'Zu diesem Wunsch gibt es noch keine Kommentare.',
    commentsFailed: 'Die Kommentare konnten nicht geladen werden',
    commentFrom: 'Von {name}',
    commentAnonymous: 'Ein Gast',
    yourAnswer: 'Du hast geantwortet',
    replyLabel: 'Deine Antwort',
    replyHint: 'Nur der Gast, der diesen Kommentar geschrieben hat, sieht deine Antwort.',
    replySend: 'Antwort senden',
    replySent: 'Antwort gesendet',
  },

  listForm: {
    newTitle: 'Neue Liste',
    editTitle: 'Liste bearbeiten',
    created: 'Liste angelegt',
    saved: 'Liste gespeichert',
    reserveOpen: 'Gäste dürfen Wünsche dieser Liste übernehmen',
    reserveOpenHint: 'Schalte das aus, um die Liste für Gäste zu schließen.',
  },

  wishForm: {
    newTitle: 'Neuer Wunsch',
    editTitle: 'Wunsch bearbeiten',
    created: 'Wunsch hinzugefügt',
    saved: 'Wunsch gespeichert',
    priorityIdea: 'Eine Idee',
    priorityNormal: 'Normal',
    priorityMost: 'Ganz oben',
    importLink: 'Aus dem Link ausfüllen',
    importing: 'Die Seite wird gelesen',
    importNeedsLink: 'Gib zuerst eine Webadresse ein, die mit http:// oder https:// beginnt.',
    importDone: 'Aus der Seite ausgefüllt',
    importDoneMessage: 'Leere Felder wurden ausgefüllt. Prüfe sie, bevor du speicherst.',
    importNothing: 'Auf dieser Seite wurde nichts gefunden',
    importNothingNew: 'Nichts Neues zum Ausfüllen',
    importNothingNewMessage:
      'Aus dieser Seite hat kein leeres Feld einen Wert bekommen. Felder mit Text blieben unverändert.',
    importFailed: 'Die Seite ließ sich nicht lesen',
    picture: 'Bild',
    pictureHint:
      'PNG, JPEG, GIF oder WebP, bis 5 MB. Das Bild wird auf dieser Website gespeichert. Du und die Gäste einer geteilten Liste können es sehen.',
    pictureAfterSave: 'Speichere zuerst den Wunsch. Danach kannst du ein Bild hinzufügen.',
    pictureWorking: 'Das Bild wird bearbeitet',
    pictureRemove: 'Bild entfernen',
    pictureSaved: 'Bild gespeichert',
    pictureRemoved: 'Bild entfernt',
    pictureTooLarge: 'Das Bild ist zu groß. Die Grenze liegt bei 5 MB.',
    pictureInvalid: 'Diese Datei ist kein unterstütztes Bild. Nimm PNG, JPEG, GIF oder WebP.',
    pictureEmpty: 'Diese Datei ist leer.',
    pictureUnavailable:
      'Das Bild ließ sich nicht speichern. Diese Website speichert vielleicht keine Bilder, oder der Wunsch ist weg.',
    importReasons: {
      unreachable:
        'Der Server konnte diese Adresse nicht erreichen. Prüfe den Link oder fülle den Wunsch von Hand aus.',
      timeout:
        'Der Shop hat zu lange nicht geantwortet. Versuche es noch einmal oder fülle den Wunsch von Hand aus.',
      status:
        'Der Shop hat die Seite nicht herausgegeben, vielleicht weil er automatische Abrufe sperrt. Fülle den Wunsch von Hand aus.',
      not_a_page:
        'Diese Adresse ist keine Webseite. Prüfe den Link oder fülle den Wunsch von Hand aus.',
      nothing_found:
        'Auf der Seite steht nichts, was der Import nutzen könnte: kein Titel, kein Preis, kein Bild. Fülle den Wunsch von Hand aus.',
      failed: 'Der Import hat nicht geklappt. Fülle den Wunsch von Hand aus.',
    },
  },

  settings: {
    title: 'Einstellungen',
    lead: 'Verbinde einen KI-Assistenten mit deinen Wunschlisten.',
    tools: {
      list_wishlists: 'Listet deine Wunschlisten mit der Zahl der Wünsche je Liste auf.',
      list_items: 'Liest die Wünsche einer Liste.',
      add_item: 'Fügt einer Liste einen Wunsch hinzu.',
      change_item: 'Ändert Felder eines Wunsches.',
      remove_item: 'Entfernt einen Wunsch endgültig.',
    },
    scopes: {
      read: { label: 'Lesen', description: 'Listet und liest deine Wunschlisten und Wünsche.' },
      write: {
        label: 'Schreiben',
        description: 'Liest und fügt Wünsche außerdem hinzu, ändert und entfernt sie.',
      },
    },
    reasonTitle: 'Das Token wurde nicht angelegt',
    reasons: {
      token_limit:
        'Du hast {n} Token, die nicht widerrufen sind, abgelaufene eingerechnet. Widerrufe eines und lege dann das neue Token an.',
    },
    expiredTitle: 'Abgelaufene Token',
    expiredText:
      'Ein abgelaufenes Token öffnet den Endpunkt nicht mehr, zählt aber zum Limit von {n}, bis du es widerrufst.',
    expiredBadge: 'Abgelaufen',
    expiredOn: 'Abgelaufen am {date}',
    revoke: 'Widerrufen',
    revokeFor: '{name} widerrufen',
    revokeTitle: 'Dieses Token widerrufen?',
    revokeText: 'Es wird aus deinem Konto entfernt und lässt sich nicht mehr verwenden.',
    revokeConfirm: 'Token widerrufen',
    revoked: 'Token widerrufen',
    minted: 'Token angelegt',
  },

  fields: {
    title: 'Titel',
    occasion: 'Anlass',
    greeting: 'Begrüßung',
    greetingHint: 'Wird Gästen über der Liste angezeigt.',
    event_date: 'Datum',
    eventDateHint: 'Format: 2030-05-01',
    description: 'Beschreibung',
    url: 'Link',
    urlHint: 'Eine Webadresse, die mit http:// oder https:// beginnt',
    shop: 'Shop',
    price: 'Preis',
    priceHint: 'Zum Beispiel 19,90',
    currency: 'Währung',
    currencyHint: 'Drei Buchstaben, zum Beispiel EUR',
    priority: 'Wichtigkeit',
    quantity: 'Wie viele',
  },

  fieldErrors: {
    required: 'Dieses Feld ist erforderlich.',
    too_long: 'Dieser Text ist zu lang.',
    invalid: 'Dieser Wert ist nicht gültig.',
  },
}
