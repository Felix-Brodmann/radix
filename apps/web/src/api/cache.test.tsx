import { QueryClientProvider } from '@tanstack/react-query'
import { act, renderHook } from '@testing-library/react'
import type { ReactNode } from 'react'
import { expect, test } from 'vitest'
import { useWorkspaceMutation } from './commands'
import { createQueryClient, graphQuery, workspaceQuery } from './queries'
import type { Project } from './types'

test('ein Schreibzugriff beendet die alte Graphabfrage und aktualisiert nur das betroffene Projekt', async () => {
  const cache = createQueryClient()
  const changed: Project = {
    id: 'bearbeitet', name: 'Fiktives Projekt', place: '', focus: '',
    people: [], families: [], places: [], events: [], sources: [], citations: [], notes: [],
  }
  const graphKey = graphQuery(changed.id, { focus: 'vorher', direction: 'family', depth: 2 }).queryKey
  const otherGraph = graphQuery('anderes', { focus: 'vorher', direction: 'family', depth: 2 }).queryKey
  cache.setQueryData(otherGraph, [{ generation: 0, people: ['vorher'] }])
  let observedSignal: AbortSignal | undefined
  const previous = cache.fetchQuery({
    queryKey: graphKey,
    queryFn: ({ signal }) => {
      observedSignal = signal
      return new Promise((_resolve, reject) => {
        signal.addEventListener('abort', () => reject(signal.reason), { once: true })
      })
    },
  }).catch((error: unknown) => error)
  const { result, unmount } = renderHook(() => useWorkspaceMutation(async () => changed), {
    wrapper: ({ children }: { children: ReactNode }) => <QueryClientProvider client={cache}>{children}</QueryClientProvider>,
  })
  await act(async () => { await result.current.mutateAsync(undefined) })
  await previous
  expect(observedSignal?.aborted).toBe(true)
  expect(cache.getQueryData(workspaceQuery(changed.id).queryKey)).toEqual(changed)
  expect(cache.getQueryState(graphKey)?.isInvalidated).toBe(true)
  expect(cache.getQueryState(otherGraph)?.isInvalidated).toBe(false)
  unmount()
  cache.clear()
})
