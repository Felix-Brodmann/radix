import { http, HttpResponse } from 'msw'
import { apiPath } from '@/api/client'
import type { ErrorBody } from '@/api/types'
import { graphRows } from '@/features/tree/layout'
import { mockStore } from './store'
import { writes } from './writes'
import { familyWrites } from './family-writes'

import { Rejected, respond } from './request'
import { researchWrites } from './research-writes'

export const handlers = [
  ...researchWrites,
  ...writes,
  ...familyWrites,
  http.get(apiPath + '/trees', () => respond(() => mockStore.listTrees())),
  http.get<{ treeId: string }>(apiPath + '/trees/:treeId/workspace', ({ params }) =>
    respond(() => getWorkspace(params.treeId)),
  ),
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
    return respond(() => {
      const project = getWorkspace(params.treeId)
      if (!project.people.some((person) => person.id === focus)) {
        throw new Rejected(404, 'Die Fokusperson wurde in diesem Projekt nicht gefunden.')
      }
      return graphRows(project, focus, direction, Number(depth))
    })
  }),
]

function getWorkspace(id: string) {
  const project = mockStore.workspace(id)
  if (!project) throw new Rejected(404, 'Das Familienprojekt wurde nicht gefunden.')
  return project
}
