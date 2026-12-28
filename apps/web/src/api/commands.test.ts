import { setupServer } from 'msw/node'
import { afterAll, afterEach, beforeAll, expect, test } from 'vitest'
import { handlers } from '@/mocks/handlers'
import { commands } from './commands'
import { client, readResponse } from './client'

const server = setupServer(...handlers)
beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
afterEach(() => localStorage.removeItem('radix-demo-v3'))
afterAll(() => server.close())

async function workspace(treeId: string) {
  return readResponse(await client.GET('/trees/{treeId}/workspace', { params: { path: { treeId } } }))
}

test('schreibt Personendaten nur in das eigene Projekt und korrigiert den Fokus beim Löschen', async () => {
  const tree = await commands.createTree('Fiktives Projekt')
  const created = await commands.savePerson(tree.id, { name: 'Frieda Beispiel', birth: 'zwischen 1850 und 1860' })
  const { id } = created.people[0]
  expect((await workspace(tree.id)).focus).toBe(id)
  await expect(commands.savePerson('ahrens', { name: 'Projektfremd' }, id))
    .rejects.toMatchObject({ status: 404 })
  await commands.savePerson(tree.id, { name: 'Frieda Beispiel', marriedName: 'Frieda Fiktiv' }, id)
  expect((await workspace(tree.id)).people[0]).toMatchObject({ id, marriedName: 'Frieda Fiktiv' })
  expect((await workspace(tree.id)).people[0].birth).toBeUndefined()
  expect((await workspace('ahrens')).people).toHaveLength(7)
  const removed = await commands.deletePerson(tree.id, id)
  expect(removed).toMatchObject({ focus: '', people: [] })
})

test('weist ungültige Daten und das Löschen verknüpfter Personen ohne Datenänderung ab', async () => {
  const before = await workspace('ahrens')
  await expect(commands.savePerson('ahrens', { name: ' ' })).rejects.toMatchObject({ status: 400 })
  await expect(commands.savePerson('ahrens', { name: 'Beispiel', birth: '1910', death: '1900' }))
    .rejects.toMatchObject({ status: 400 })
  await expect(commands.deletePerson('ahrens', 'emil'))
    .rejects.toMatchObject({ status: 409, body: { code: 'conflict' } })
  expect(await workspace('ahrens')).toEqual(before)
})

test('benennt Projekte um, erlaubt eine leere Projektliste und stellt den Demo-Stand wieder her', async () => {
  await commands.renameTree('ahrens', 'Fiktives Archiv')
  expect((await workspace('ahrens')).name).toBe('Fiktives Archiv')
  await commands.deleteTree('moeller')
  expect(await commands.deleteTree('ahrens')).toEqual([])
  await expect(workspace('moeller')).rejects.toMatchObject({ status: 404 })
  expect(await commands.resetDemo()).toEqual([
    { id: 'ahrens', name: 'Familie Ahrens' },
    { id: 'moeller', name: 'Familie Möller' },
  ])
  expect((await workspace('ahrens')).people).toHaveLength(7)
})
