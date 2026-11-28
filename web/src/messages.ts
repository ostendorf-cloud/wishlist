// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import type { FieldErrorCode, ListField, PreviewReason, WishField } from './api/types'

/**
 * Every string the owner sees, in one place, in English. Issue 10 moves this
 * module into the language layer and adds German: no view holds a literal text.
 * Functions are the strings with a number or a name in them.
 */
export const messages = {
  app: {
    name: 'Wishlist',
    home: 'Your lists',
    skip: 'Skip to content',
  },

  auth: {
    loginTitle: 'Sign in',
    loginLead: 'Use your email address, your password and the code from your authenticator app.',
    signupLink: 'Create an account',
    signupTitle: 'Create an account',
    signupLead: 'You need an authenticator app for the second step.',
    loginLink: 'I already have an account',
    enrolTitle: 'Set up your authenticator',
    enrolLead:
      'Add this secret to your authenticator app, then enter the password and the first code to finish. The secret is shown once.',
    signupClosedTitle: 'Registration is closed',
    signupClosed: 'New accounts cannot be created on this site right now.',
    signOut: 'Sign out',
    signOutFailed: 'You could not be signed out',
    signOutFailedText: 'Please try again.',
    // The second way in, through the identity provider of the operator. One
    // failure text for every reason, like the server's one answer.
    oidcSignIn: 'Sign in with single sign on',
    oidcFailed: 'Sign in did not work',
    oidcFailedText:
      'The sign in through the identity provider failed. Try again, or use your own account.',
    oidcLinked: 'Identity linked',
    oidcLinkedText: 'You can now sign in with your identity provider too.',
    oidcLinkFailed: 'The identity was not linked',
    oidcLinkFailedText: 'It could not be added to your account. Please try again.',
  },

  common: {
    save: 'Save',
    saving: 'Saving',
    cancel: 'Cancel',
    delete: 'Delete',
    edit: 'Edit',
    back: 'Back',
    loading: 'Loading',
    archive: 'Archive',
    unarchive: 'Unarchive',
    retry: 'Try again',
    optional: 'optional',
  },

  errors: {
    loadTitle: 'This could not be loaded',
    signedOutTitle: 'You are not signed in',
    signedOut: 'Sign in to see your lists.',
    notFoundTitle: 'Not found',
    notFound: 'This list or wish does not exist, or it is not yours.',
    generic: 'Something went wrong. Please try again.',
    saveFailed: 'The changes were not saved',
    actionFailed: 'That did not work',
  },

  dashboard: {
    title: 'Your lists',
    lead: 'One list per occasion.',
    newList: 'New list',
    showArchived: 'Show archived lists',
    emptyTitle: 'No lists yet',
    emptyText: 'Create a list for a birthday, a wedding or any other occasion.',
    archivedBadge: 'Archived',
    sharedBadge: 'Shared',
    wishCount: (n: number) => (n === 1 ? '1 wish' : `${n} wishes`),
    on: (date: string) => `On ${date}`,
    openList: (title: string) => `Open ${title}`,
  },

  list: {
    addWish: 'Add wish',
    editList: 'Edit list',
    archiveList: 'Archive list',
    unarchiveList: 'Unarchive list',
    deleteList: 'Delete list',
    showArchived: 'Show archived wishes',
    emptyTitle: 'No wishes yet',
    emptyText: 'Add the first wish to this list.',
    archivedBadge: 'Archived list',
    wishesHeading: 'Wishes',
    deleteTitle: 'Delete this list?',
    deleteText: 'The list and all of its wishes are removed for good.',
    deleted: 'List deleted',
    archived: 'List archived',
    unarchived: 'List unarchived',
    guestsClosed: 'Guests cannot take wishes from this list.',
    shareHeading: 'Guest link',
    shareText: 'Anyone with this link can read the list. Guests need no account.',
    shareCreate: 'Create guest link',
    shareNew: 'Create a new link',
    shareRevoke: 'Revoke link',
    shareCopy: 'Copy link',
    shareLinkLabel: 'Guest link',
    shareCreated: 'Guest link created',
    shareRotated: 'New guest link created, the old one no longer works',
    shareRevoked: 'Guest link revoked',
    shareCopied: 'Link copied',
    shareCopyFailed: 'The link could not be copied. Select it and copy it by hand.',
  },

  guest: {
    notFoundTitle: 'This list is not available',
    notFound: 'The link is not valid any more, or it never was.',
    from: (name: string) => `A list by ${name}`,
    returning: 'Welcome back.',
    wishesHeading: 'Wishes',
    emptyTitle: 'No wishes yet',
    emptyText: 'The owner has not added a wish to this list yet.',
    open: (n: number) => `${n} still open`,
    taken: 'All taken',
    mine: 'You took a part of this',
    closed: 'This list is closed: wishes cannot be taken any more.',
  },

  wish: {
    archivedBadge: 'Archived',
    groupGift: 'Group gift',
    mostWanted: 'Most wanted',
    idea: 'Idea',
    quantity: (n: number) => `Wanted: ${n}`,
    visit: 'Open the link',
    moveUp: 'Move up',
    moveDown: 'Move down',
    moveToList: 'Move to another list',
    moveTitle: 'Move to another list',
    moveText: 'The wish goes to the end of the list you pick.',
    moveTarget: 'List',
    moveConfirm: 'Move',
    moveNoLists: 'You have no other list to move this wish to.',
    moved: 'Wish moved',
    archive: 'Archive',
    unarchive: 'Unarchive',
    archived: 'Wish archived',
    unarchived: 'Wish unarchived',
    deleteTitle: 'Delete this wish?',
    deleteText: 'The wish is removed for good.',
    deleted: 'Wish deleted',
    // The accessible name of a button on a wish: its visible text first, so the
    // name contains what is on screen, then the wish it acts on.
    forWish: (action: string, title: string) => `${action}: ${title}`,
  },

  listForm: {
    newTitle: 'New list',
    editTitle: 'Edit list',
    created: 'List created',
    saved: 'List saved',
    reserveOpen: 'Guests can take wishes from this list',
    reserveOpenHint: 'Turn this off to close the list for guests.',
  },

  wishForm: {
    newTitle: 'New wish',
    editTitle: 'Edit wish',
    created: 'Wish added',
    saved: 'Wish saved',
    groupGift: 'Group gift',
    groupGiftHint: 'Several guests can chip in for this wish.',
    priorityIdea: 'An idea',
    priorityNormal: 'Normal',
    priorityMost: 'Most wanted',
    importLink: 'Fill in from the link',
    importing: 'Reading the page',
    importNeedsLink: 'Enter a web address starting with http:// or https:// first.',
    importDone: 'Filled in from the page',
    importDoneMessage: 'Empty fields were filled in. Check them before you save.',
    importNothing: 'Nothing found on that page',
    // The page had data, but no empty field got a value from it: a preview that
    // holds only the hidden picture address, or one whose fields were all filled.
    importNothingNew: 'Nothing new to fill in',
    importNothingNewMessage:
      'No empty field got a value from that page. Fields that already hold text were left as they are.',
    importFailed: 'Could not read that page',
    // One text per reason of the server's closed set. nothing_found is the
    // page that was read and held nothing usable: it keeps importNothing as
    // its title.
    importReasons: {
      unreachable:
        'The server could not reach that address. Check the link, or fill in the wish by hand.',
      timeout: 'The shop took too long to answer. Try again, or fill in the wish by hand.',
      status:
        'The shop did not give out that page, maybe because it blocks automatic requests. Fill in the wish by hand.',
      not_a_page: 'That address is not a web page. Check the link, or fill in the wish by hand.',
      nothing_found:
        'The page has no title, price or picture the import could use. Fill in the wish by hand.',
      failed: 'The import did not work. Fill in the wish by hand.',
    } satisfies Record<PreviewReason, string>,
  },

  fields: {
    title: 'Title',
    occasion: 'Occasion',
    greeting: 'Greeting',
    greetingHint: 'Shown to guests above the list.',
    event_date: 'Date',
    eventDateHint: 'Format: 2030-05-01',
    description: 'Description',
    url: 'Link',
    urlHint: 'A web address starting with http:// or https://',
    shop: 'Shop',
    price: 'Price',
    priceHint: 'For example 19.90',
    currency: 'Currency',
    currencyHint: 'Three letters, for example EUR',
    priority: 'Priority',
    quantity: 'How many',
  } satisfies Record<
    | ListField
    | WishField
    | 'greetingHint'
    | 'eventDateHint'
    | 'priceHint'
    | 'currencyHint'
    | 'urlHint',
    string
  >,

  fieldErrors: {
    required: 'This field is required.',
    too_long: 'This text is too long.',
    invalid: 'This value is not valid.',
  } satisfies Record<FieldErrorCode, string>,
} as const

/** The words for an error code the server or a client check put under a field. */
export function fieldError(code: string | undefined): string | undefined {
  if (!code) {
    return undefined
  }
  return code in messages.fieldErrors
    ? messages.fieldErrors[code as FieldErrorCode]
    : messages.errors.generic
}

/**
 * The words for a reason an import found nothing. A reason this build does not
 * know, from a newer server, gets the text of a failed import.
 */
export function importReason(reason: string): string {
  return reason in messages.wishForm.importReasons
    ? messages.wishForm.importReasons[reason as PreviewReason]
    : messages.wishForm.importReasons.failed
}
