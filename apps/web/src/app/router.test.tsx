import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router'
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, expect, test, vi } from 'vitest'
import { router } from './router'

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

test('rendert das Familienprojekt und seine Kennzahlen', async () => {
  // jsdom stellt keine Scroll-Position bereit.
  vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
  vi.stubGlobal('matchMedia', () => ({
    matches: false,
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
  }))
  const testRouter = createRouter({
    routeTree: router.routeTree,
    history: createMemoryHistory({ initialEntries: ['/'] }),
  })

  render(<RouterProvider router={testRouter} />)

  expect(await screen.findByRole('heading', { level: 1, name: 'Familie Ahrens' })).toBeTruthy()
  expect(screen.getByRole('link', { name: '7 Personen' }).getAttribute('href')).toBe('/personen')
})
