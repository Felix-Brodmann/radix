import { expect, test, type Page } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'

const pages = [
  ['uebersicht', '/', 'Familie Ahrens'],
  ['personen', '/personen', 'Personen'],
  ['profil', '/personen/emil', 'Emil Heller'],
  ['stammbaum', '/stammbaum', 'Stammbaum'],
]

async function button(page: Page, name: string) {
  await page.getByRole('button', { name, exact: true }).click()
}

for (const colorScheme of ['light', 'dark'] as const) {
  test('Kernansichten ' + colorScheme, async ({ page }, info) => {
    test.setTimeout(60_000)
    await page.emulateMedia({ colorScheme, reducedMotion: 'reduce' })
    const errors: string[] = []
    page.on('pageerror', (error) => errors.push(error.message))
    for (const [view, url, title] of pages) {
      await page.goto(url)
      await expect(page.getByRole('heading', { level: 1, name: title })).toBeAttached()
      await expect(page.locator('html')).toHaveCSS('color-scheme', colorScheme)
      if (view === 'stammbaum') await expect(page.locator('.tree-node')).toHaveCount(7)
      await page.evaluate(() => document.fonts.ready)
      await page.waitForLoadState('networkidle')
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      await page.screenshot({ fullPage: true, path: info.outputPath(view + '-' + colorScheme + '.png') })
      const audit = await new AxeBuilder({ page })
        .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'])
        .analyze()
      expect
        .soft(
          audit.violations.map((v) => [v.id, v.nodes.map((n) => n.target)]),
          view,
        )
        .toEqual([])
    }
    expect(errors).toEqual([])
  })
}

test('Projektwechsel, Tastatursuche, Alias und Theme', async ({ page, isMobile }, info) => {
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Familie Ahrens' })).toBeVisible()
  await page.keyboard.press('Control+k')
  await page.getByLabel('Suchbegriff').fill('Clara Heller')
  await page
    .getByRole('dialog')
    .getByRole('region', { name: 'Personen' })
    .getByRole('link', { name: /Clara Ahrens/ })
    .click()
  await expect(page).toHaveURL('/personen/clara')
  await button(page, 'Darstellung ändern')
  await button(page, 'Dunkel')
  await page.keyboard.press('Escape')
  await expect(page.getByRole('button', { name: 'Darstellung ändern' })).toBeFocused()
  await page.reload()
  await expect(page.locator('html')).toHaveCSS('color-scheme', 'dark')
  await button(page, 'Darstellung ändern')
  await button(page, 'System')
  await page.keyboard.press('Escape')
  await page.emulateMedia({ colorScheme: 'light' })
  await expect(page.locator('html')).toHaveCSS('color-scheme', 'light')
  if (isMobile || info.project.name === 'schmal-390') await button(page, 'Navigation öffnen')
  else {
    await button(page, 'Sidebar einklappen')
    await button(page, 'Sidebar ausklappen')
  }
  await button(page, 'Projekt wechseln, Familie Ahrens')
  await button(page, 'Familie Möller')
  await expect(page.getByRole('heading', { name: 'Familie Möller' })).toBeVisible()
  await page.getByRole('link', { name: 'Alle Personen' }).click()
  await expect(page.locator('main')).not.toContainText('Emil Heller')
  await page.getByRole('link', { name: /Margarethe Elisabeth/ }).click()
  await expect(page.getByRole('heading', { name: /Margarethe Elisabeth/ })).toBeVisible()
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
})

test('Filter, Profil, Quellen und neue Person', async ({ page }) => {
  await page.goto('/personen')
  await page.getByLabel('Personen suchen').fill('xxx')
  await button(page, 'Filter zurücksetzen')
  await page.getByLabel('Forschungsstand').selectOption('source')
  await page.getByLabel('Geburtsort').selectOption('Lindenwerder')
  await expect(page.getByRole('status')).toContainText('2 von 7')
  await page.locator('main').getByRole('link', { name: /Emil/ }).click()
  await page
    .getByRole('button', { name: /Schulregister/ })
    .first()
    .click()
  await expect(page.getByRole('dialog')).toContainText('12. März 1912')
  await page.keyboard.press('Escape')
  await button(page, 'Favorit')
  await page.goBack()
  await expect(page.getByRole('status')).toContainText('2 von 7')
  await button(page, 'Person hinzufügen')
  await page.getByLabel('Anzeigename', { exact: true }).fill('Luise Beispiel')
  await button(page, 'Hinzufügen')
  await expect(page.getByRole('heading', { name: 'Luise Beispiel' })).toBeVisible()
  await page.reload()
  await expect(page.getByRole('heading', { name: 'Luise Beispiel' })).toBeVisible()
})

test('Stammbaum, Zoom, Fokus, Generationen und Profilnavigation', async ({ page }) => {
  await page.goto('/stammbaum')
  const nodes = page.locator('.tree-node')
  await expect(nodes).toHaveCount(7)
  const zoom = page.locator('output')
  const canvas = page.locator('.canvas')
  const box = await canvas.boundingBox()
  if (!box) throw new Error('Die Zeichenfläche fehlt.')
  const before = await nodes.first().boundingBox()
  await page.mouse.move(box.x + 8, box.y + 80)
  await page.mouse.down()
  await page.mouse.move(box.x + 48, box.y + 100, { steps: 5 })
  await page.mouse.up()
  await expect.poll(async () => (await nodes.first().boundingBox())?.x).not.toBe(before?.x)
  const initial = await zoom.innerText()
  await button(page, 'Vergrößern')
  await expect(zoom).not.toHaveText(initial)
  await button(page, 'Einpassen')
  await nodes.filter({ hasText: 'Emil Heller' }).click()
  await expect(page.getByRole('complementary', { name: 'Personendetails' })).toContainText(
    'Adoptivelternteil',
  )
  await expect
    .poll(() =>
      page.evaluate(() => {
        const line = document.querySelector('.adoption')?.getBoundingClientRect()
        const canvas = document.querySelector('.canvas')?.getBoundingClientRect()
        return !!line && !!canvas && line.right < canvas.right && line.left >= canvas.left
      }),
    )
    .toBe(true)
  await button(page, 'Als Fokusperson wählen')
  await page.getByLabel('Ansicht', { exact: true }).selectOption({ label: 'Vorfahren' })
  const graphRead = page.waitForResponse((response) => {
    const url = new URL(response.url())
    return url.pathname === '/api/v1/trees/ahrens/graph' &&
      url.searchParams.get('focus') === 'emil' &&
      url.searchParams.get('direction') === 'ancestors' &&
      url.searchParams.get('depth') === '1'
  })
  await page.getByLabel('Generationentiefe').selectOption('1')
  const response = await graphRead
  expect(response.ok()).toBe(true)
  expect(response.fromServiceWorker()).toBe(true)
  await expect(nodes).toHaveCount(4)
  await button(page, 'Listenansicht')
  await page
    .locator('main')
    .getByRole('link', { name: /Otto Weber/ })
    .click()
  await expect(page.getByText('Datum unbekannt')).toBeVisible()
})
