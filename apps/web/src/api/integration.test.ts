import { setupServer } from 'msw/node'
import { afterAll, afterEach, beforeAll, expect, test } from 'vitest'
import { handlers } from '@/mocks/handlers'
import { commands } from './commands'
import { createQueryClient, graphQuery, treesQuery, workspaceQuery } from './queries'
import type { FamilyInput } from './types'

const server = setupServer(...handlers)
beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
afterAll(() => server.close())
afterEach(() => localStorage.clear())

test('beschädigte JSON- und Strukturstände bleiben beim Lesen und Schreiben unverändert', async () => {
  localStorage.setItem('radix-demo-v2', '[]')
  for (const raw of ['{', '{}', '[{"id":"fiktiv","name":"Fiktiv","people":[]}]']) {
    localStorage.setItem('radix-demo-v3', raw)
    await expect(createQueryClient().fetchQuery(treesQuery))
      .rejects.toMatchObject({ status: 500, body: { code: 'invalid_mock_snapshot' } })
    await expect(commands.createTree('Fiktiver Schreibversuch'))
      .rejects.toMatchObject({ status: 500, body: { code: 'invalid_mock_snapshot' } })
    expect(localStorage.getItem('radix-demo-v3')).toBe(raw)
  }
  expect(await commands.resetDemo()).toHaveLength(2)
  expect((await createQueryClient().fetchQuery(treesQuery))[0].id).toBe('ahrens')
})

test('ein gültiger JSON-Stand mit verwaister Referenz bleibt für die Wiederherstellung erhalten', async () => {
  const valid = await createQueryClient().fetchQuery(workspaceQuery('ahrens'))
  const damaged = JSON.stringify([{ ...valid, places: [] }])
  localStorage.setItem('radix-demo-v3', damaged)
  await expect(createQueryClient().fetchQuery(workspaceQuery('ahrens')))
    .rejects.toMatchObject({ status: 500, body: { code: 'invalid_mock_snapshot' } })
  expect(localStorage.getItem('radix-demo-v3')).toBe(damaged)
})

test('ein größerer fiktiver Verband bleibt projektbezogen und nach Generationstiefe begrenzt', async () => {
  const project = await commands.createTree('Fiktiver Graph-Stresstest')
  const root = (await commands.savePerson(project.id, { name: 'Fiktive Fokusperson' })).people[0].id
  let parents = [root]
  let nested: string[] = []
  for (let level = 1; level <= 4; level++) {
    nested = []
    for (const parent of parents.slice(0, 3)) {
      const children = Array.from({ length: 5 }, (_, i) => `neu-${level}-${i}`)
      const input: FamilyInput = {
        union: 'parental', adults: [parent], children,
        parentages: children.map((child) => ({ parent, child, kind: 'biological' })),
        newPeople: children.map((ref, i) => ({ ref, name: `Fiktive Generation ${level}, Person ${i + 1}` })),
      }
      const updated = await commands.saveFamily(project.id, input)
      nested.push(...updated.families.at(-1)!.children)
    }
    parents = nested
  }
  const client = createQueryClient()
  expect((await client.fetchQuery(workspaceQuery(project.id))).people).toHaveLength(51)
  const rows = await client.fetchQuery(graphQuery(project.id, { focus: root, direction: 'descendants', depth: 2 }))
  const ids = rows.flatMap(({ people }) => people)
  expect(ids).toHaveLength(21)
  expect(rows).toHaveLength(3)
  expect(new Set(ids).size).toBe(ids.length)
  expect(ids.some((id) => nested.includes(id) || id === 'clara')).toBe(false)
  expect((await client.fetchQuery(workspaceQuery('ahrens'))).people).toHaveLength(7)
})
