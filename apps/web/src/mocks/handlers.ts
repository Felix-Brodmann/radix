import { http, HttpResponse } from 'msw'
import { apiPath } from '@/api/client'
import type { ErrorBody } from '@/api/types'
import { graphRows } from '@/features/tree/layout'
import { mockStore } from './store'
import { writes } from './writes'
import { familyWrites } from './family-writes'

import { researchWrites } from './research-writes'

export const handlers = [
  ...researchWrites,
  ...writes,
  ...familyWrites,
  http.get(apiPath + '/trees', () => HttpResponse.json(mockStore.listTrees())),
  http.get<{ treeId: string }>(apiPath + '/trees/:treeId/workspace', ({ params }) => {
    const project = mockStore.workspace(params.treeId)
    return project ? HttpResponse.json(project) : missing('Das Familienprojekt wurde nicht gefunden.')
  }),
  http.get<{ treeId: string }>(apiPath + '/trees/:treeId/graph', ({ params, request }) => {
    const { searchParams } = new URL(request.url)
    const direction = searchParams.get('direction')
    const depth = searchParams.get('depth')
    const focus = searchParams.get('focus')
    if (!focus || (depth !== '1' && depth !== '2') ||
      (direction !== 'family' && direction !== 'ancestors' && direction !== 'descendants')) {
      return HttpResponse.json<ErrorBody>(
        { code: 'invalid_request', message: 'Fokus, Richtung oder Generationentiefe ist ungültig.' },
        { status: 400 },
      )
    }
    const project = mockStore.workspace(params.treeId)
    if (!project) return missing('Das Familienprojekt wurde nicht gefunden.')
    if (!project.people.some((person) => person.id === focus)) {
      return missing('Die Fokusperson wurde in diesem Projekt nicht gefunden.')
    }
    return HttpResponse.json(graphRows(project, focus, direction, Number(depth)))
  }),
]

function missing(message: string) {
  return HttpResponse.json<ErrorBody>({ code: 'not_found', message }, { status: 404 })
}
