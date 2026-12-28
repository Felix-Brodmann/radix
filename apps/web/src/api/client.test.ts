import { setupServer } from 'msw/node'
import { afterAll, beforeAll, expect, test } from 'vitest'
import { handlers } from '@/mocks/handlers'
import { client, readResponse } from './client'
import { createQueryClient, graphQuery, treesQuery, workspaceQuery } from './queries'

const server = setupServer(...handlers)
beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
afterAll(() => server.close())

test('lädt Arbeitsbereiche und gefilterte Graphen projektbezogen', async () => {
  const cache = createQueryClient()
  const trees = await cache.fetchQuery(treesQuery)
  expect(trees.map(({ id }) => id)).toEqual(['ahrens', 'moeller'])

  const project = await cache.fetchQuery(workspaceQuery('ahrens'))
  expect(project.people).toHaveLength(7)
  const root = { focus: 'emil', direction: 'ancestors' } as const
  const shallow = await cache.fetchQuery(graphQuery('ahrens', { ...root, depth: 1 }))
  const deep = await cache.fetchQuery(graphQuery('ahrens', { ...root, depth: 2 }))
  expect(shallow.flatMap(({ people }) => people)).toHaveLength(4)
  expect(deep.flatMap(({ people }) => people)).toHaveLength(6)
  await expect(cache.fetchQuery(graphQuery('moeller', { ...root, depth: 1 })))
    .rejects.toMatchObject({ status: 404, body: { code: 'not_found' } })
  expect(cache.getQueryData(graphQuery('ahrens', { ...root, depth: 1 }).queryKey)).toEqual(shallow)
  cache.clear()
})

test('liefert typisierte Fehler für unbekannte Projekte und ungültige Graphparameter', async () => {
  const cache = createQueryClient()
  await expect(cache.fetchQuery(workspaceQuery('fehlt')))
    .rejects.toMatchObject({ status: 404, body: { code: 'not_found' } })
  const invalid = await client.GET('/trees/{treeId}/graph', {
    params: { path: { treeId: 'ahrens' }, query: { focus: '', direction: 'family', depth: 1 } },
  })
  expect(invalid.response.status).toBe(400)
  expect(invalid.error?.code).toBe('invalid_request')
  expect(() => readResponse(invalid)).toThrow('Generationentiefe')
  cache.clear()
})
