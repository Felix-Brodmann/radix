import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterAll, afterEach, beforeAll, expect, test, vi } from 'vitest'
import { QueryClientProvider } from '@tanstack/react-query'
import { setupServer } from 'msw/node'
import { http, HttpResponse } from 'msw'
import { handlers } from '@/mocks/handlers'
import { createQueryClient } from '@/api/queries'
import { router } from './router'

const server = setupServer(...handlers)
beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
afterAll(() => server.close())

afterEach(() => {
  cleanup()
  server.resetHandlers()
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

function renderHome() {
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

  render(
    <QueryClientProvider client={createQueryClient()}>
      <RouterProvider router={testRouter} />
    </QueryClientProvider>,
  )
}

test('rendert das Familienprojekt und seine Kennzahlen aus der API', async () => {
  renderHome()

  expect(await screen.findByRole('heading', { level: 1, name: 'Familie Ahrens' })).toBeTruthy()
  expect(screen.getByRole('link', { name: '7 Personen' }).getAttribute('href')).toBe('/personen')
})

test('meldet einen Ladefehler und lädt das Projekt nach erneutem Versuch', async () => {
  server.use(http.get('/api/v1/trees/ahrens/workspace', () =>
    HttpResponse.json({ code: 'internal_error', message: 'Testfehler' }, { status: 500 }),
    { once: true },
  ))
  renderHome()

  expect((await screen.findByRole('alert')).textContent).toContain('konnte nicht geladen werden')
  fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }))
  expect(await screen.findByRole('heading', { level: 1, name: 'Familie Ahrens' })).toBeTruthy()
})
