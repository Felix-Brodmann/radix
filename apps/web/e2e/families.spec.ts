import AxeBuilder from '@axe-core/playwright'
import { expect, test, type Locator, type Page, type TestInfo } from '@playwright/test'

test.use({ actionTimeout: 8_000 })

const editor = (page: Page) => page.getByRole('dialog', { name: /^Familie (anlegen|bearbeiten)$/ })

async function inlinePerson(dialog: Locator, role: string, name: string) {
  await dialog.getByRole('button', { name: role + ' neu anlegen', exact: true }).click()
  await dialog.getByLabel('Name für ' + role, { exact: true }).fill(name)
  await dialog.getByRole('button', { name: 'Übernehmen', exact: true }).click()
}

async function capture(page: Page, info: TestInfo, file: string) {
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
  await page.screenshot({ path: info.outputPath(file + '.png') })
  const audit = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa']).analyze()
  expect(audit.violations.map(({ id, nodes }) => [id, nodes.map(({ target }) => target)])).toEqual([])
}

for (const theme of ['light', 'dark'] as const) {
  test(`Patchwork, Adoption und verbindliche Speicherung · ${theme}`, async ({ page }, info) => {
    test.setTimeout(75_000)
    await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
    await page.goto('/familien')
    await page.getByLabel('Familien suchen').fill('Clara Heller')
    await expect(page.getByRole('status')).toHaveText('3 von 3 Familien')
    await page.getByLabel('Verbandstyp filtern').selectOption('marriage')
    await expect(page.getByRole('status')).toHaveText('1 von 3 Familien')
    await page.getByRole('link', { name: /Paul Heller/ }).click()
    await expect(page.getByRole('heading', { name: /Heirat mit Paul Heller/ })).toBeVisible()

    await page.goto('/familien')
    await page.getByRole('button', { name: 'Familie anlegen', exact: true }).click()
    const dialog = editor(page)
    await dialog.getByLabel('Familienname (optional)').fill('Familie Stern')
    await dialog.getByLabel('Verbandstyp', { exact: true }).selectOption('partnership')
    await dialog.getByLabel('Erwachsene Person 1', { exact: true }).selectOption({ label: 'Clara Ahrens' })
    await inlinePerson(dialog, 'Erwachsene Person 2', 'Nils Fiktiv')
    await dialog.getByRole('button', { name: 'Kind zuordnen' }).click()
    await inlinePerson(dialog, 'Kind 1', 'Lotte Fiktiv')
    let rows = dialog.locator('.child-assignment')
    await rows.nth(0).getByLabel('Elternschaft · Clara Ahrens').selectOption('biological')
    await rows.nth(0).getByLabel('Elternschaft · Nils Fiktiv').selectOption('biological')
    await dialog.getByRole('button', { name: 'Kind zuordnen' }).click()
    await inlinePerson(dialog, 'Kind 2', 'Bela Fiktiv')
    await rows.nth(1).getByLabel('Elternschaft · Nils Fiktiv').selectOption('adoptive')
    await dialog.getByRole('button', { name: 'Familie speichern' }).scrollIntoViewIfNeeded()
    await capture(page, info, 'familieneditor')

    // Inject a single storage error. The draft person and the family must commit together.
    await page.evaluate(() => {
      const original = Storage.prototype.setItem
      Storage.prototype.setItem = function (key, value) {
        if (key === 'radix-demo-v3') {
          Storage.prototype.setItem = original
          throw new DOMException('Simulierter Speicherfehler', 'QuotaExceededError')
        }
        original.call(this, key, value)
      }
    })
    await dialog.getByRole('button', { name: 'Familie speichern' }).click()
    await expect(dialog.getByRole('alert')).toContainText('konnten nicht gespeichert werden')
    await expect(dialog.getByLabel('Familienname (optional)')).toHaveValue('Familie Stern')
    await expect(rows.nth(1).getByLabel('Elternschaft · Nils Fiktiv')).toHaveValue('adoptive')
    await dialog.getByRole('button', { name: 'Familie speichern' }).click()
    await expect(page.getByRole('heading', { name: 'Familie Stern' })).toBeVisible()
    await expect(page.getByText('Adoptiv', { exact: true })).toBeVisible()
    await page.reload()
    await expect(page.getByRole('heading', { name: 'Familie Stern' })).toBeVisible()
    await expect(page.getByText('Biologische Elternschaft teilweise oder ganz unbekannt')).toBeVisible()
    await capture(page, info, 'patchwork-profil')

    await page.getByRole('link', { name: /Lotte Fiktiv/ }).click()
    await expect(page.getByText('Halbgeschwister', { exact: true })).toHaveCount(2)
    await page.getByRole('link', { name: 'Im Stammbaum' }).click()
    await expect(page.locator('.tree-node').filter({ hasText: 'Bela Fiktiv' })).toHaveCount(1)
    await expect(page.locator('.adoption').first()).toBeVisible()
    await capture(page, info, 'patchwork-stammbaum')

    await page.goto('/familien')
    await page.getByRole('link', { name: /Familie Stern/ }).click()
    await page.getByRole('button', { name: 'Familie bearbeiten', exact: true }).click()
    rows = editor(page).locator('.child-assignment')
    await rows.nth(1).getByLabel('Elternschaft · Nils Fiktiv').selectOption('')
    await expect(editor(page).getByRole('status')).toContainText('werden beim Speichern entfernt')
    await editor(page).getByRole('button', { name: 'Familie speichern' }).click()
    await expect(page.getByText('Adoptiv', { exact: true })).toHaveCount(0)
    await expect(page.getByRole('link', { name: /Bela Fiktiv/ })).toBeVisible()
    await page.getByRole('button', { name: 'Familie löschen', exact: true }).click()
    const confirm = page.getByRole('dialog', { name: 'Familie löschen' })
    await capture(page, info, 'familie-loeschen')
    await confirm.getByRole('button', { name: 'Familie löschen', exact: true }).click()
    await expect(page.getByRole('heading', { name: 'Familien', exact: true })).toBeVisible()
    await page.goto('/personen')
    await expect(page.getByRole('link', { name: /Bela Fiktiv/ })).toBeVisible()
  })

  test(`Gemeinsame Vorfahren und Zuordnung im Stammbaum · ${theme}`, async ({ page }, info) => {
    test.setTimeout(75_000)
    await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
    await page.goto('/familien')
    await page.getByRole('link', { name: /Johann Ahrens.*Marta Winter/ }).click()
    await page.getByRole('button', { name: 'Familie bearbeiten', exact: true }).click()
    const dialog = editor(page)
    await dialog.getByRole('button', { name: 'Kind zuordnen' }).click()
    await inlinePerson(dialog, 'Kind 2', 'Hilda Fiktiv')
    const child = dialog.locator('.child-assignment').nth(1)
    await child.getByLabel('Elternschaft · Johann Ahrens').selectOption('biological')
    await child.getByLabel('Elternschaft · Marta Winter').selectOption('biological')
    await dialog.getByRole('button', { name: 'Familie speichern' }).click()
    await expect(page.getByRole('link', { name: /Hilda Fiktiv/ })).toBeVisible()

    await page.goto('/stammbaum')
    await page.locator('.tree-node[data-person-id="clara"]').click()
    await page.getByRole('button', { name: 'Kind zuordnen', exact: true }).click()
    await dialog.getByLabel('Familienname (optional)').fill('Ahnentafel Fiktiv')
    await dialog.getByLabel('Erwachsene Person 2', { exact: true }).selectOption({ label: 'Hilda Fiktiv' })
    await dialog.getByRole('button', { name: 'Kind zuordnen', exact: true }).click()
    await inlinePerson(dialog, 'Kind 1', 'Nora Fiktiv')
    await dialog.getByLabel('Elternschaft · Clara Ahrens').selectOption('biological')
    await dialog.getByLabel('Elternschaft · Hilda Fiktiv').selectOption('biological')
    const zoom = await page.locator('.zoom output').innerText()
    await dialog.getByRole('button', { name: 'Familie speichern' }).click()
    await expect(dialog).toHaveCount(0)
    await expect(page.locator('.zoom output')).toHaveText(zoom)
    await expect(page.getByLabel('Fokusperson')).toHaveValue('clara')
    await page.getByRole('button', { name: 'Details schließen' }).click()
    await page.getByLabel('Fokusperson').selectOption({ label: 'Nora Fiktiv' })
    await page.getByLabel('Ansicht', { exact: true }).selectOption('ancestors')
    await expect(page.locator('.tree-node')).toHaveCount(5)
    await expect(page.locator('.tree-node[data-person-id="johann"]')).toContainText('Gemeinsamer Vorfahr')
    await expect(page.locator('.tree-node[data-person-id="marta"]')).toHaveCount(1)
    await capture(page, info, 'gemeinsame-vorfahren')
  })
}
