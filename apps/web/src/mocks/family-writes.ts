import { http } from 'msw'
import { apiPath } from '@/api/client'
import type { Family, Parentage, Project } from '@/api/types'
import { body, field, Rejected, respond, tree } from './request'
import { mockStore } from './store'

function record(input: unknown): Record<string, unknown> {
  if (!input || typeof input !== 'object' || Array.isArray(input)) {
    throw new Rejected(400, 'Die Familienzuordnung ist ungültig.')
  }
  return input as Record<string, unknown>
}

function entries(input: unknown): unknown[] {
  if (!Array.isArray(input)) throw new Rejected(400, 'Die Familienzuordnung ist ungültig.')
  return input
}

function reference(input: unknown): string {
  if (typeof input !== 'string' || !input) throw new Rejected(400, 'Eine Personenreferenz fehlt.')
  return input
}

function familyIndex(project: Project, familyId: string) {
  const index = project.families.findIndex(({ id }) => id === familyId)
  if (index < 0) throw new Rejected(404, 'Der Familienverband wurde nicht gefunden.')
  return index
}

function buildFamily(project: Project, data: Record<string, unknown>, id: string): Family {
  const { union } = data
  if (union !== 'marriage' && union !== 'partnership' && union !== 'parental' && union !== 'unknown') {
    throw new Rejected(400, 'Bitte einen gültigen Familientyp auswählen.')
  }
  const people = new Set(project.people.map((person) => person.id))
  const pending = new Map<string, Project['people'][number]>()
  for (const entry of entries(data.newPeople ?? [])) {
    const draft = record(entry)
    const ref = reference(draft.ref)
    if (pending.has(ref) || people.has(ref)) throw new Rejected(400, 'Eine neue Personenreferenz ist doppelt.')
    pending.set(ref, { id: crypto.randomUUID(), name: field(draft.name, 'Anzeigename', true), updated: 'Gerade eben' })
  }
  const used = new Set<string>()
  function resolve(input: unknown): string {
    const ref = reference(input)
    const draft = pending.get(ref)
    if (draft) {
      used.add(ref)
      return draft.id
    }
    if (!people.has(ref)) throw new Rejected(400, 'Alle zugeordneten Personen müssen zu diesem Projekt gehören.')
    return ref
  }

  const adults = entries(data.adults).map(resolve)
  const children = entries(data.children).map(resolve)
  if (adults.length > 2 || new Set(adults).size !== adults.length || new Set(children).size !== children.length) {
    throw new Rejected(400, 'Personen dürfen innerhalb einer Rolle nur einmal zugeordnet sein. Zwei Erwachsenenplätze stehen zur Verfügung.')
  }
  if (adults.some((adult) => children.includes(adult))) {
    throw new Rejected(400, 'Eine Person kann im selben Verband weder ihr eigener Elternteil noch ihr eigener Partner sein.')
  }
  if (!children.length && (adults.length !== 2 || union === 'parental')) {
    throw new Rejected(400, 'Ein Familienverband braucht mindestens ein Kind oder zwei Personen als Partner.')
  }
  if ((union === 'marriage' || union === 'partnership') && adults.length !== 2) {
    throw new Rejected(400, 'Eine Ehe oder Partnerschaft braucht zwei Personen. Bei unbekannten Eltern eignet sich ein Elternverband.')
  }
  const parentages = entries(data.parentages).map((entry): Parentage => {
    const link = record(entry)
    const parent = resolve(link.parent)
    const child = resolve(link.child)
    const { kind } = link
    if (!adults.includes(parent) || !children.includes(child)) {
      throw new Rejected(400, 'Die Elternschaft muss zu den Mitgliedern dieses Verbands gehören.')
    }
    if (kind !== 'biological' && kind !== 'adoptive' && kind !== 'social') {
      throw new Rejected(400, 'Bitte einen gültigen Elternschaftstyp auswählen.')
    }
    return { parent, child, kind }
  })
  const family: Family = { id, title: field(data.title, 'Familienname'), union, adults, children, parentages }
  const otherFamilies = project.families.filter((entry) => entry.id !== id)
  validateRelationships([...otherFamilies, family])
  if (project.events.some((event) => event.familyId === id && event.personId
    && !adults.includes(event.personId) && !children.includes(event.personId))) {
    throw new Rejected(409, 'Diese Zuordnung ist mit einem Familienereignis verbunden.')
  }
  if (project.citations.some(({ target }) => target.kind === 'relationship' && target.id === id &&
    !parentages.some(({ parent, child, kind }) => target.parent === parent && target.child === child &&
      project.families.find((entry) => entry.id === id)?.parentages.some((previous) =>
        previous.parent === parent && previous.child === child && previous.kind === kind)))) {
    throw new Rejected(409, 'Eine betroffene Elternschaft ist durch einen Beleg referenziert.')
  }
  if (pending.size !== used.size) throw new Rejected(400, 'Neue Personen müssen dem Verband zugeordnet sein.')
  project.people.unshift(...pending.values())
  project.focus ||= project.people[0]?.id ?? ''
  return family
}

function validateRelationships(families: Family[]) {
  const couples = new Set<string>()
  const edges = new Set<string>()
  const successors = new Map<string, string[]>()
  const incoming = new Map<string, number>()
  for (const family of families) {
    if (family.adults.length === 2 && family.union !== 'parental') {
      const pair = JSON.stringify([...family.adults].sort())
      if (couples.has(pair)) throw new Rejected(409, 'Für diese Personen besteht bereits ein gemeinsamer Partnerschaftsverband.')
      couples.add(pair)
    }
    for (const { parent, child } of family.parentages) {
      const edge = JSON.stringify([parent, child])
      if (edges.has(edge)) throw new Rejected(409, 'Diese Eltern-Kind-Beziehung besteht bereits.')
      edges.add(edge)
      successors.set(parent, [...(successors.get(parent) ?? []), child])
      if (!incoming.has(parent)) incoming.set(parent, 0)
      incoming.set(child, (incoming.get(child) ?? 0) + 1)
    }
  }
  const queue = [...incoming].filter(([, count]) => count === 0).map(([id]) => id)
  for (let cursor = 0; cursor < queue.length; cursor++) {
    for (const child of successors.get(queue[cursor]) ?? []) {
      const count = (incoming.get(child) ?? 0) - 1
      incoming.set(child, count)
      if (count === 0) queue.push(child)
    }
  }
  if (queue.length < incoming.size) throw new Rejected(409, 'Diese Elternzuordnung würde einen Abstammungszyklus erzeugen.')
}

const route = apiPath + '/trees/:treeId/families'
export const familyWrites = [
  http.post<{ treeId: string }>(route, async ({ request, params }) => {
    const data = await body(request)
    return respond(() => mockStore.change((projects) => {
      const project = tree(projects, params.treeId)
      project.families.push(buildFamily(project, data, crypto.randomUUID()))
      return project
    }), 201)
  }),
  http.put<{ treeId: string; familyId: string }>(route + '/:familyId', async ({ request, params }) => {
    const data = await body(request)
    return respond(() => mockStore.change((projects) => {
      const project = tree(projects, params.treeId)
      const index = familyIndex(project, params.familyId)
      project.families[index] = buildFamily(project, data, params.familyId)
      return project
    }))
  }),
  http.delete<{ treeId: string; familyId: string }>(route + '/:familyId', ({ params }) =>
    respond(() => mockStore.change((projects) => {
      const project = tree(projects, params.treeId)
      if (project.citations.some(({ target }) => target.kind === 'relationship' && target.id === params.familyId)
        || project.notes.some(({ links }) => links.some((link) => link.kind === 'family' && link.id === params.familyId))
        || project.events.some((event) => event.familyId === params.familyId && !event.personId)) {
        throw new Rejected(409, 'Dieser Verband ist mit Belegen, Notizen oder eigenständigen Familienereignissen verknüpft.')
      }
      project.families.splice(familyIndex(project, params.familyId), 1)
      for (const event of project.events) {
        if (event.familyId === params.familyId) delete event.familyId
      }
      return project
    })),
  ),
]
