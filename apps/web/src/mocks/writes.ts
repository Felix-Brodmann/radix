import { http, HttpResponse } from 'msw'
import { apiPath } from '@/api/client'
import type { ErrorBody, PersonInput, Project } from '@/api/types'
import { mockStore } from './store'

class Rejected extends Error {
  constructor(public readonly status: 400 | 404 | 409, message: string) {
    super(message)
  }
}

function respond<T extends Record<string, unknown> | object[]>(write: () => T, status = 200) {
  try {
    return HttpResponse.json(write(), { status })
  } catch (error) {
    if (error instanceof Rejected) {
      const codes = { 400: 'invalid_request', 404: 'not_found', 409: 'conflict' } as const
      return HttpResponse.json<ErrorBody>(
        { code: codes[error.status], message: error.message }, { status: error.status },
      )
    }
    return HttpResponse.json<ErrorBody>(
      { code: 'internal_error', message: 'Die Demodaten konnten nicht gespeichert werden. Versuche es erneut.' },
      { status: 500 },
    )
  }
}

async function body(request: Request): Promise<Record<string, unknown>> {
  const data: unknown = await request.json().catch(() => null)
  return data !== null && typeof data === 'object' && !Array.isArray(data)
    ? data as Record<string, unknown> : {}
}

function field(value: unknown, label: string, required?: false): string | undefined
function field(value: unknown, label: string, required: true): string
function field(value: unknown, label: string, required = false) {
  if (value === undefined && !required) return undefined
  if (typeof value !== 'string' || value.trim().length > 100) {
    throw new Rejected(400, `${label}: Bitte höchstens 100 Zeichen eingeben.`)
  }
  if (required && !value.trim()) throw new Rejected(400, `${label} ist erforderlich.`)
  return value.trim() || undefined
}

function date(value: unknown, label: string) {
  const text = field(value, label)
  if (!text || text.toLowerCase() === 'unbekannt') return undefined
  if (!/\b\d{3,4}\b/.test(text)) {
    throw new Rejected(400, `${label}: Gib ein Jahr oder eine historische Angabe an, etwa „um 1850“.`)
  }
  if (/^\d{4}-\d{2}-\d{2}$/.test(text)) {
    const parsed = new Date(text)
    if (Number.isNaN(parsed.getTime()) || !parsed.toISOString().startsWith(text + 'T')) {
      throw new Rejected(400, `${label}: Dieses Datum ist ungültig.`)
    }
  }
  return text
}

function personInput(data: Record<string, unknown>): PersonInput {
  const name = field(data.name, 'Anzeigename', true)
  const aliases = data.alternativeNames ?? []
  if (!Array.isArray(aliases) || aliases.length > 10) {
    throw new Rejected(400, 'Bitte höchstens zehn alternative Namen eingeben.')
  }
  const birth = date(data.birth, 'Geburt')
  const death = date(data.death, 'Tod')
  if (birth && death && /^\d{3,4}$/.test(birth) && /^\d{3,4}$/.test(death) && Number(birth) > Number(death)) {
    throw new Rejected(400, 'Das Todesjahr liegt vor dem Geburtsjahr.')
  }
  return {
    name, birth, death,
    birthName: field(data.birthName, 'Geburtsname'),
    marriedName: field(data.marriedName, 'Ehename'),
    alternativeNames: [...new Set(aliases.map((value: unknown) => field(value, 'Alternativer Name', true)))],
    place: field(data.place, 'Geburtsort'),
    occupation: field(data.occupation, 'Beruf'),
  }
}

function tree(projects: Project[], id: string) {
  const project = projects.find((entry) => entry.id === id)
  if (!project) throw new Rejected(404, 'Das Familienprojekt wurde nicht gefunden.')
  return project
}

function personIndex(project: Project, id: string) {
  const index = project.people.findIndex((person) => person.id === id)
  if (index < 0) throw new Rejected(404, 'Die Person wurde in diesem Projekt nicht gefunden.')
  return index
}

export const writes = [
  http.post(apiPath + '/trees', async ({ request }) => {
    const input = await body(request)
    return respond(() => mockStore.change((projects) => {
      const project: Project = {
        id: crypto.randomUUID(), name: field(input.name, 'Projektname', true), place: '',
        focus: '', people: [], families: [], adoptions: [], sources: [], notes: [],
      }
      projects.push(project)
      return project
    }), 201)
  }),
  http.patch<{ treeId: string }>(apiPath + '/trees/:treeId', async ({ params, request }) => {
    const input = await body(request)
    return respond(() => mockStore.change((projects) => {
      const project = tree(projects, params.treeId)
      project.name = field(input.name, 'Projektname', true)
      return project
    }))
  }),
  http.delete<{ treeId: string }>(apiPath + '/trees/:treeId', ({ params }) =>
    respond(() => mockStore.change((projects) => {
      const project = tree(projects, params.treeId)
      projects.splice(projects.indexOf(project), 1)
      return projects.map(({ id, name }) => ({ id, name }))
    })),
  ),
  http.post<{ treeId: string }>(apiPath + '/trees/:treeId/persons', async ({ params, request }) => {
    const input = await body(request)
    return respond(() => mockStore.change((projects) => {
      const project = tree(projects, params.treeId)
      const person = { ...personInput(input), id: crypto.randomUUID(), updated: 'Gerade eben' }
      project.people.unshift(person)
      project.focus ||= person.id
      return project
    }), 201)
  }),
  http.put<{ treeId: string; personId: string }>(
    apiPath + '/trees/:treeId/persons/:personId', async ({ params, request }) => {
      const input = await body(request)
      return respond(() => mockStore.change((projects) => {
        const project = tree(projects, params.treeId)
        const index = personIndex(project, params.personId)
        const [previous] = project.people.splice(index, 1)
        project.people.unshift({ ...previous, ...personInput(input), updated: 'Gerade eben' })
        return project
      }))
    },
  ),
  http.delete<{ treeId: string; personId: string }>(
    apiPath + '/trees/:treeId/persons/:personId', ({ params: { treeId, personId } }) =>
      respond(() => mockStore.change((projects) => {
        const project = tree(projects, treeId)
        const index = personIndex(project, personId)
        const linked = project.families.some(({ partners, child }) => child === personId || partners.includes(personId))
          || project.adoptions.some(({ parent, child }) => parent === personId || child === personId)
          || project.sources.some(({ person }) => person === personId)
          || project.notes.some(({ person }) => person === personId)
          || project.people[index].events?.some(({ source }) => source)
        if (linked) throw new Rejected(409, 'Diese Person ist mit Familienbeziehungen, Belegen oder Notizen verknüpft und kann deshalb nicht gelöscht werden.')
        project.people.splice(index, 1)
        if (project.focus === personId) project.focus = project.people[0]?.id ?? ''
        return project
      })),
  ),
  http.post(apiPath + '/demo/reset', () => respond(() => mockStore.reset())),
]
