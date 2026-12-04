// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import type { FieldErrorCode, ListField, PreviewReason, WishField } from '../api/types'

/**
 * Every string the owner and a guest see, in English. It is the reference catalogue: de.ts
 * is typed against its shape, so a key missing there fails the type check. A
 * value with a name in it is a template: {n} and {title} are filled in by the
 * language layer. No view holds a literal text.
 */
export const en = {
  shell: {
    name: 'Wishlist',
    home: 'Your lists',
    settings: 'Settings',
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
    notFoundTitle: 'Not found',
    generic: 'Something went wrong. Please try again.',
    saveFailed: 'The changes were not saved',
    actionFailed: 'That did not work',
  },

  // One text per code of an API error or of the client's own transport errors.
  // The codes are the stable keys of web/src/api/codes.json, never a sentence
  // of the server: a test fails when a code has no entry here or in de.ts.
  apiErrors: {
    invalid_argument: 'Some of your input is not valid. Check it and try again.',
    unauthenticated: 'Sign in to see your lists.',
    permission_denied: 'This page is out of date. Reload it and try again.',
    not_found: 'This list or wish does not exist, or it is not yours.',
    conflict: 'The data changed in the meantime. Reload the page and try again.',
    too_many_requests: 'Too many requests. Wait a moment and try again.',
    request_too_large: 'That request was too large.',
    unsupported_media_type:
      'The server could not read that request. Reload the page and try again.',
    unavailable: 'The service is not available right now. Try again in a moment.',
    internal: 'Something went wrong on the server. Please try again.',
    network: 'The server could not be reached. Check your connection and try again.',
    timeout: 'The server took too long to answer. Try again.',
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
    wishCountOne: '1 wish',
    wishCountMany: '{n} wishes',
    on: 'On {date}',
    openList: 'Open {title}',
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
    from: 'A list by {name}',
    returning: 'Welcome back.',
    wishesHeading: 'Wishes',
    emptyTitle: 'No wishes yet',
    emptyText: 'The owner has not added a wish to this list yet.',
    open: '{n} still open',
    taken: 'All taken',
    mine: 'You took a part of this',
    closed: 'This list is closed: wishes cannot be taken any more.',
    reserve: 'Take this wish',
    release: 'Give it back',
    change: 'Change how many',
    quantity: 'How many do you take?',
    pledgesHeading: 'Pledges',
    noPledges: 'Nobody has chipped in yet.',
    pledgeSummary: '{pledged} pledged of {target}',
    pledgeSummaryNoTarget: '{pledged} pledged',
    pledgeNameFor: '{name} pledged {amount}',
    pledgeAmount: 'Your amount',
    pledgeAmountHint:
      'For example 25.00. You can change it while the list is open and withdraw it at any time.',
    pledgeName: 'Your name',
    pledgeNameHint:
      'Other guests see your name and amount. Leave the name empty to stay anonymous. The owner sees nothing of it.',
    pledgeSend: 'Chip in',
    pledgeChange: 'Change my amount',
    pledgeWithdraw: 'Withdraw my pledge',
    pledgedToast: 'Pledge saved',
    withdrawnToast: 'Pledge withdrawn',
    pledgeOver:
      'The pledges add up to {over} more than the price. That is allowed, the amounts stay as they are.',
    pledgeOverTyped:
      'With this amount the pledges add up to {over} more than the price. That is allowed.',
    takenNote: 'Someone has taken all of this wish.',
    reservedToast: 'Wish taken',
    releasedToast: 'Wish given back',
    commentsHeading: 'Comments',
    noComments: 'No comments yet.',
    commentBody: 'Your comment',
    commentAuthor: 'Your name',
    commentAuthorHint: 'The owner and other guests see it. Leave it empty to stay anonymous.',
    commentWarning: 'Warning: the owner of the list can read this comment.',
    commentNote: 'Other guests can read it too. Only you see the answer of the owner.',
    fromOwner: 'The owner',
    commentSend: 'Post comment',
    commentDelete: 'Delete comment',
    commentDeleteFor: 'Delete the comment of {name}',
    commentPosted: 'Comment posted',
    commentDeleted: 'Comment deleted',
    anonymous: 'A guest',
    you: 'You',
    actionFailed: 'That did not work',
    gone: 'This list or wish is not available any more.',
    reasons: {
      taken: 'Someone else took this wish in the meantime.',
      closed: 'This list is closed: wishes cannot be taken any more.',
      has_pledge:
        'Guests are chipping in for this wish, so it cannot be reserved. You can chip in too.',
      has_reservation: 'Someone has reserved this wish, so nobody can chip in for it.',
      comment_limit: 'You have written many comments on this list. Please try again later.',
    },
  },

  wish: {
    archivedBadge: 'Archived',
    mostWanted: 'Most wanted',
    idea: 'Idea',
    quantity: 'Wanted: {n}',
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
    forWish: '{action}: {title}',
    // The alternative text of a wish's picture. The owner wrote the title, and the
    // picture itself has no description.
    pictureAlt: 'Picture of {title}',
    comments: 'Comments',
    commentsHide: 'Hide comments',
    commentsHeading: 'Comments on this wish',
    commentsNote:
      'You read what guests wrote and the name they chose. You never see who took which wish. Guests know that you can read their comments.',
    commentsEmpty: 'No comments on this wish yet.',
    commentsFailed: 'The comments could not be loaded',
    commentFrom: 'From {name}',
    commentAnonymous: 'A guest',
    yourAnswer: 'You answered',
    replyLabel: 'Your answer',
    replyHint: 'Only the guest who wrote this comment sees your answer.',
    replySend: 'Send answer',
    replySent: 'Answer sent',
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
    picture: 'Picture',
    pictureHint:
      'PNG, JPEG, GIF or WebP, up to 5 MB. The picture is stored on this site. You and the guests of a shared list can see it.',
    pictureAfterSave: 'Save the wish first. Then you can add a picture.',
    pictureWorking: 'Working on the picture',
    pictureRemove: 'Remove the picture',
    pictureSaved: 'Picture saved',
    pictureRemoved: 'Picture removed',
    pictureTooLarge: 'That picture is too large. The limit is 5 MB.',
    pictureInvalid: 'That file is not a supported picture. Use PNG, JPEG, GIF or WebP.',
    pictureEmpty: 'That file is empty.',
    pictureUnavailable:
      'The picture could not be stored. This site may not store pictures, or the wish is gone.',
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

  // The settings page: the MCP access of the owner's account. The texts of the
  // card itself (endpoint, token list, mint form, secret) are govue's.
  settings: {
    title: 'Settings',
    lead: 'Connect an AI assistant to your wish lists.',
    tools: {
      list_wishlists: 'Lists your wish lists with the number of wishes in each.',
      list_items: 'Reads the wishes of one list.',
      add_item: 'Adds a wish to a list.',
      change_item: 'Changes fields of one wish.',
      remove_item: 'Removes one wish for good.',
    },
    scopes: {
      read: { label: 'Read', description: 'Lists and reads your wish lists and wishes.' },
      write: {
        label: 'Write',
        description: 'Reads, and also adds, changes and removes wishes.',
      },
    },
    // The reasons of a refused mint, by the key the server sends in details.reason.
    reasonTitle: 'The token was not created',
    reasons: {
      token_limit:
        'You hold {n} tokens that are not revoked, expired ones included. Revoke one, then create the new token.',
    },
    expiredTitle: 'Expired tokens',
    expiredText:
      'An expired token no longer opens the endpoint, but it counts toward the limit of {n} until you revoke it.',
    expiredBadge: 'Expired',
    expiredOn: 'Expired {date}',
    revoke: 'Revoke',
    revokeFor: 'Revoke {name}',
    revokeTitle: 'Revoke this token?',
    revokeText: 'It is removed from your account and cannot be used again.',
    revokeConfirm: 'Revoke token',
    revoked: 'Token revoked',
    minted: 'Token created',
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
}
