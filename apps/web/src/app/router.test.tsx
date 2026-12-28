import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router'
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, expect, test, vi } from 'vitest'
import { router } from './router'

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

test('rendert die Startseite mit einem Link zum Projektstand', async () => {
  // jsdom stellt keine Scroll-Position bereit.
  vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
  const testRouter = createRouter({
    routeTree: router.routeTree,
    history: createMemoryHistory({ initialEntries: ['/'] }),
  })

  render(<RouterProvider router={testRouter} />)

  expect(await screen.findByRole('heading', { level: 1, name: 'Ahnenforschung' })).toBeTruthy()
  expect(screen.getByRole('link', { name: 'Projektstand ansehen' }).getAttribute('href'))
    .toBe('/projektstand')
})
