import AxeBuilder from '@axe-core/playwright'
import { expect, test, type Page } from '@playwright/test'

async function openProjects(page: Page) {
  const menu = page.getByRole('button', { name: 'Navigation öffnen' })
  if (await menu.isVisible()) await menu.click()
  await page.getByRole('button', { name: /^Projekt wechseln,/ }).click()
}

async function startProject(page: Page) {
  await openProjects(page)
  await page.getByRole('button', { name: 'Neues Projekt', exact: true }).click()
  return page.getByRole('dialog', { name: 'Projekt erstellen' })
}

for (const theme of ['light', 'dark'] as const) {
  test(`Personen und Projekte verwalten · ${theme}`, async ({ page }, info) => {
    test.setTimeout(60_000)
    await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
    await page.goto('/')
    await expect(page.getByRole('heading', { name: 'Familie Ahrens' })).toBeVisible()

    async function capture(name: string) {
      const dialog = page.getByRole('dialog').last()
      await expect(dialog).toBeVisible()
      expect(await dialog.evaluate((node) => node.scrollWidth <= node.clientWidth)).toBe(true)
      await page.screenshot({ path: info.outputPath(name + '.png') })
      const audit = await new AxeBuilder({ page }).include('[role="dialog"]').withTags(['wcag2a', 'wcag2aa']).analyze()
      expect(audit.violations.map(({ id, nodes }) => [id, nodes.map((node) => node.target)])).toEqual([])
    }

    const create = await startProject(page)
    await capture('projekt-erstellen')
    await create.getByLabel('Projektname').fill('   ')
    await create.getByRole('button', { name: 'Erstellen' }).click()
    await expect(create.getByRole('alert')).toHaveText('Bitte einen Projektnamen eingeben.')
    await create.getByLabel('Projektname').fill('Familie Beispiel')
    await create.getByRole('button', { name: 'Erstellen' }).click()
    await expect(page.getByRole('heading', { name: 'Die erste Person erfassen' })).toBeVisible()
    await expect(page.getByRole('link', { name: '0 Personen' })).toBeVisible()

    await page.getByRole('button', { name: 'Person hinzufügen' }).click()
    const add = page.getByRole('dialog', { name: 'Person hinzufügen' })
    await add.getByLabel('Anzeigename').fill('Alma Beispiel')
    await add.getByLabel('Geburt', { exact: true }).fill('1800-02-31')
    await add.getByRole('button', { name: 'Hinzufügen' }).click()
    await expect(add.getByRole('alert')).toContainText('Dieses Datum ist ungültig')
    await add.getByLabel('Geburt', { exact: true }).fill('um 1850')
    await capture('person-erstellen')

    // Inject a single storage failure in the browser-hosted MSW resolver.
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
    await add.getByRole('button', { name: 'Hinzufügen' }).click()
    await expect(add.getByRole('alert')).toContainText('konnten nicht gespeichert werden')
    await expect(add.getByLabel('Anzeigename')).toHaveValue('Alma Beispiel')
    await add.getByRole('button', { name: 'Hinzufügen' }).click()
    await expect(page.getByRole('heading', { name: 'Alma Beispiel' })).toBeVisible()
    const profileUrl = page.url()

    await page.getByRole('button', { name: 'Bearbeiten' }).click()
    const edit = page.getByRole('dialog', { name: 'Person bearbeiten' })
    await edit.getByLabel('Anzeigename').fill('Alma Bach')
    await edit.getByLabel('Geburtsname').fill('Alma Beispiel')
    await edit.getByLabel('Ehename').fill('Alma Bach')
    await edit.getByLabel('Alternative Namen').fill('Amalia Bach\nAlma B.')
    await edit.getByLabel('Tod', { exact: true }).fill('nach 1920')
    await capture('person-bearbeiten')
    await edit.getByRole('button', { name: 'Speichern' }).click()
    await expect(page.getByRole('heading', { name: 'Alma Bach' })).toBeVisible()
    await expect(page.getByText('nach 1920', { exact: true })).toBeVisible()
    await page.reload()
    await expect(page.getByRole('heading', { name: 'Alma Bach' })).toBeVisible()

    await page.getByRole('link', { name: 'Im Stammbaum' }).click()
    await expect(page.locator('.tree-node')).toHaveText(/Alma Bach/)
    await page.keyboard.press('Control+k')
    const search = page.getByRole('dialog', { name: 'Projekt durchsuchen' })
    await search.getByLabel('Suchbegriff').fill('Amalia Bach')
    await expect(search.getByRole('link', { name: /Alma Bach/ })).toBeVisible()
    await page.keyboard.press('Escape')
    await page.goto('/personen')
    await expect(page.getByRole('status')).toHaveText('1 von 1 Personen')
    await expect(page.locator('main').getByRole('link', { name: /Alma Bach/ })).toBeVisible()

    await openProjects(page)
    await page.getByRole('button', { name: 'Familie Beispiel umbenennen', exact: true }).click()
    const rename = page.getByRole('dialog', { name: 'Projekt umbenennen' })
    await rename.getByLabel('Projektname').fill('Familie Bach')
    await capture('projekt-umbenennen')
    await rename.getByRole('button', { name: 'Speichern' }).click()
    await expect(page.getByRole('button', { name: 'Familie Bach umbenennen', exact: true })).toBeVisible()
    await page.getByRole('button', { name: 'Familie Ahrens', exact: true }).click()
    await expect(page.getByRole('heading', { name: 'Familie Ahrens' })).toBeVisible()
    await expect(page.getByRole('link', { name: '7 Personen' })).toBeVisible()
    await page.goto(profileUrl)
    await expect(page.getByRole('heading', { name: 'Seite nicht gefunden' })).toBeVisible()

    await page.goto('/personen/emil')
    await page.getByRole('button', { name: 'Person löschen', exact: true }).click()
    let deletion = page.getByRole('dialog', { name: 'Person löschen' })
    await deletion.getByRole('button', { name: 'Person löschen', exact: true }).click()
    await expect(deletion.getByRole('alert')).toContainText('verknüpft')
    await capture('person-loeschschutz')
    await deletion.getByRole('button', { name: 'Abbrechen' }).click()
    await expect(page.getByRole('heading', { name: 'Emil Heller' })).toBeVisible()

    await openProjects(page)
    await page.getByRole('button', { name: 'Familie Bach', exact: true }).click()
    await expect(page.getByRole('link', { name: '1 Person', exact: true })).toBeVisible()
    await page.locator('main').getByRole('link', { name: /Alma Bach/ }).click()
    await page.getByRole('button', { name: 'Person löschen', exact: true }).click()
    deletion = page.getByRole('dialog', { name: 'Person löschen' })
    await capture('person-loeschen')
    await deletion.getByRole('button', { name: 'Person löschen', exact: true }).click()
    await expect(page.getByRole('heading', { name: 'Personen', exact: true })).toBeVisible()
    await expect(page.getByRole('status')).toHaveText('0 von 0 Personen')

    await openProjects(page)
    await page.getByRole('button', { name: 'Familie Bach löschen', exact: true }).click()
    const removeTree = page.getByRole('dialog', { name: 'Projekt löschen' })
    await capture('projekt-loeschen')
    await removeTree.getByRole('button', { name: 'Projekt löschen', exact: true }).click()
    await expect(page.getByRole('heading', { name: 'Familie Ahrens' })).toBeVisible()
    await page.getByRole('button', { name: 'Darstellung ändern' }).click()
    await page.getByRole('button', { name: 'Demodaten zurücksetzen' }).click()
    const reset = page.getByRole('dialog', { name: 'Demodaten zurücksetzen' })
    await capture('demo-zuruecksetzen')
    await reset.getByRole('button', { name: 'Jetzt zurücksetzen' }).click()
    await expect(page.getByRole('heading', { name: 'Familie Ahrens' })).toBeVisible()
    await openProjects(page)
    await expect(page.getByRole('button', { name: 'Familie Bach', exact: true })).toHaveCount(0)
  })
}
