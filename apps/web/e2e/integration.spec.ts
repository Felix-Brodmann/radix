import { expect, test, type Locator, type Page } from '@playwright/test'
import type { Project } from '../src/api/types'

const projectName = 'Fiktives Forschungsprojekt'
const rootPerson = 'Alwin Prüfbeispiel'
const middle = 'Berta Prüfbeispiel'
const child = 'Cora Fiktiv' + 'lang'.repeat(20)
const historicalPlace = 'FiktivesAltLindenwerder' + 'ufer'.repeat(18)
const register = 'FiktivesKirchenbuch' + 'Lindenwerder'.repeat(6)

async function openProjects(page: Page) {
  const menu = page.getByRole('button', { name: 'Navigation öffnen' })
  if (await menu.isVisible()) await menu.click()
  await page.getByRole('button', { name: /^Projekt wechseln,/ }).click()
}

async function inlinePerson(dialog: Locator, role: string, name: string) {
  await dialog.getByRole('button', { name: role + ' neu anlegen', exact: true }).click()
  await dialog.getByLabel('Name für ' + role, { exact: true }).fill(name)
  await dialog.getByRole('button', { name: 'Übernehmen', exact: true }).click()
}

async function createFamily(page: Page, data: {
  title: string; first: string; second: string; child: string; existingChild?: boolean; adoption?: boolean
}) {
  await page.goto('/familien')
  await page.getByRole('button', { name: 'Familie anlegen', exact: true }).click()
  const form = page.getByRole('dialog', { name: 'Familie anlegen' })
  await form.getByLabel('Familienname (optional)').fill(data.title)
  await form.getByLabel('Verbandstyp', { exact: true }).selectOption(data.adoption ? 'partnership' : 'marriage')
  await form.getByLabel('Erwachsene Person 1', { exact: true }).selectOption({ label: data.first })
  await inlinePerson(form, 'Erwachsene Person 2', data.second)
  await form.getByRole('button', { name: 'Kind zuordnen' }).click()
  if (data.existingChild) await form.getByLabel('Kind 1', { exact: true }).selectOption({ label: data.child })
  else await inlinePerson(form, 'Kind 1', data.child)
  if (!data.adoption) await form.getByLabel('Elternschaft · ' + data.first).selectOption('biological')
  await form.getByLabel('Elternschaft · ' + data.second).selectOption(data.adoption ? 'adoptive' : 'biological')
  await form.getByRole('button', { name: 'Familie speichern' }).click()
  await expect(page.getByRole('heading', { name: data.title, exact: true })).toBeVisible()
}

async function commit(form: Locator, button = 'Speichern') {
  await form.getByRole('button', { name: button, exact: true }).click()
  await expect(form).toHaveCount(0)
}

async function noOverflow(page: Page) {
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
}

async function snapshot(page: Page, path: string): Promise<Project> {
  return page.evaluate(async (url) => {
    const response = await fetch(url)
    if (!response.ok) throw new Error('Arbeitsbereich konnte nicht gelesen werden.')
    return response.json()
  }, path)
}

test('Gesamtabnahme vom neuen Projekt bis zur belegten Familienforschung', async ({ page }, info) => {
  test.setTimeout(150_000)
  const problems: string[] = []
  page.on('pageerror', (error) => problems.push(error.message))
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Familie Ahrens' })).toBeVisible()
  await openProjects(page)
  await page.getByRole('button', { name: 'Neues Projekt' }).click()
  let form = page.getByRole('dialog')
  await form.getByLabel('Projektname').fill(projectName)
  await commit(form, 'Erstellen')
  await expect(page.getByRole('heading', { name: projectName })).toBeVisible()
  await expect(page.getByRole('link', { name: '0 Personen' })).toBeVisible()
  await page.getByRole('link', { name: 'Stammbaum öffnen' }).click()
  await expect(page.getByText('Erfasse die erste Person, um den Stammbaum zu beginnen.')).toBeVisible()
  await page.getByRole('button', { name: 'Person hinzufügen' }).click()
  form = page.getByRole('dialog')
  await form.getByLabel('Anzeigename').fill(rootPerson)
  await commit(form, 'Hinzufügen')
  await expect(page.getByRole('heading', { name: rootPerson })).toBeVisible()

  await createFamily(page, { title: 'Familie der ersten Generation', first: rootPerson, second: 'Ada Prüfbeispiel', child: middle })
  await createFamily(page, { title: 'Familie der zweiten Generation', first: middle, second: 'Dora Prüfbeispiel', child })
  await createFamily(page, { title: 'Zusätzliche Partnerschaft', first: middle, second: 'Erwin Prüfbeispiel', child, existingChild: true, adoption: true })
  await expect(page.getByText('Adoptiv', { exact: true })).toBeVisible()

  await page.goto('/orte')
  await page.getByRole('button', { name: 'Ort anlegen' }).click()
  form = page.getByRole('dialog')
  await form.getByLabel('Ortsname', { exact: true }).fill(historicalPlace)
  await form.getByLabel(/Historische und alternative/).fill('Altwerder Fiktiv')
  await commit(form)
  await expect(page.getByRole('heading', { name: historicalPlace })).toBeVisible()
  await noOverflow(page)

  await page.goto('/ereignisse')
  for (const [kind, date] of [['birth', 'um 1887'], ['baptism', 'Mai 1887']]) {
    await page.getByRole('button', { name: 'Ereignis anlegen' }).click()
    form = page.getByRole('dialog')
    await form.getByLabel('Ereignistyp').selectOption(kind)
    await form.getByLabel('Historische Datumsangabe').fill(date)
    await form.getByLabel('Datumsgenauigkeit').selectOption(kind === 'birth' ? 'approximate' : 'partial')
    await form.getByLabel('Person', { exact: true }).selectOption({ label: child })
    await form.getByLabel('Ort', { exact: true }).selectOption({ label: historicalPlace + ' · Altwerder Fiktiv' })
    await commit(form)
  }
  await expect(page.getByRole('heading', { name: 'Taufe', exact: true })).toBeVisible()
  await noOverflow(page)

  await page.goto('/quellen')
  await page.getByRole('button', { name: 'Quelle anlegen' }).click()
  form = page.getByRole('dialog')
  await form.getByLabel('Titel', { exact: true }).fill(register)
  await form.getByLabel('Signatur').fill('FIKT-KB-25')
  await commit(form)
  await page.getByRole('link', { name: new RegExp(register) }).click()
  const sourceUrl = page.url()
  await noOverflow(page)
  for (const [index, status, value] of [[1, 'preferred', '12. März 1887'], [2, 'conflicting', '12. März 1888']] as const) {
    await page.getByRole('button', { name: 'Beleg erfassen' }).click()
    form = page.getByRole('dialog')
    await form.getByLabel('Konkreter Bezug').selectOption({ label: 'Geburt · um 1887 · ' + child })
    await form.getByLabel('Fundstelle').fill('Blatt 4, Eintrag ' + index)
    await form.getByLabel('Aussage', { exact: true }).fill('Geburtsdatum')
    await form.getByLabel('Überlieferte Angabe').fill(value)
    await form.getByLabel('Einordnung').selectOption(status)
    await commit(form)
  }
  await page.getByRole('button', { name: 'Beleg erfassen' }).click()
  form = page.getByRole('dialog')
  await form.getByLabel('Bezugstyp').selectOption('relationship')
  const relation = await form.getByLabel('Konkreter Bezug').locator('option').filter({ hasText: /Erwin Prüfbeispiel → Cora/ }).getAttribute('value')
  if (!relation) throw new Error('Die neu erfasste Adoption fehlt im Belegformular.')
  await form.getByLabel('Konkreter Bezug').selectOption(relation)
  await form.getByLabel('Fundstelle').fill('Randvermerk 7')
  await form.getByLabel('Aussage', { exact: true }).fill('Adoption')
  await commit(form)
  await expect(page.getByText(/Erwin Prüfbeispiel → Cora/)).toBeVisible()

  await page.goto('/notizen')
  await page.getByRole('button', { name: 'Notiz anlegen' }).click()
  form = page.getByRole('dialog')
  await form.getByLabel('Titel', { exact: true }).fill('Geburtsangaben vergleichen')
  await form.getByLabel('Inhalt').fill('Fiktive Einträge Seite an Seite prüfen.')
  await form.getByText('Quellen', { exact: true }).click()
  await form.getByLabel(register, { exact: true }).check()
  await commit(form)
  const article = page.getByRole('article').filter({ has: page.getByRole('heading', { name: 'Geburtsangaben vergleichen' }) })
  await article.getByRole('button', { name: 'Notiz bearbeiten' }).click()
  form = page.getByRole('dialog')
  await form.getByLabel('Forschungsstatus', { exact: true }).selectOption('closed')
  await commit(form)
  await expect(article.getByText(/Abgeschlossen/)).toBeVisible()
  await noOverflow(page)

  await page.goto('/')
  const stats = page.getByRole('region', { name: 'Projektstatistik' })
  for (const name of ['6 Personen', '3 Familien', '3 Generationen', '1 Quelle']) {
    await expect(stats.getByRole('link', { name, exact: true })).toBeVisible()
  }
  await page.keyboard.press('Control+k')
  form = page.getByRole('dialog')
  await form.getByLabel('Suchbegriff').fill('Cora Fiktiv')
  await form.getByRole('region', { name: 'Personen' }).getByRole('link', { name: /Cora Fiktiv/ }).click()
  await expect(page.getByRole('heading', { name: child, exact: true })).toBeVisible()
  await expect(page.getByText(/Geburtsdatum · 12. März 1887/)).toBeVisible()
  await expect(page.getByText(/Geburtsdatum · 12. März 1888/)).toBeVisible()
  await expect(page.getByText('Adoptivelternteil', { exact: true })).toBeVisible()
  await noOverflow(page)
  await page.screenshot({ fullPage: true, path: info.outputPath('integriertes-profil.png') })
  await page.getByRole('link', { name: 'Im Stammbaum' }).click()
  await expect(page.locator('.tree-node')).toHaveCount(6)
  await expect(page.locator('.connections path.adoption')).toHaveCount(1)
  await noOverflow(page)

  const workspace = await page.evaluate(() => sessionStorage.getItem('radix-project'))
  const path = '/api/v1/trees/' + encodeURIComponent(workspace ?? '') + '/workspace'
  const original = await snapshot(page, path)
  expect(original).toMatchObject({ name: projectName })
  expect(original.citations).toHaveLength(3)
  expect(original.events).toHaveLength(2)
  expect(original.notes[0].status).toBe('closed')
  await page.reload()
  await expect(page.locator('.tree-node')).toHaveCount(6)
  expect(await snapshot(page, path)).toEqual(original)
  await openProjects(page)
  await page.getByRole('button', { name: 'Familie Möller', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Familie Möller' })).toBeVisible()
  await page.goto('/quellen')
  await expect(page.getByRole('link', { name: new RegExp(register) })).toHaveCount(0)
  await page.goto('/personen')
  await expect(page.locator('main')).not.toContainText(child)
  await openProjects(page)
  await page.getByRole('button', { name: projectName, exact: true }).click()
  await expect(page.getByRole('heading', { name: projectName })).toBeVisible()
  await page.goto(sourceUrl)
  await expect(page.getByRole('heading', { name: register })).toBeVisible()
  expect(await snapshot(page, path)).toEqual(original)
  expect(problems).toEqual([])
})

test('Beschädigter Speicher bleibt bis zum bestätigten Reset unverändert', async ({ page }) => {
  const broken = '[{"id":"defekt","name":"Fiktiver beschädigter Stand","people":[]}]'
  await page.addInitScript((raw) => {
    if (!sessionStorage.getItem('radix-qa-corruption')) {
      localStorage.setItem('radix-demo-v3', raw)
      sessionStorage.setItem('radix-qa-corruption', '1')
    }
  }, broken)
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Demodaten können nicht geladen werden' })).toBeVisible()
  await page.getByRole('button', { name: 'Erneut versuchen' }).click()
  await expect(page.getByRole('alert')).toContainText('beschädigt')
  await page.getByRole('button', { name: 'Demodaten zurücksetzen' }).click()
  const confirmation = page.getByRole('dialog')
  await expect(confirmation).toContainText('Eigene lokale Änderungen gehen dabei verloren.')
  await confirmation.getByRole('button', { name: 'Abbrechen' }).click()
  expect(await page.evaluate(() => localStorage.getItem('radix-demo-v3'))).toBe(broken)
  await page.getByRole('button', { name: 'Demodaten zurücksetzen' }).click()
  await confirmation.getByRole('button', { name: 'Jetzt zurücksetzen' }).click()
  await expect(page.getByRole('heading', { name: 'Familie Ahrens' })).toBeVisible()
  expect(await page.evaluate(() => localStorage.getItem('radix-demo-v3'))).not.toBe(broken)
})

test('Ein größerer Familiengraph bleibt in der Tiefenbegrenzung bedienbar', async ({ page }, info) => {
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Familie Ahrens' })).toBeVisible()
  // Set up a wider fictional tree through the same HTTP handlers, then exercise the canvas.
  const fixture = await page.evaluate(async () => {
    async function create(path: string, body: unknown): Promise<Project> {
      const response = await fetch('/api/v1' + path, {
        method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body),
      })
      if (!response.ok) throw new Error('Testfixture konnte nicht erstellt werden.')
      return response.json()
    }
    const project = await create('/trees', { name: 'Fiktiver Familiengraph' })
    const base = '/trees/' + project.id
    const root = (await create(base + '/persons', { name: 'Fiktive Fokusperson' })).people[0].id
    const add = async (parent: string, size: number, label: string) => {
      const children = Array.from({ length: size }, (_, i) => label + '-' + i)
      const workspace = await create(base + '/families', {
        union: 'parental', adults: [parent], children,
        newPeople: children.map((ref, i) => ({ ref, name: label + ' ' + (i + 1) })),
        parentages: children.map((child) => ({ parent, child, kind: 'biological' })),
      })
      return workspace.families.at(-1)!.children
    }
    const children = await add(root, 5, 'Fiktives Kind')
    const grandchildren = []
    for (let i = 0; i < children.length; i++) {
      grandchildren.push(...await add(children[i], 4, 'Fiktives Enkelkind ' + (i + 1)))
    }
    await add(grandchildren[0], 4, 'Fiktives Urenkelkind')
    sessionStorage.setItem('radix-project', project.id)
    return { root }
  })
  await page.goto('/stammbaum?fokus=' + fixture.root)
  await page.getByLabel('Ansicht', { exact: true }).selectOption('descendants')
  await expect(page.locator('.tree-node')).toHaveCount(26)
  await expect(page.locator('.tree-node').filter({ hasText: 'Urenkelkind' })).toHaveCount(0)
  await noOverflow(page)
  await page.screenshot({ path: info.outputPath('groesserer-stammbaum.png') })
  await page.getByLabel('Generationentiefe').selectOption('1')
  await expect(page.locator('.tree-node')).toHaveCount(6)
  await page.getByRole('button', { name: 'Listenansicht' }).click()
  await expect(page.locator('main').getByRole('link', { name: /Fiktives Kind/ })).toHaveCount(5)
})
