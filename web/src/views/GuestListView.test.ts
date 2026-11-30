// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import userEvent from '@testing-library/user-event'
import { screen, waitFor, within } from '@testing-library/vue'
import { describe, expect, it } from 'vitest'

import { de } from '../i18n/de'
import { en } from '../i18n/en'
import {
  aGuestComment,
  aGuestList,
  aGuestPledge,
  aGuestWish,
  apiError,
  fakeApi,
  fakeAuth,
  fakeGuestApi,
  notFound,
  renderApp,
} from '../testing'

const token = 'a'.repeat(32)

/** The failure message of a wish. The toast region is an empty alert too, so skip it. */
async function failureAlert(): Promise<HTMLElement> {
  return waitFor(() => {
    const filled = screen.getAllByRole('alert').filter((node) => node.textContent?.trim())
    expect(filled).toHaveLength(1)
    return filled[0]
  })
}

/** Switches the language of the page with the switch in the header. */
async function switchLanguageTo(code: string): Promise<void> {
  await userEvent.selectOptions(
    within(screen.getByRole('banner')).getByRole('combobox', { name: /Language|Sprache/ }),
    code,
  )
}

describe('GuestListView', () => {
  it('shows the shared list to a visitor with no session', async () => {
    const guestApi = fakeGuestApi({
      list: () =>
        Promise.resolve(
          aGuestList({
            greeting: 'Hello guests',
            wishes: [
              aGuestWish({ title: 'Book', price_cents: 1990, shop: 'Shop' }),
              aGuestWish({ id: 11, title: 'Lamp', quantity: 3, open: 2, mine: true }),
            ],
          }),
        ),
    })
    const owner = fakeApi()
    await renderApp(owner, `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })

    expect(await screen.findByRole('heading', { name: 'Book' })).toBeVisible()
    expect(screen.getByRole('heading', { name: 'Birthday', level: 1 })).toBeVisible()
    expect(screen.getByText('Hello guests')).toBeVisible()
    expect(screen.getByText('A list by Alice')).toBeVisible()
    expect(screen.getByText('Shop · €19.90')).toBeVisible()
    expect(screen.getByText('2 still open')).toBeVisible()
    expect(screen.getByText('You took a part of this')).toBeVisible()
    expect(guestApi.list).toHaveBeenCalledWith(token)
    // A guest page never calls the owner API.
    expect(owner.lists).not.toHaveBeenCalled()
  })

  it('shows the picture of a wish through the share token, never the owner route', async () => {
    const guestApi = fakeGuestApi({
      list: () =>
        Promise.resolve(
          aGuestList({
            wishes: [
              aGuestWish({ id: 10, title: 'Book', has_picture: true }),
              aGuestWish({ id: 11, title: 'Lamp' }),
            ],
          }),
        ),
    })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })

    const image = await screen.findByRole('img', { name: 'Picture of Book' })
    expect(image).toHaveAttribute('src', `/api/v1/guest/lists/${token}/wishes/10/picture`)
    expect(screen.queryByRole('img', { name: 'Picture of Lamp' })).toBeNull()
    expect(screen.getAllByRole('img')).toHaveLength(1)
  })

  it('words the picture in German', async () => {
    const guestApi = fakeGuestApi({
      list: () =>
        Promise.resolve(aGuestList({ wishes: [aGuestWish({ title: 'Book', has_picture: true })] })),
    })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })
    await screen.findByRole('img', { name: 'Picture of Book' })

    await switchLanguageTo('de')

    expect(await screen.findByRole('img', { name: 'Bild zu Book' })).toBeVisible()
  })

  it('shows no owner navigation, even to a visitor who is signed in as an owner', async () => {
    const guestApi = fakeGuestApi({ list: () => Promise.resolve(aGuestList()) })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: true }), { guestApi })

    await screen.findByRole('heading', { name: 'Birthday', level: 1 })
    expect(screen.queryByRole('button', { name: 'Sign out' })).toBeNull()
    expect(within(screen.getByRole('banner')).queryByRole('link')).toBeNull()
  })

  it('greets a guest who is recognised', async () => {
    const guestApi = fakeGuestApi({
      list: () => Promise.resolve(aGuestList({ returning: true })),
    })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })

    expect(await screen.findByText('Welcome back.')).toBeVisible()
  })

  it('says one thing for a link that opens nothing', async () => {
    const guestApi = fakeGuestApi({ list: () => Promise.reject(notFound()) })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })

    expect(await screen.findByText('This list is not available')).toBeVisible()
    expect(screen.getByText('The link is not valid any more, or it never was.')).toBeVisible()
    expect(screen.queryByRole('button', { name: 'Try again' })).toBeNull()
  })

  it('offers a retry on a failure that is not a refusal', async () => {
    const guestApi = fakeGuestApi({
      list: () => Promise.reject(apiError('internal', 500)),
    })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })

    expect(await screen.findByRole('button', { name: 'Try again' })).toBeVisible()
  })
})

describe('what a guest does on a wish', () => {
  async function open(guestApi: ReturnType<typeof fakeGuestApi>): Promise<void> {
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })
    await screen.findByRole('heading', { name: 'Book' })
  }

  it('takes a free wish and reads the list again', async () => {
    const guestApi = fakeGuestApi()
    await open(guestApi)

    await userEvent.click(screen.getByRole('button', { name: en.guest.reserve }))

    await waitFor(() => expect(guestApi.reserve).toHaveBeenCalledWith(token, 10, undefined))
    await waitFor(() => expect(guestApi.list).toHaveBeenCalledTimes(2))
  })

  it('gives back a wish this guest holds, and offers no take button for it', async () => {
    const guestApi = fakeGuestApi({
      list: () => Promise.resolve(aGuestList({ wishes: [aGuestWish({ mine: true, open: 0 })] })),
    })
    await open(guestApi)

    expect(screen.queryByRole('button', { name: en.guest.reserve })).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: en.guest.release }))

    await waitFor(() => expect(guestApi.release).toHaveBeenCalledWith(token, 10))
  })

  it('asks how many for a wish that is wanted more than once', async () => {
    const guestApi = fakeGuestApi({
      list: () => Promise.resolve(aGuestList({ wishes: [aGuestWish({ quantity: 3, open: 3 })] })),
    })
    await open(guestApi)

    const field = screen.getByRole('textbox', { name: en.guest.quantity })
    await userEvent.clear(field)
    await userEvent.type(field, '2')
    await userEvent.click(screen.getByRole('button', { name: en.guest.reserve }))

    await waitFor(() => expect(guestApi.reserve).toHaveBeenCalledWith(token, 10, 2))
  })

  it('shows the field error the server gives for a bad quantity', async () => {
    const guestApi = fakeGuestApi({
      list: () => Promise.resolve(aGuestList({ wishes: [aGuestWish({ quantity: 3, open: 3 })] })),
      reserve: () => Promise.reject(apiError('invalid_argument', 400, { quantity: 'invalid' })),
    })
    await open(guestApi)

    const field = screen.getByRole('textbox', { name: en.guest.quantity })
    await userEvent.clear(field)
    await userEvent.type(field, 'many')
    await userEvent.click(screen.getByRole('button', { name: en.guest.reserve }))

    // A text that is not a number goes to the server as 0, never as NaN.
    await waitFor(() => expect(guestApi.reserve).toHaveBeenCalledWith(token, 10, 0))
    expect(await screen.findByText(en.fieldErrors.invalid)).toBeVisible()
  })

  it.each([
    ['taken', en.guest.reasons.taken, de.guest.reasons.taken],
    ['closed', en.guest.reasons.closed, de.guest.reasons.closed],
    ['has_pledge', en.guest.reasons.has_pledge, de.guest.reasons.has_pledge],
  ])(
    'says why a take was refused with the reason %s, in either language',
    async (reason, english, german) => {
      const guestApi = fakeGuestApi({
        reserve: () => Promise.reject(apiError('conflict', 409, { reason })),
      })
      await open(guestApi)

      await userEvent.click(screen.getByRole('button', { name: en.guest.reserve }))

      expect(await failureAlert()).toHaveTextContent(english)
      // The list is read again, so the page shows what the server holds.
      expect(guestApi.list).toHaveBeenCalledTimes(2)

      await switchLanguageTo('de')
      await waitFor(async () => expect(await failureAlert()).toHaveTextContent(german))
    },
  )

  it('says why a comment was refused over the limit, in either language', async () => {
    const guestApi = fakeGuestApi({
      addComment: () => Promise.reject(apiError('conflict', 409, { reason: 'comment_limit' })),
    })
    await open(guestApi)

    await userEvent.type(screen.getByRole('textbox', { name: en.guest.commentBody }), 'Again')
    await userEvent.click(screen.getByRole('button', { name: en.guest.commentSend }))

    expect(await failureAlert()).toHaveTextContent(en.guest.reasons.comment_limit)
    // The text stays, so the guest loses nothing.
    expect(screen.getByRole('textbox', { name: en.guest.commentBody })).toHaveValue('Again')

    await switchLanguageTo('de')
    await waitFor(async () =>
      expect(await failureAlert()).toHaveTextContent(de.guest.reasons.comment_limit),
    )
  })

  it('uses the plain conflict text for a reason it does not know', async () => {
    const guestApi = fakeGuestApi({
      reserve: () => Promise.reject(apiError('conflict', 409, { reason: 'from_the_future' })),
    })
    await open(guestApi)

    await userEvent.click(screen.getByRole('button', { name: en.guest.reserve }))

    expect(await failureAlert()).toHaveTextContent(en.apiErrors.conflict)
  })

  it('says one thing when the wish is gone', async () => {
    const guestApi = fakeGuestApi({ reserve: () => Promise.reject(notFound()) })
    await open(guestApi)

    await userEvent.click(screen.getByRole('button', { name: en.guest.reserve }))

    expect(await failureAlert()).toHaveTextContent(en.guest.gone)
  })

  it('offers no take button for a pledged wish, a closed list or a wish that is all taken', async () => {
    // A closed list shows no pledge form either, see GuestPledge.test.ts.
    const guestApi = fakeGuestApi({
      list: () =>
        Promise.resolve(
          aGuestList({
            reserve_open: false,
            wishes: [
              aGuestWish({
                id: 1,
                title: 'Gift',
                pledged_cents: 500,
                pledges: [aGuestPledge({ amount_cents: 500 })],
              }),
              aGuestWish({ id: 2, title: 'Lamp', open: 0 }),
            ],
          }),
        ),
    })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })
    await screen.findByRole('heading', { name: 'Gift' })

    expect(screen.queryByRole('button', { name: en.guest.reserve })).toBeNull()
    expect(screen.queryByRole('button', { name: en.guest.pledgeSend })).toBeNull()
    expect(screen.getByText(en.guest.takenNote)).toBeVisible()
  })

  it('offers no take button for a wish that is all taken on an open list', async () => {
    const guestApi = fakeGuestApi({
      list: () => Promise.resolve(aGuestList({ wishes: [aGuestWish({ open: 0 })] })),
    })
    await open(guestApi)

    expect(screen.queryByRole('button', { name: en.guest.reserve })).toBeNull()
    expect(screen.getByText(en.guest.takenNote)).toBeVisible()
  })

  it('shows the comments, marks the own ones and offers a delete only for those', async () => {
    const guestApi = fakeGuestApi({
      list: () =>
        Promise.resolve(
          aGuestList({
            wishes: [
              aGuestWish({
                comments: [
                  aGuestComment({ id: 1, author: 'Bob', body: 'Nice idea' }),
                  aGuestComment({ id: 2, author: '', body: 'Mine <b>bold</b>', mine: true }),
                ],
              }),
            ],
          }),
        ),
    })
    await open(guestApi)

    expect(screen.getByText('Nice idea')).toBeVisible()
    expect(screen.getByText('Bob')).toBeVisible()
    // A comment is text: markup in it is shown, never run.
    expect(screen.getByText('Mine <b>bold</b>')).toBeVisible()
    expect(screen.getByText(en.guest.you)).toBeVisible()
    expect(screen.getAllByRole('button', { name: /Delete the comment/ })).toHaveLength(1)

    await userEvent.click(
      screen.getByRole('button', { name: `Delete the comment of ${en.guest.anonymous}` }),
    )

    await waitFor(() => expect(guestApi.deleteComment).toHaveBeenCalledWith(token, 2))
  })

  it('posts a comment with the name the guest chose, then clears the text', async () => {
    const guestApi = fakeGuestApi()
    await open(guestApi)

    await userEvent.type(screen.getByRole('textbox', { name: en.guest.commentBody }), 'Great')
    // The pledge form of the same wish has a field with the same label.
    const comments = screen.getByRole('region', { name: en.guest.commentsHeading })
    await userEvent.type(within(comments).getByRole('textbox', { name: /Your name/ }), 'Carol')
    await userEvent.click(screen.getByRole('button', { name: en.guest.commentSend }))

    await waitFor(() =>
      expect(guestApi.addComment).toHaveBeenCalledWith(token, 10, {
        body: 'Great',
        author: 'Carol',
      }),
    )
    await waitFor(() =>
      expect(screen.getByRole('textbox', { name: en.guest.commentBody })).toHaveValue(''),
    )
  })

  it('keeps the text of a comment the server refused, with the field error', async () => {
    const guestApi = fakeGuestApi({
      addComment: () => Promise.reject(apiError('invalid_argument', 400, { body: 'required' })),
    })
    await open(guestApi)

    await userEvent.click(screen.getByRole('button', { name: en.guest.commentSend }))

    expect(await screen.findByText(en.fieldErrors.required)).toBeVisible()
  })

  it('warns the guest, next to the comment field, that the owner can read the comment', async () => {
    await open(fakeGuestApi())

    const warning = screen.getByText(en.guest.commentWarning)
    expect(warning).toBeVisible()
    expect(screen.getByText(en.guest.commentNote)).toBeVisible()
    // The warning sits in the same form as the field, before it.
    const field = screen.getByRole('textbox', { name: en.guest.commentBody })
    expect(warning.closest('form')).toBe(field.closest('form'))
    expect(warning.compareDocumentPosition(field) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    // The old promise is gone.
    expect(screen.queryByText(/does not see comments/)).toBeNull()
  })

  it('warns in German too', async () => {
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), {
      guestApi: fakeGuestApi(),
      locale: 'de',
    })

    expect(await screen.findByText(de.guest.commentWarning)).toBeVisible()
  })

  it('shows the answer of the owner with its own mark and no delete', async () => {
    const guestApi = fakeGuestApi({
      list: () =>
        Promise.resolve(
          aGuestList({
            wishes: [
              aGuestWish({
                comments: [
                  aGuestComment({ id: 2, author: '', body: 'Which colour?', mine: true }),
                  aGuestComment({ id: 3, author: 'Alice', body: 'Blue', from_owner: true }),
                ],
              }),
            ],
          }),
        ),
    })
    await open(guestApi)

    expect(screen.getByText('Blue')).toBeVisible()
    expect(screen.getByText(en.guest.fromOwner)).toBeVisible()
    expect(screen.getAllByRole('button', { name: /Delete the comment/ })).toHaveLength(1)
  })
})

describe('the words of the guest page', () => {
  it('are German for a visitor who starts in German', async () => {
    const guestApi = fakeGuestApi({
      list: () =>
        Promise.resolve(
          aGuestList({
            returning: true,
            wishes: [aGuestWish({ title: 'Lamp', quantity: 3, open: 2, mine: true })],
          }),
        ),
    })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), {
      guestApi,
      locale: 'de',
    })

    expect(await screen.findByRole('heading', { name: 'Lamp' })).toBeVisible()
    expect(screen.getByText('Eine Liste von Alice')).toBeVisible()
    expect(screen.getByText(de.guest.returning)).toBeVisible()
    expect(screen.getByText('Noch 2 offen')).toBeVisible()
    expect(screen.getByText(de.guest.mine)).toBeVisible()
  })

  it('follow a language switch on the list', async () => {
    const guestApi = fakeGuestApi({
      list: () => Promise.resolve(aGuestList({ returning: true, reserve_open: false, wishes: [] })),
    })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })

    expect(await screen.findByText(en.guest.emptyTitle)).toBeVisible()
    expect(screen.getByText(en.guest.closed)).toBeVisible()

    await switchLanguageTo('de')

    await waitFor(() => expect(screen.getByText(de.guest.emptyTitle)).toBeVisible())
    expect(screen.getByText(de.guest.emptyText)).toBeVisible()
    expect(screen.getByText(de.guest.closed)).toBeVisible()
    expect(screen.getByText(de.guest.returning)).toBeVisible()
    expect(screen.queryByText(en.guest.emptyTitle)).toBeNull()
    // The list is not fetched again for a change of words.
    expect(guestApi.list).toHaveBeenCalledTimes(1)
  })

  it('follow a language switch on the page of an unknown link', async () => {
    const guestApi = fakeGuestApi({ list: () => Promise.reject(notFound()) })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })

    expect(await screen.findByText(en.guest.notFoundTitle)).toBeVisible()

    await switchLanguageTo('de')

    await waitFor(() => expect(screen.getByText(de.guest.notFoundTitle)).toBeVisible())
    expect(screen.getByText(de.guest.notFound)).toBeVisible()
    expect(screen.queryByText(en.guest.notFoundTitle)).toBeNull()
  })

  it('follow a language switch on a failure that is not a refusal', async () => {
    const guestApi = fakeGuestApi({ list: () => Promise.reject(apiError('internal', 500)) })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })

    expect(await screen.findByRole('button', { name: en.common.retry })).toBeVisible()
    expect(screen.getByText(en.apiErrors.internal)).toBeVisible()

    await switchLanguageTo('de')

    await waitFor(() => expect(screen.getByText(de.apiErrors.internal)).toBeVisible())
    expect(screen.getByRole('button', { name: de.common.retry })).toBeVisible()
    expect(screen.queryByText(en.apiErrors.internal)).toBeNull()
  })

  it('keep the language switch in the header of a guest page', async () => {
    const guestApi = fakeGuestApi()
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })

    await screen.findByRole('heading', { name: 'Birthday', level: 1 })
    expect(
      within(screen.getByRole('banner')).getByRole('combobox', { name: /Language|Sprache/ }),
    ).toBeVisible()
  })
})
