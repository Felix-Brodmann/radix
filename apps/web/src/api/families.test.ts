import { setupServer } from 'msw/node'
import { afterAll, afterEach, beforeAll, expect, test } from 'vitest'
import { handlers } from '@/mocks/handlers'
import { relatives } from '@/features/families/relationships'
import { diagramLines } from '@/features/tree/connections'
import { treeLayout } from '@/features/tree/layout'
import { commands } from './commands'
import type { FamilyInput } from './types'
import { createQueryClient, graphQuery, workspaceQuery } from './queries'

const server = setupServer(...handlers)
beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
afterAll(() => server.close())
afterEach(() => {
  localStorage.clear()
})

const biological = (parent: string, child: string) => ({ parent, child, kind: 'biological' as const })

test('legt mehrere Kinder atomar an und leitet Voll- und Halbgeschwister ab', async () => {
  const write: FamilyInput = {
    title: 'Familie Fiktiv',
    union: 'unknown',
    adults: ['clara', 'm'],
    children: ['a', 'b'],
    parentages: [biological('clara', 'a'), biological('clara', 'b'), biological('m', 'a'), biological('m', 'b')],
    newPeople: [{ ref: 'm', name: 'Moritz Fiktiv' }, { ref: 'a', name: 'Alma Fiktiv' }, { ref: 'b', name: 'Berta Fiktiv' }],
  }
  const created = await commands.saveFamily('ahrens', write)
  const family = created.families.at(-1)!
  expect(family.children).toHaveLength(2)
  expect(family.parentages).toHaveLength(4)
  const relations = relatives(created, family.children[0])
  expect(relations.find(({ person }) => person.id === family.children[1])?.role).toBe('Vollgeschwister')
  expect(relations.find(({ person }) => person.id === 'emil')?.role).toBe('Halbgeschwister')
  const stored = await createQueryClient().fetchQuery(workspaceQuery('ahrens'))
  expect(stored).toEqual(created)
  await commands.deleteFamily('ahrens', family.id)
  const remaining = await createQueryClient().fetchQuery(workspaceQuery('ahrens'))
  expect(remaining.people).toEqual(created.people)
  expect(remaining.families.some(({ id }) => id === family.id)).toBe(false)
})

test('trennt unbekannte Eltern, Adoption und soziale Elternschaft und schützt Personen', async () => {
  const created = await commands.saveFamily('moeller', {
    union: 'parental',
    adults: ['rosa'],
    children: ['kind'],
    parentages: [{ parent: 'rosa', child: 'kind', kind: 'adoptive' }],
    newPeople: [{ ref: 'kind', name: 'Kind Fiktiv' }],
  })
  const family = created.families.at(-1)!
  const [child] = family.children
  expect(relatives(created, child).map(({ role }) => role)).toEqual(['Adoptivelternteil'])
  await expect(commands.deletePerson('moeller', child)).rejects.toMatchObject({ status: 409 })
  const updated = await commands.saveFamily('moeller', {
    ...family, parentages: [{ parent: 'rosa', child, kind: 'social' }],
  }, family.id)
  expect(relatives(updated, child).map(({ role }) => role)).toEqual(['Sozialer Elternteil'])
  const detached = await commands.saveFamily('moeller', { ...family, parentages: [] }, family.id)
  expect(relatives(detached, child)).toEqual([])
  expect(detached.people.some(({ id }) => id === child)).toBe(true)
})

test('verweigert Zyklen, Selbstbeziehungen, Doppelkanten, fremde Personen und inkonsistente Rollen', async () => {
  const make = (parent: string, child: string): FamilyInput => ({
    union: 'parental', adults: [parent], children: [child], parentages: [biological(parent, child)],
  })
  const before = await createQueryClient().fetchQuery(workspaceQuery('ahrens'))
  await expect(commands.saveFamily('ahrens', make('emil', 'johann'))).rejects.toMatchObject({ status: 409, message: expect.stringContaining('zyklus') })
  await expect(commands.saveFamily('ahrens', make('clara', 'clara'))).rejects.toMatchObject({ status: 400 })
  await expect(commands.saveFamily('ahrens', make('clara', 'emil'))).rejects.toMatchObject({ status: 409 })
  await expect(commands.saveFamily('ahrens', make('rosa', 'emil'))).rejects.toMatchObject({ status: 400 })
  await expect(commands.saveFamily('ahrens', { ...make('clara', 'emil'), adults: [] })).rejects.toMatchObject({ status: 400 })
  await expect(commands.saveFamily('ahrens', {
    ...make('emil', 'johann'), adults: ['emil', 'neu'], newPeople: [{ ref: 'neu', name: 'Verworfen Fiktiv' }],
  })).rejects.toMatchObject({ status: 409 })
  expect(await createQueryClient().fetchQuery(workspaceQuery('ahrens'))).toEqual(before)
})

test('Gemeinsamer Vorfahr hat nur einen Knoten und mehrere Abstammungsverbindungen', async () => {
  const tree = await commands.createTree('Ahnenprobe')
  const first = await commands.saveFamily(tree.id, {
    union: 'parental',
    adults: ['p'], children: ['a', 'b'], parentages: [biological('p', 'a'), biological('p', 'b')],
    newPeople: [{ ref: 'p', name: 'Vorfahr Fiktiv' }, { ref: 'a', name: 'Ada Fiktiv' }, { ref: 'b', name: 'Ben Fiktiv' }],
  })
  const { adults: [ancestor], children: [a, b] } = first.families[0]
  const second = await commands.saveFamily(tree.id, {
    union: 'parental', adults: [a, b], children: ['c'],
    parentages: [biological(a, 'c'), biological(b, 'c')],
    newPeople: [{ ref: 'c', name: 'Cora Fiktiv' }],
  })
  const [focus] = second.families[1].children
  const rows = await createQueryClient().fetchQuery(graphQuery(tree.id, { focus, direction: 'ancestors', depth: 2 }))
  expect(rows.flatMap(({ people }) => people).filter((id) => id === ancestor)).toHaveLength(1)
  expect(rows.flatMap(({ sharedAncestors }) => sharedAncestors ?? [])).toEqual([ancestor])
  expect(diagramLines(second, treeLayout(rows, false), false).filter(({ kind }) => kind === 'biological')).toHaveLength(4)
})

test('migriert einen gespeicherten Stand aus Etappe 2.2 einschließlich Adoption', async () => {
  localStorage.setItem('radix-demo-v1', JSON.stringify([{
    id: 'vorher', name: 'Vorher Fiktiv', place: '', focus: 'a', notes: [], sources: [],
    people: ['a', 'b', 'c', 'd'].map((id) => ({ id, name: id, updated: '' })),
    families: [{ partners: ['a', 'b'], child: 'c' }], adoptions: [{ parent: 'a', child: 'd' }],
  }]))
  const cache = createQueryClient()
  const migrated = await cache.fetchQuery(workspaceQuery('vorher'))
  expect(migrated.people).toHaveLength(4)
  expect(migrated.families[0].children).toEqual(['c', 'd'])
  expect(migrated.families[0].parentages).toContainEqual({ parent: 'a', child: 'd', kind: 'adoptive' })
  await commands.renameTree('vorher', 'Migriert Fiktiv')
  expect(JSON.parse(localStorage.getItem('radix-demo-v2') ?? '[]')[0].name).toBe('Migriert Fiktiv')
})

test('kinderlose Partnerschaft und vorhandene Ereignisse bleiben unabhängige Informationen', async () => {
  const withPartner = await commands.saveFamily('ahrens', {
    union: 'partnership', adults: ['otto', 'marta'], children: [], parentages: [],
  })
  expect(withPartner.families.at(-1)).toMatchObject({ union: 'partnership', children: [], parentages: [] })
  const marriage = withPartner.families.find((family) => family.union === 'marriage')!
  const changed = await commands.deleteFamily('ahrens', marriage.id)
  const clara = changed.people.find(({ id }) => id === 'clara')!
  const event = clara.events?.find(({ title }) => title.startsWith('Heirat'))
  expect(event).toMatchObject({ title: 'Heirat mit Paul Heller', date: '1909' })
  expect(event?.familyId).toBeUndefined()
  expect(changed.sources).toEqual(withPartner.sources)
})
