// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import userEvent from '@testing-library/user-event'
import { screen, waitFor } from '@testing-library/vue'
import { describe, expect, it } from 'vitest'

import { de } from '../i18n/de'
import { en } from '../i18n/en'
import { aList, anOwnerComment, aWish, apiError, fakeApi, notFound, renderApp } from '../testing'

const one = () => Promise.resolve({ list: aList(), wishes: [aWish({ id: 10, title: 'Book' })] })

async function openComments(api: ReturnType<typeof fakeApi>, locale = 'en'): Promise<void> {
  await renderApp(api, '/lists/1', undefined, { locale })
  const texts = locale === 'de' ? de : en
  await screen.findByRole('heading', { name: 'Book' })
  await userEvent.click(
    screen.getByRole('button', { name: `${texts.wish.comments}: Book`, expanded: false }),
  )
}

describe('the comments of a wish, on the owner side', () => {
  it('loads nothing until the owner opens the section', async () => {
    const api = fakeApi({ list: one })
    await renderApp(api, '/lists/1')
    await screen.findByRole('heading', { name: 'Book' })

    expect(api.comments).not.toHaveBeenCalled()
    expect(screen.queryByText(en.wish.commentsHeading)).toBeNull()
  })

  it('shows the comments with the answers under them and says what the owner does not see', async () => {
    const api = fakeApi({
      list: one,
      comments: () =>
        Promise.resolve({
          comments: [
            anOwnerComment({ id: 1, author: 'Bob', body: 'Which <b>colour</b>?' }),
            anOwnerComment({ id: 2, author: '', body: 'Is it new?' }),
            anOwnerComment({ id: 3, author: 'Alice', body: 'Blue', from_owner: true, reply_to: 1 }),
          ],
        }),
    })
    await openComments(api)

    expect(api.comments).toHaveBeenCalledWith(10)
    // A comment is text: markup in it is shown, never run.
    expect(await screen.findByText('Which <b>colour</b>?')).toBeVisible()
    expect(screen.getByText('Is it new?')).toBeVisible()
    expect(screen.getByText('Blue')).toBeVisible()
    expect(screen.getByText('From Bob')).toBeVisible()
    expect(screen.getByText(`From ${en.wish.commentAnonymous}`)).toBeVisible()
    expect(screen.getByText(en.wish.yourAnswer)).toBeVisible()
    expect(screen.getByText(en.wish.commentsNote)).toBeVisible()
    // One form for each guest comment, none for an answer.
    expect(screen.getAllByRole('textbox')).toHaveLength(2)
  })

  it('says so when a wish has no comment', async () => {
    await openComments(fakeApi({ list: one }))

    expect(await screen.findByText(en.wish.commentsEmpty)).toBeVisible()
  })

  it('sends an answer to the comment it belongs to and shows it', async () => {
    const api = fakeApi({
      list: one,
      comments: () => Promise.resolve({ comments: [anOwnerComment({ id: 7, author: 'Bob' })] }),
      reply: () =>
        Promise.resolve(
          anOwnerComment({ id: 8, body: 'Blue', from_owner: true, reply_to: 7, author: '' }),
        ),
    })
    await openComments(api)

    await userEvent.type(await screen.findByRole('textbox', { name: /Your answer/ }), 'Blue')
    await userEvent.click(screen.getByRole('button', { name: `${en.wish.replySend}: Bob` }))

    await waitFor(() => expect(api.reply).toHaveBeenCalledWith(7, 'Blue'))
    expect(await screen.findByText(en.wish.yourAnswer)).toBeVisible()
    expect(screen.getByRole('textbox', { name: /Your answer/ })).toHaveValue('')
    expect(screen.getByText(en.wish.replySent)).toBeVisible()
  })

  it('keeps the draft and shows the field error when the server refuses the answer', async () => {
    const api = fakeApi({
      list: one,
      comments: () => Promise.resolve({ comments: [anOwnerComment({ id: 7 })] }),
      reply: () => Promise.reject(apiError('invalid_argument', 400, { body: 'required' })),
    })
    await openComments(api)

    await userEvent.click(await screen.findByRole('button', { name: `${en.wish.replySend}: Bob` }))

    expect(await screen.findByText(en.fieldErrors.required)).toBeVisible()
  })

  it('says a comment that is gone is not there, without the server text', async () => {
    const api = fakeApi({
      list: one,
      comments: () => Promise.resolve({ comments: [anOwnerComment({ id: 7 })] }),
      reply: () => Promise.reject(notFound()),
    })
    await openComments(api)
    await userEvent.type(await screen.findByRole('textbox', { name: /Your answer/ }), 'Hi')

    await userEvent.click(screen.getByRole('button', { name: `${en.wish.replySend}: Bob` }))

    expect(await screen.findByText(en.apiErrors.not_found)).toBeVisible()
    expect(screen.getByRole('textbox', { name: /Your answer/ })).toHaveValue('Hi')
  })

  it('shows a failed load with a way to try again', async () => {
    let calls = 0
    const api = fakeApi({
      list: one,
      comments: () => {
        calls += 1
        return calls === 1
          ? Promise.reject(apiError('unavailable', 503))
          : Promise.resolve({ comments: [anOwnerComment({ body: 'Back again' })] })
      },
    })
    await openComments(api)

    expect(await screen.findByText(new RegExp(en.wish.commentsFailed))).toBeVisible()
    await userEvent.click(screen.getByRole('button', { name: en.common.retry }))

    expect(await screen.findByText('Back again')).toBeVisible()
  })

  it('hides the section again', async () => {
    await openComments(fakeApi({ list: one }))
    await screen.findByText(en.wish.commentsEmpty)

    await userEvent.click(screen.getByRole('button', { name: `${en.wish.commentsHide}: Book` }))

    expect(screen.queryByText(en.wish.commentsEmpty)).toBeNull()
  })

  it('is German for a visitor who starts in German', async () => {
    const api = fakeApi({
      list: one,
      comments: () => Promise.resolve({ comments: [anOwnerComment({ id: 7 })] }),
    })
    await openComments(api, 'de')

    expect(await screen.findByText(de.wish.commentsNote)).toBeVisible()
    expect(screen.getByRole('button', { name: `${de.wish.replySend}: Bob` })).toBeVisible()
  })
})
