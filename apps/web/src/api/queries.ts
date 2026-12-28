import { QueryClient, queryOptions } from '@tanstack/react-query'
import { client, readResponse } from './client'
import type { GraphParameters } from './types'

export function createQueryClient() {
  return new QueryClient({
    defaultOptions: { queries: { staleTime: 60_000, retry: false } },
  })
}

export const treesQuery = queryOptions({
  queryKey: ['trees'],
  queryFn: async ({ signal }) => readResponse(await client.GET('/trees', { signal })),
})

export function workspaceQuery(treeId: string | undefined) {
  return queryOptions({
    queryKey: ['trees', treeId, 'workspace'],
    enabled: treeId !== undefined,
    queryFn: async ({ signal }) => {
      if (treeId === undefined) throw new Error('Das Familienprojekt fehlt.')
      return readResponse(await client.GET('/trees/{treeId}/workspace', {
        params: { path: { treeId } },
        signal,
      }))
    },
  })
}

export function graphQuery(treeId: string, query: GraphParameters) {
  return queryOptions({
    queryKey: ['trees', treeId, 'graph', query],
    queryFn: async ({ signal }) => readResponse(await client.GET('/trees/{treeId}/graph', {
      params: { path: { treeId }, query },
      signal,
    })),
  })
}
