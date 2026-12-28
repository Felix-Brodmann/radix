import { useMutation, useQueryClient } from '@tanstack/react-query'
import { client, readResponse } from './client'
import { treesQuery, workspaceQuery } from './queries'
import type { EventInput, PlaceInput, SourceInput, CitationInput, NoteInput, FamilyInput, PersonInput, Project, TreeSummary } from './types'

export const commands = {
  async createTree(name: string) {
    return readResponse(await client.POST('/trees', { body: { name } }))
  },
  async renameTree(treeId: string, name: string) {
    return readResponse(await client.PATCH('/trees/{treeId}', { params: { path: { treeId } }, body: { name } }))
  },
  async deleteTree(treeId: string) {
    return readResponse(await client.DELETE('/trees/{treeId}', { params: { path: { treeId } } }))
  },
  async resetDemo() {
    return readResponse(await client.POST('/demo/reset'))
  },
  async savePerson(treeId: string, body: PersonInput, personId?: string) {
    return personId
      ? readResponse(await client.PUT('/trees/{treeId}/persons/{personId}', {
          params: { path: { treeId, personId } }, body,
        }))
      : readResponse(await client.POST('/trees/{treeId}/persons', { params: { path: { treeId } }, body }))
  },
  async deletePerson(treeId: string, personId: string) {
    return readResponse(await client.DELETE('/trees/{treeId}/persons/{personId}', {
      params: { path: { treeId, personId } },
    }))
  },
  async saveFamily(treeId: string, body: FamilyInput, familyId?: string) {
    return familyId
      ? readResponse(await client.PUT('/trees/{treeId}/families/{familyId}', {
          params: { path: { treeId, familyId } }, body,
        }))
      : readResponse(await client.POST('/trees/{treeId}/families', { params: { path: { treeId } }, body }))
  },
  async deleteFamily(treeId: string, familyId: string) {
    return readResponse(await client.DELETE('/trees/{treeId}/families/{familyId}', {
      params: { path: { treeId, familyId } },
    }))
  },
  async saveEvent(treeId: string, body: EventInput, recordId?: string) {
    return recordId
      ? readResponse(await client.PUT('/trees/{treeId}/events/{recordId}', { params: { path: { treeId, recordId } }, body }))
      : readResponse(await client.POST('/trees/{treeId}/events', { params: { path: { treeId } }, body }))
  },
  async deleteEvent(treeId: string, recordId: string) {
    return readResponse(await client.DELETE('/trees/{treeId}/events/{recordId}', { params: { path: { treeId, recordId } } }))
  },
  async savePlace(treeId: string, body: PlaceInput, recordId?: string) {
    return recordId
      ? readResponse(await client.PUT('/trees/{treeId}/places/{recordId}', { params: { path: { treeId, recordId } }, body }))
      : readResponse(await client.POST('/trees/{treeId}/places', { params: { path: { treeId } }, body }))
  },
  async deletePlace(treeId: string, recordId: string) {
    return readResponse(await client.DELETE('/trees/{treeId}/places/{recordId}', { params: { path: { treeId, recordId } } }))
  },
  async saveSource(treeId: string, body: SourceInput, recordId?: string) {
    return recordId
      ? readResponse(await client.PUT('/trees/{treeId}/sources/{recordId}', { params: { path: { treeId, recordId } }, body }))
      : readResponse(await client.POST('/trees/{treeId}/sources', { params: { path: { treeId } }, body }))
  },
  async deleteSource(treeId: string, recordId: string) {
    return readResponse(await client.DELETE('/trees/{treeId}/sources/{recordId}', { params: { path: { treeId, recordId } } }))
  },
  async saveCitation(treeId: string, body: CitationInput, recordId?: string) {
    return recordId
      ? readResponse(await client.PUT('/trees/{treeId}/citations/{recordId}', { params: { path: { treeId, recordId } }, body }))
      : readResponse(await client.POST('/trees/{treeId}/citations', { params: { path: { treeId } }, body }))
  },
  async deleteCitation(treeId: string, recordId: string) {
    return readResponse(await client.DELETE('/trees/{treeId}/citations/{recordId}', { params: { path: { treeId, recordId } } }))
  },
  async saveNote(treeId: string, body: NoteInput, recordId?: string) {
    return recordId
      ? readResponse(await client.PUT('/trees/{treeId}/notes/{recordId}', { params: { path: { treeId, recordId } }, body }))
      : readResponse(await client.POST('/trees/{treeId}/notes', { params: { path: { treeId } }, body }))
  },
  async deleteNote(treeId: string, recordId: string) {
    return readResponse(await client.DELETE('/trees/{treeId}/notes/{recordId}', { params: { path: { treeId, recordId } } }))
  },
}

export function useWorkspaceMutation<T>(write: (input: T) => Promise<Project>) {
  const cache = useQueryClient()
  return useMutation({
    scope: { id: 'api-write' },
    mutationFn: write,
    onSuccess: async (project) => {
      const key = workspaceQuery(project.id).queryKey
      const graphKey = ['trees', project.id, 'graph']
      await Promise.all([
        cache.cancelQueries({ queryKey: key }),
        cache.cancelQueries({ queryKey: graphKey }),
      ])
      cache.setQueryData(key, project)
      await cache.invalidateQueries({ queryKey: graphKey })
    },
  })
}

export function useTreeMutation<T>(write: (input: T) => Promise<Project | TreeSummary[]>) {
  const cache = useQueryClient()
  return useMutation({
    scope: { id: 'api-write' },
    mutationFn: write,
    onSuccess: async (result) => {
      await cache.cancelQueries({ queryKey: treesQuery.queryKey })
      if (Array.isArray(result)) {
        const ids = new Set(result.map(({ id }) => id))
        cache.setQueryData(treesQuery.queryKey, result)
        cache.removeQueries({
          predicate: ({ queryKey }) => queryKey[0] === 'trees' && typeof queryKey[1] === 'string' && !ids.has(queryKey[1]),
        })
        await cache.invalidateQueries({ queryKey: treesQuery.queryKey })
        return
      }
      const { id, name } = result
      const key = workspaceQuery(id).queryKey
      await cache.cancelQueries({ queryKey: key })
      cache.setQueryData(key, result)
      cache.setQueryData(treesQuery.queryKey, (trees) => [
        ...(trees ?? []).map((tree) => tree.id === id ? { id, name } : tree),
        ...(!trees?.some((tree) => tree.id === id) ? [{ id, name }] : []),
      ])
      await cache.invalidateQueries({ queryKey: treesQuery.queryKey, exact: true })
    },
  })
}
