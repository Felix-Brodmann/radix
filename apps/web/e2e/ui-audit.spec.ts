import AxeBuilder from '@axe-core/playwright'
import { expect, test, type Page, type TestInfo } from '@playwright/test'

const views = [
  ['uebersicht', '/', 'Familie Ahrens'],
  ['stammbaum', '/stammbaum', 'Stammbaum'],
  ['personen', '/personen', 'Personen'],
  ['personenprofil', '/personen/emil', 'Emil Heller'],
  ['familien', '/familien', 'Familien'],
  ['familienprofil', '/familien/familie-2', 'Paul Heller & Clara Ahrens'],
  ['ereignisse', '/ereignisse', 'Ereignisse'],
  ['orte', '/orte', 'Orte'],
  ['quellen', '/quellen', 'Quellen'],
  ['quellendetail', '/quellen/geburt', 'Geburtsregister Lindenwerder'],
  ['forschungsnotizen', '/notizen', 'Forschungsnotizen'],
]

async function audit(page: Page, info: TestInfo, file: string, fullPage = true) {
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
  await page.evaluate(() => document.fonts.ready)
  await page.screenshot({ fullPage, path: info.outputPath(file + '.png') })
  const { violations } = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa']).analyze()
  expect.soft(violations.map(({ id, nodes }) => [id, nodes.map(({ target }) => target)]), file).toEqual([])
}

for (const colorScheme of ['light', 'dark'] as const) {
  test('Arbeitsansichten im Systemtheme · ' + colorScheme, async ({ page }, info) => {
    test.setTimeout(110_000)
    const errors: string[] = []
    page.on('pageerror', (error) => errors.push(error.message))
    await page.emulateMedia({ colorScheme, reducedMotion: 'reduce' })
    for (const [file, route, title] of views) {
      await page.goto(route)
      await expect(page.getByRole('heading', { level: 1, name: title, exact: true })).toBeAttached()
      await expect(page.locator('html')).toHaveCSS('color-scheme', colorScheme)
      if (file === 'stammbaum') await expect(page.locator('.tree-node')).toHaveCount(7)
      await audit(page, info, file)
      if (file === 'quellendetail') {
        await page.getByRole('button', { name: /Blatt 17, Eintrag 42 · Bevorzugte Angabe/ }).click()
        await expect(page.getByRole('dialog')).toBeVisible()
        await audit(page, info, 'beleg', false)
        await page.keyboard.press('Escape')
      }
    }
    await page.getByRole('button', { name: 'Darstellung ändern' }).click()
    await expect(page.getByRole('button', { name: 'System' })).toHaveAttribute('aria-pressed', 'true')
    await audit(page, info, 'einstellungen', false)
    await page.keyboard.press('Escape')
    await expect(page.getByRole('button', { name: 'Darstellung ändern' })).toBeFocused()
    const menu = page.getByRole('button', { name: 'Navigation öffnen' })
    if (await menu.isVisible()) await menu.click()
    await page.getByRole('button', { name: /^Projekt wechseln,/ }).click()
    await expect(page.getByRole('dialog', { name: 'Projekt wechseln' })).toBeVisible()
    await audit(page, info, 'projektverwaltung', false)
    expect(errors).toEqual([])
  })
}
