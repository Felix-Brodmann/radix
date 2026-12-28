import { readdir, readFile } from 'node:fs/promises'
import { expect, test } from '@playwright/test'
import type { Project } from '../src/api/types'

test('Produktionsbundle spricht die gleichursprüngliche REST-API ohne Service Worker an', async ({ page, baseURL }) => {
  const files = (await readdir('dist/assets')).filter((name) => name.endsWith('.js'))
  expect(files.length).toBeGreaterThan(0)
  const bundles = await Promise.all(files.map((name) => readFile('dist/assets/' + name, 'utf8')))
  expect(bundles.some((bundle) => bundle.includes('radix-demo-v3') || bundle.includes('mockServiceWorker.js'))).toBe(false)
  const tree = { id: 'api-dummy', name: 'Fiktives API-Projekt' }
  const workspace: Project = {
    ...tree, people: [], families: [], places: [], events: [], sources: [], citations: [], notes: [], focus: '', place: '',
  }
  const requests: string[] = []
  page.on('request', (request) => requests.push(request.url()))
  await page.route('**/api/v1/**', async (route) => {
    const { pathname, origin } = new URL(route.request().url())
    expect(origin).toBe(baseURL)
    expect(route.request().method()).toBe('GET')
    if (pathname === '/api/v1/trees') await route.fulfill({ json: [tree] })
    else if (pathname === '/api/v1/trees/api-dummy/workspace') await route.fulfill({ json: workspace })
    else await route.fulfill({ status: 404, json: { code: 'not_found', message: 'Unbekannter Endpunkt' } })
  })
  await page.goto('/')
  await expect(page.getByRole('heading', { name: tree.name })).toBeVisible()
  expect(requests).toContain(baseURL + '/api/v1/trees')
  expect(requests).toContain(baseURL + '/api/v1/trees/api-dummy/workspace')
  expect(requests.some((url) => new URL(url).pathname.endsWith('/mockServiceWorker.js'))).toBe(false)
  expect(await page.evaluate(async () => (await navigator.serviceWorker.getRegistrations()).length)).toBe(0)
  await expect(page.getByText('Simulierter Betrieb', { exact: true })).toHaveCount(0)
})
