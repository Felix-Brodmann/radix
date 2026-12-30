import { spawn } from 'node:child_process'
import { once } from 'node:events'
import { mkdtemp, rm } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { createInterface } from 'node:readline'
import { expect, test as base, type Page } from '@playwright/test'

type Radix = { origin: string; link: string; renew: () => Promise<string> }

const test = base.extend<{ radix: Radix }>({
  // eslint-disable-next-line no-empty-pattern -- Playwright requires destructured fixture dependencies.
  radix: async ({}, use) => {
    const data = await mkdtemp(join(tmpdir(), 'radix-local-'))
    const binary = resolve(process.env.RADIX_BINARY ?? (process.platform === 'win32' ? '../../bin/radix.exe' : '../../bin/radix'))
    const app = spawn(binary, ['--data-dir', data, '--listen', '127.0.0.1:0', '--no-browser'])
    // Stdout carries only private links. Never forward it to the test reporter.
    const lines = createInterface({ input: app.stdout })
    const reader = lines[Symbol.asyncIterator]()
    const stopped = once(app, 'close')
    app.stderr.resume()
    try {
      const first = await Promise.race([reader.next(), stopped.then(() => ({ value: undefined }))])
      if (typeof first.value !== 'string') throw new Error('Das Radix-Release-Binary lieferte keinen Einmal-Link.')
      const origin = new URL(first.value).origin
      expect(new URL(origin).hostname).toBe('127.0.0.1')
      const renew = async () => {
        app.stdin.write('\n')
        const line = await reader.next()
        if (typeof line.value !== 'string') throw new Error('Der Launcher lieferte keinen neuen Einmal-Link.')
        return line.value
      }
      await use({ origin, link: first.value, renew })
    } finally {
      lines.close()
      app.stdin.end()
      if (app.exitCode === null && app.signalCode === null) app.kill('SIGTERM')
      await stopped.catch(() => {})
      await rm(data, { force: true, recursive: true })
    }
  },
})

async function requestTrees(page: Page) {
  return page.evaluate(async () => {
    const res = await fetch('/api/v1/trees')
    return { status: res.status, type: res.headers.get('content-type'), code: (await res.json()).code as string }
  })
}

test('Browser-Bootstrap setzt ein Strict-Cookie, räumt den Link auf und schützt die API', async ({ page, context, radix }) => {
  await page.goto(radix.origin + '/personen')
  await expect(page.getByRole('alert')).toHaveText(/Die lokale Sitzung fehlt/)
  expect(await requestTrees(page)).toEqual({ status: 401, type: 'application/problem+json', code: 'session_required' })

  const referrers: string[] = []
  page.on('request', (request) => {
    if (new URL(request.url()).origin === radix.origin) referrers.push(request.headers().referer ?? '')
  })
  const redirect = page.waitForResponse((response) =>
    new URL(response.url()).pathname === '/auth/local' && response.status() === 303)
  await page.goto(radix.link)
  expect((await redirect).headers().location).toBe('/')
  await expect(page).toHaveURL(radix.origin + '/')
  const cookies = await context.cookies(radix.origin)
  const session = cookies.find(({ name }) => name === 'radix_session')
  expect(session && { httpOnly: session.httpOnly, sameSite: session.sameSite, path: session.path, secure: session.secure })
    .toEqual({ httpOnly: true, sameSite: 'Strict', path: '/', secure: false })
  expect(await page.evaluate(() => document.cookie.includes('radix_session'))).toBe(false)
  expect(await page.evaluate(() => document.referrer.includes('token='))).toBe(false)
  expect(referrers.every((referrer) => !referrer.includes('token='))).toBe(true)

  await expect(page.getByRole('alert')).toHaveText(/in dieser Backend-Etappe noch nicht verfügbar/)
  const retryResponse = page.waitForResponse((response) =>
    new URL(response.url()).pathname === '/api/v1/trees' && response.request().method() === 'GET')
  await page.getByRole('button', { name: 'Erneut versuchen' }).click()
  expect((await retryResponse).status()).toBe(503)
  expect(await requestTrees(page)).toEqual({ status: 503, type: 'application/problem+json', code: 'temporarily_unavailable' })
  const sameOriginWrite = await page.evaluate(async () => {
    const res = await fetch('/api/v1/trees', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'Operation-Id': '01939cc9-0800-7000-8000-000000000001' },
      body: JSON.stringify({ name: 'Synthetisches Testprojekt' }),
    })
    return { status: res.status, code: (await res.json()).code as string }
  })
  expect(sameOriginWrite).toEqual({ status: 503, code: 'temporarily_unavailable' })

  const replay = await context.request.get(radix.link, { maxRedirects: 0 })
  expect(replay.status()).toBe(401)
  expect(replay.headers()['set-cookie']).toBeUndefined()
  const fresh = await radix.renew()
  await page.goto(fresh)
  await expect(page).toHaveURL(radix.origin + '/')
  expect(await requestTrees(page)).toMatchObject({ status: 503 })
  await context.clearCookies()
  expect(await requestTrees(page)).toMatchObject({ status: 401 })
})

test('Anderer Loopback-Origin kann den Startlink nicht einlösen und keinen Schreibvorgang auslösen', async ({ page, context, radix }) => {
  const attacker = 'http://127.0.0.1:41091/'
  await page.route(attacker, async (route) => {
    await route.fulfill({ contentType: 'text/html; charset=utf-8', body: `
      <a href="${radix.link}">Einlösen</a>
      <form method="post" action="${radix.origin}/api/v1/trees"><button>Absenden</button></form>
    ` })
  })

  await page.goto(attacker)
  const deniedLink = page.waitForResponse((res) => new URL(res.url()).pathname === '/auth/local')
  await page.getByRole('link', { name: 'Einlösen' }).click()
  const rejected = await deniedLink
  expect(rejected.status()).toBe(403)
  expect(rejected.headers()['set-cookie']).toBeUndefined()
  expect(await context.cookies(radix.origin)).toHaveLength(0)

  await page.goto(radix.link)
  await expect(page).toHaveURL(radix.origin + '/')
  await page.goto(attacker)
  const deniedForm = page.waitForResponse((res) => new URL(res.url()).pathname === '/api/v1/trees')
  await page.getByRole('button', { name: 'Absenden' }).click()
  const forbidden = await deniedForm
  expect(forbidden.status()).toBe(403)
  expect(await forbidden.json()).toMatchObject({ code: 'origin_denied' })
  expect(forbidden.headers()['access-control-allow-origin']).toBeUndefined()

  const crossSite = 'http://localhost:41091/'
  await page.route(crossSite, (route) => route.fulfill({ contentType: 'text/html; charset=utf-8',
    body: `<a href="${radix.origin}/api/v1/trees">Lesen</a>` }))
  await page.goto(crossSite)
  const deniedRead = page.waitForResponse((res) => new URL(res.url()).pathname === '/api/v1/trees')
  await page.getByRole('link', { name: 'Lesen' }).click()
  expect((await deniedRead).status()).toBe(401)
})

test('CGO-freies Binary liefert React, Fonts und direkte Navigation ohne MSW', async ({ page, context, radix, browserName }, testInfo) => {
  const assets = new Set<string>()
  const errors: string[] = []
  const external: string[] = []
  page.on('pageerror', (error) => errors.push(error.message))
  page.on('request', (request) => {
    const url = new URL(request.url())
    if (url.origin !== radix.origin) external.push(url.origin)
  })
  page.on('response', (response) => {
    const url = new URL(response.url())
    if (url.pathname.startsWith('/assets/') && response.ok()) assets.add(response.headers()['content-type'])
  })

  await page.goto(radix.link)
  for (const [width, height, colorScheme] of [
    [1440, 900, 'light'], [1280, 800, 'dark'], [390, 844, 'dark'],
  ] as const) {
    await page.setViewportSize({ width, height })
    await page.emulateMedia({ colorScheme })
    const html = await page.goto(radix.origin + '/personen')
    expect(html?.headers()['cache-control']).toBe('no-store')
    expect(html?.headers()['content-security-policy']).toContain("script-src 'self'")
    await expect(page.getByRole('alert')).toHaveText(/in dieser Backend-Etappe noch nicht verfügbar/)
    await expect.poll(() => page.evaluate(() => document.documentElement.classList.contains('dark'))).toBe(colorScheme === 'dark')
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width)
    await page.evaluate(() => document.fonts.ready.then(() => undefined))
    if (browserName === 'chromium') await page.screenshot({ path: testInfo.outputPath(`radix-${width}-${colorScheme}.png`) })
  }
  expect([...assets].some((type) => type.includes('javascript'))).toBe(true)
  expect([...assets].some((type) => type.includes('text/css'))).toBe(true)
  expect(assets.has('font/woff2')).toBe(true)
  const favicon = await context.request.get(radix.origin + '/radix.svg')
  expect(favicon.headers()['content-type']).toContain('image/svg+xml')
  const unknown = await context.request.get(radix.origin + '/api/v1/nope')
  expect(unknown.status()).toBe(404)
  expect(unknown.headers()['content-type']).toBe('application/problem+json')
  expect((await context.request.get(radix.origin + '/mockServiceWorker.js')).status()).toBe(404)
  expect(await page.evaluate(async () => (await navigator.serviceWorker.getRegistrations()).length)).toBe(0)
  expect(external).toEqual([])
  expect(errors).toEqual([])
})
