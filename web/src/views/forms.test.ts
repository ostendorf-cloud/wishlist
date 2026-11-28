// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { ErrorCode } from '@ostendorf-cloud/govue'
import { screen, waitFor, within } from '@testing-library/vue'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'

import { de } from '../i18n/de'
import { en } from '../i18n/en'
import { aList, aWish, apiError, fakeApi, renderApp } from '../testing'

/** Switches the language of the page with the switch in the header. */
async function switchLanguageTo(code: string): Promise<void> {
  await userEvent.selectOptions(
    within(screen.getByRole('banner')).getByRole('combobox', { name: /Language|Sprache/ }),
    code,
  )
}

// The page has more than one alert (the toast region): the form's is in the main area.
const saveAlertNow = (): HTMLElement => within(screen.getByRole('main')).getByRole('alert')
const saveAlert = (): Promise<HTMLElement> => within(screen.getByRole('main')).findByRole('alert')

describe('the words of a failed save', () => {
  it('follow a language switch on the list form', async () => {
    const api = fakeApi({
      createList: () => Promise.reject(apiError(ErrorCode.permissionDenied, 403)),
    })
    await renderApp(api, '/lists/new')

    await userEvent.type(await screen.findByRole('textbox', { name: /Title/ }), 'x')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))

    const alert = await saveAlert()
    expect(alert).toHaveTextContent(en.errors.saveFailed)
    expect(alert).toHaveTextContent(en.apiErrors.permission_denied)

    await switchLanguageTo('de')

    await waitFor(() => expect(saveAlertNow()).toHaveTextContent(de.apiErrors.permission_denied))
    expect(saveAlertNow()).toHaveTextContent(de.errors.saveFailed)
    expect(saveAlertNow()).not.toHaveTextContent(en.apiErrors.permission_denied)
  })

  it('follow a language switch on the wish form', async () => {
    const api = fakeApi({
      createWish: () => Promise.reject(apiError(ErrorCode.unavailable, 503)),
    })
    await renderApp(api, '/lists/1/wishes/new')

    await userEvent.type(await screen.findByRole('textbox', { name: /Title/ }), 'Book')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))

    expect(await saveAlert()).toHaveTextContent(en.apiErrors.unavailable)

    await switchLanguageTo('de')

    await waitFor(() => expect(saveAlertNow()).toHaveTextContent(de.apiErrors.unavailable))
    expect(saveAlertNow()).not.toHaveTextContent(en.apiErrors.unavailable)
  })
})

describe('the list form', () => {
  it('refuses an empty title without calling the API', async () => {
    const api = fakeApi()
    await renderApp(api, '/lists/new')

    await userEvent.click(await screen.findByRole('button', { name: 'Save' }))

    expect(await screen.findByText('This field is required.')).toBeVisible()
    expect(screen.getByRole('textbox', { name: /Title/ })).toBeInvalid()
    expect(api.createList).not.toHaveBeenCalled()
  })

  it('creates a list from what was typed, with no owner in the body', async () => {
    const api = fakeApi()
    const { router } = await renderApp(api, '/lists/new')

    await userEvent.type(await screen.findByRole('textbox', { name: /Title/ }), 'Wedding')
    await userEvent.type(screen.getByRole('textbox', { name: 'Date' }), '2030-06-01')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))

    await waitFor(() =>
      expect(api.createList).toHaveBeenCalledWith({
        title: 'Wedding',
        occasion: '',
        greeting: '',
        event_date: '2030-06-01',
        reserve_open: true,
      }),
    )
    await waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/lists/5'))
    expect(await screen.findByText('List created')).toBeVisible()
  })

  it('checks the date format before sending', async () => {
    const api = fakeApi()
    await renderApp(api, '/lists/new')

    await userEvent.type(await screen.findByRole('textbox', { name: /Title/ }), 'x')
    await userEvent.type(screen.getByRole('textbox', { name: 'Date' }), '01.06.2030')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))

    expect(await screen.findByText('This value is not valid.')).toBeVisible()
    expect(api.createList).not.toHaveBeenCalled()
  })

  it('shows what the server refused under the field', async () => {
    const api = fakeApi({
      createList: () =>
        Promise.reject(apiError(ErrorCode.invalidArgument, 400, { title: 'too_long' })),
    })
    await renderApp(api, '/lists/new')

    await userEvent.type(await screen.findByRole('textbox', { name: /Title/ }), 'x')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))

    expect(await screen.findByText('This text is too long.')).toBeVisible()
    expect(screen.getByRole('textbox', { name: /Title/ })).toHaveValue('x')
  })

  it('loads a list into the form and saves the change', async () => {
    const api = fakeApi({
      list: () =>
        Promise.resolve({ list: aList({ title: 'Birthday', reserve_open: false }), wishes: [] }),
    })
    await renderApp(api, '/lists/1/edit')

    const title = await screen.findByRole('textbox', { name: /Title/ })
    await waitFor(() => expect(title).toHaveValue('Birthday'))
    expect(screen.getByRole('checkbox', { name: /Guests can take wishes/ })).not.toBeChecked()
    await userEvent.type(title, ' 2')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))

    await waitFor(() =>
      expect(api.updateList).toHaveBeenCalledWith(
        1,
        expect.objectContaining({ title: 'Birthday 2', reserve_open: false }),
      ),
    )
  })
})

describe('the wish form', () => {
  it('sends a price typed with a comma as cents', async () => {
    const api = fakeApi()
    await renderApp(api, '/lists/1/wishes/new')

    await userEvent.type(await screen.findByRole('textbox', { name: /Title/ }), 'Book')
    await userEvent.type(screen.getByRole('textbox', { name: /Price/ }), '19,90')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))

    await waitFor(() =>
      expect(api.createWish).toHaveBeenCalledWith(1, {
        title: 'Book',
        description: '',
        url: '',
        shop: '',
        price_cents: 1990,
        currency: 'EUR',
        image_url: '',
        priority: 1,
        quantity: 1,
        group_gift: false,
      }),
    )
  })

  it('refuses a link that is not http or https, a bad price and a bad quantity', async () => {
    const api = fakeApi()
    await renderApp(api, '/lists/1/wishes/new')

    await userEvent.type(await screen.findByRole('textbox', { name: /Title/ }), 'Book')
    await userEvent.type(screen.getByRole('textbox', { name: /Link/ }), 'javascript:alert(1)')
    await userEvent.type(screen.getByRole('textbox', { name: /Price/ }), 'free')
    await userEvent.clear(screen.getByRole('textbox', { name: /How many/ }))
    await userEvent.type(screen.getByRole('textbox', { name: /How many/ }), '0')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))

    expect(await screen.findAllByText('This value is not valid.')).toHaveLength(3)
    expect(api.createWish).not.toHaveBeenCalled()
  })

  it('shows a refused price under the price field, not under price_cents', async () => {
    const api = fakeApi({
      createWish: () =>
        Promise.reject(apiError(ErrorCode.invalidArgument, 400, { price_cents: 'invalid' })),
    })
    await renderApp(api, '/lists/1/wishes/new')

    await userEvent.type(await screen.findByRole('textbox', { name: /Title/ }), 'Book')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))

    expect(await screen.findByText('This value is not valid.')).toBeVisible()
    expect(screen.getByRole('textbox', { name: /Price/ })).toBeInvalid()
  })

  it('loads a wish into the form and saves the change on its list', async () => {
    const api = fakeApi({
      wish: () =>
        Promise.resolve(
          aWish({ id: 10, list_id: 3, title: 'Lamp', price_cents: 5, currency: 'USD' }),
        ),
    })
    const { router } = await renderApp(api, '/wishes/10/edit')

    const title = await screen.findByRole('textbox', { name: /Title/ })
    await waitFor(() => expect(title).toHaveValue('Lamp'))
    expect(screen.getByRole('textbox', { name: /Price/ })).toHaveValue('0.05')
    expect(screen.getByRole('textbox', { name: /Currency/ })).toHaveValue('USD')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))

    await waitFor(() =>
      expect(api.updateWish).toHaveBeenCalledWith(
        10,
        expect.objectContaining({ title: 'Lamp', price_cents: 5 }),
      ),
    )
    await waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/lists/1'))
  })

  it('fills the empty fields from the link and keeps what was typed', async () => {
    const api = fakeApi({
      previewLink: () =>
        Promise.resolve({
          fetched: true,
          reason: '',
          title: 'Desk lamp',
          description: 'Warm light',
          image_url: 'https://shop.example/lamp.jpg',
          shop: 'Shop',
          price_cents: 4999,
          currency: 'CHF',
        }),
    })
    await renderApp(api, '/lists/1/wishes/new')

    await userEvent.type(await screen.findByRole('textbox', { name: /Title/ }), 'My lamp')
    await userEvent.type(screen.getByRole('textbox', { name: /Link/ }), 'https://shop.example/p/1')
    await userEvent.click(screen.getByRole('button', { name: 'Fill in from the link' }))

    await waitFor(() => expect(screen.getByRole('textbox', { name: /Shop/ })).toHaveValue('Shop'))
    expect(api.previewLink).toHaveBeenCalledWith('https://shop.example/p/1')
    expect(screen.getByRole('textbox', { name: /Title/ })).toHaveValue('My lamp')
    expect(screen.getByRole('textbox', { name: /Price/ })).toHaveValue('49.99')
    expect(screen.getByRole('textbox', { name: /Currency/ })).toHaveValue('CHF')
    expect(api.createWish).not.toHaveBeenCalled()
  })

  it('saves the picture address of the import with the wish', async () => {
    const api = fakeApi({
      previewLink: () =>
        Promise.resolve({
          fetched: true,
          reason: '',
          title: 'Desk lamp',
          description: '',
          image_url: 'https://shop.example/lamp.jpg',
          shop: '',
          price_cents: null,
          currency: '',
        }),
    })
    await renderApp(api, '/lists/1/wishes/new')

    await userEvent.type(
      await screen.findByRole('textbox', { name: /Link/ }),
      'https://shop.example/p/1',
    )
    await userEvent.click(screen.getByRole('button', { name: 'Fill in from the link' }))
    await waitFor(() =>
      expect(screen.getByRole('textbox', { name: /Title/ })).toHaveValue('Desk lamp'),
    )
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))

    await waitFor(() =>
      expect(api.createWish).toHaveBeenCalledWith(
        1,
        expect.objectContaining({
          title: 'Desk lamp',
          image_url: 'https://shop.example/lamp.jpg',
        }),
      ),
    )
  })

  it('sends the stored picture address back when a wish is edited', async () => {
    const api = fakeApi({
      wish: () =>
        Promise.resolve(aWish({ id: 10, title: 'Lamp', image_url: 'https://shop.example/l.jpg' })),
    })
    await renderApp(api, '/wishes/10/edit')

    const title = await screen.findByRole('textbox', { name: /Title/ })
    await waitFor(() => expect(title).toHaveValue('Lamp'))
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))

    await waitFor(() =>
      expect(api.updateWish).toHaveBeenCalledWith(
        10,
        expect.objectContaining({ image_url: 'https://shop.example/l.jpg' }),
      ),
    )
  })

  it('does not call the server for a link that is not http or https', async () => {
    const api = fakeApi()
    await renderApp(api, '/lists/1/wishes/new')

    await userEvent.type(
      await screen.findByRole('textbox', { name: /Link/ }),
      'javascript:alert(1)',
    )
    await userEvent.click(screen.getByRole('button', { name: 'Fill in from the link' }))

    expect(await screen.findByText(/Enter a web address/)).toBeVisible()
    expect(api.previewLink).not.toHaveBeenCalled()
  })

  it('says nothing was found and leaves the form as it was', async () => {
    const api = fakeApi()
    await renderApp(api, '/lists/1/wishes/new')

    await userEvent.type(
      await screen.findByRole('textbox', { name: /Link/ }),
      'https://shop.example/p/1',
    )
    await userEvent.click(screen.getByRole('button', { name: 'Fill in from the link' }))

    expect(await screen.findByText('Nothing found on that page')).toBeVisible()
    expect(screen.getByText(en.wishForm.importReasons.nothing_found)).toBeVisible()
    expect(screen.getByRole('textbox', { name: /Title/ })).toHaveValue('')
  })

  // A page that had data is not "nothing found". The notices of earlier tests stay
  // on the page, so these look for the text of the notice, which only this case shows.
  it.each([
    ['only a picture address', 'https://shop.example/lamp.jpg', '', ''],
    ['only fields that are already filled', '', 'Desk lamp', 'My own title'],
  ])('says there is nothing new when the page gave %s', async (_name, image, title, typed) => {
    const api = fakeApi({
      previewLink: () =>
        Promise.resolve({
          fetched: true,
          reason: '',
          title,
          description: '',
          image_url: image,
          shop: '',
          price_cents: null,
          currency: '',
        }),
    })
    await renderApp(api, '/lists/1/wishes/new')

    if (typed !== '') {
      await userEvent.type(await screen.findByRole('textbox', { name: /Title/ }), typed)
    }
    await userEvent.type(
      await screen.findByRole('textbox', { name: /Link/ }),
      'https://shop.example/p/1',
    )
    await userEvent.click(screen.getByRole('button', { name: 'Fill in from the link' }))

    const notices = await screen.findAllByText(en.wishForm.importNothingNew)
    expect(notices.length).toBeGreaterThan(0)
    expect(screen.getByRole('textbox', { name: /Title/ })).toHaveValue(typed)
  })

  it.each(['unreachable', 'timeout', 'status', 'not_a_page', 'failed'] as const)(
    'tells the owner why the import failed: %s',
    async (reason) => {
      const api = fakeApi({
        previewLink: () =>
          Promise.resolve({
            fetched: false,
            reason,
            title: '',
            description: '',
            image_url: '',
            shop: '',
            price_cents: null,
            currency: '',
          }),
      })
      await renderApp(api, '/lists/1/wishes/new')

      await userEvent.type(await screen.findByRole('textbox', { name: /Title/ }), 'Book')
      await userEvent.type(
        screen.getByRole('textbox', { name: /Link/ }),
        'https://shop.example/p/1',
      )
      await userEvent.click(screen.getByRole('button', { name: 'Fill in from the link' }))

      // Every reason has its own text, and the notices of earlier tests stay
      // on the page, so the text is what tells this notice from the others.
      expect(await screen.findByText(en.wishForm.importReasons[reason])).toBeVisible()
      expect(screen.getByRole('textbox', { name: /Title/ })).toHaveValue('Book')
    },
  )

  it('keeps the form usable when the call fails', async () => {
    const api = fakeApi({
      previewLink: () => Promise.reject(apiError(ErrorCode.tooManyRequests, 429)),
    })
    await renderApp(api, '/lists/1/wishes/new')

    await userEvent.type(await screen.findByRole('textbox', { name: /Title/ }), 'Book')
    await userEvent.type(screen.getByRole('textbox', { name: /Link/ }), 'https://shop.example/p/1')
    await userEvent.click(screen.getByRole('button', { name: 'Fill in from the link' }))

    expect(await screen.findByText('That did not work')).toBeVisible()
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(api.createWish).toHaveBeenCalled())
  })

  it('says so when the wish to edit is not there', async () => {
    const api = fakeApi({
      wish: () => Promise.reject(apiError(ErrorCode.notFound, 404)),
    })
    await renderApp(api, '/wishes/99/edit')

    expect(await screen.findByText('Not found')).toBeVisible()
  })
})
