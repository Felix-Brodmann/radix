import { http } from 'msw'
import { apiPath } from '@/api/client'
import type { Citation, Event, Note, Place, Project, Source } from '@/api/types'
import { confidenceLevels, eventKinds, evidenceStatuses, noteStatuses, precisions, sourceKinds } from '@/features/research/labels'
import { body, field, Rejected, respond, tree } from './request'
import { mockStore } from './store'

type Records = Pick<Project, 'events' | 'places' | 'sources' | 'citations' | 'notes'>
type Input = Record<string, unknown>

function object(raw: unknown): Input {
  if (!raw || typeof raw !== 'object' || Array.isArray(raw)) throw new Rejected(400, 'Ungültige Zuordnung.')
  return raw as Input
}

function choice<T extends string>(raw: unknown, options: Record<T, string>, label: string): T {
  if (typeof raw !== 'string' || !Object.hasOwn(options, raw)) throw new Rejected(400, label + ' ist ungültig.')
  return raw as T
}

function text(raw: unknown, label: string, limit = 4000) {
  if (raw === undefined) return undefined
  if (typeof raw !== 'string' || raw.trim().length > limit) throw new Rejected(400, label + ' ist zu lang oder ungültig.')
  return raw.trim() || undefined
}

function ref(raw: unknown, records: { id: string }[], label: string) {
  if (typeof raw !== 'string' || !records.some(({ id }) => id === raw)) {
    throw new Rejected(400, label + ' ist in diesem Projekt nicht vorhanden.')
  }
  return raw
}

function optionalRef(raw: unknown, records: { id: string }[], label: string) {
  return raw === undefined ? undefined : ref(raw, records, label)
}

function coordinate(raw: unknown, limit: number, label: string) {
  if (raw === undefined) return undefined
  if (typeof raw !== 'number' || !Number.isFinite(raw) || Math.abs(raw) > limit) {
    throw new Rejected(400, label + ' liegt außerhalb des gültigen Bereichs.')
  }
  return raw
}

function event(data: Input, project: Project, id: string): Event {
  const kind = choice(data.kind, eventKinds, 'Ereignistyp')
  const personId = optionalRef(data.personId, project.people, 'Person')
  const familyId = optionalRef(data.familyId, project.families, 'Familie')
  if (!personId && !familyId) throw new Rejected(400, 'Wähle mindestens eine Person oder Familie.')
  if (familyId && personId && !project.families.some((f) =>
    f.id === familyId && (f.adults.includes(personId) || f.children.includes(personId)),
  )) throw new Rejected(400, 'Die Person gehört nicht zum gewählten Familienverband.')
  const previous = project.events.find((entry) => entry.id === id)
  if (previous && (previous.personId !== personId || previous.familyId !== familyId || previous.kind !== kind)
    && project.citations.some(({ target }) => target.kind === 'event' && target.id === id)) {
    throw new Rejected(409, 'Typ und Beteiligte eines belegten Ereignisses können erst nach dem Lösen der Belege geändert werden.')
  }
  return {
    id, kind, personId, familyId, title: kind === 'custom' ? field(data.title, 'Bezeichnung', true) : field(data.title, 'Bezeichnung'),
    date: field(data.date, 'Historisches Datum'),
    precision: data.precision === undefined ? undefined : choice(data.precision, precisions, 'Datumsgenauigkeit'),
    placeId: optionalRef(data.placeId, project.places, 'Ort'), detail: text(data.detail, 'Beschreibung'),
  }
}

function place(data: Input, _project: Project, id: string): Place {
  const aliases = data.aliases ?? []
  if (!Array.isArray(aliases) || aliases.length > 30) throw new Rejected(400, 'Erfasse bis zu 30 alternative Ortsnamen.')
  const latitude = coordinate(data.latitude, 90, 'Breitengrad')
  const longitude = coordinate(data.longitude, 180, 'Längengrad')
  if ((latitude === undefined) !== (longitude === undefined)) throw new Rejected(400, 'Gib für Koordinaten beide Werte an.')
  return {
    id, name: field(data.name, 'Ortsname', true), aliases: [...new Set(aliases.map((entry: unknown) => field(entry, 'Ortsname', true)))],
    region: text(data.region, 'Geografische Zuordnung', 200), latitude, longitude,
  }
}

function source(data: Input, _project: Project, id: string): Source {
  const url = text(data.url, 'URL', 2000)
  if (url && !/^https?:\/\/[^\s]+$/i.test(url)) throw new Rejected(400, 'Gib eine vollständige HTTP- oder HTTPS-Adresse an.')
  return {
    id, title: field(data.title, 'Titel', true), kind: choice(data.kind, sourceKinds, 'Quellentyp'),
    author: field(data.author, 'Autor oder Herausgeber'), archive: field(data.archive, 'Archiv'),
    signature: field(data.signature, 'Signatur'), period: field(data.period, 'Zeitraum'),
    url, description: text(data.description, 'Beschreibung'),
  }
}

function citation(data: Input, project: Project, id: string): Citation {
  const linked = object(data.target)
  const kind = choice(linked.kind, { person: '', event: '', relationship: '' }, 'Bezug')
  const targetId = ref(linked.id, kind === 'person' ? project.people : kind === 'event' ? project.events : project.families, 'Bezug')
  const target: Citation['target'] = { kind, id: targetId }
  if (kind === 'relationship') {
    const relation = project.families.find((f) => f.id === targetId)?.parentages.find(({ parent, child }) => parent === linked.parent && child === linked.child)
    if (!relation) throw new Rejected(400, 'Die Eltern-Kind-Beziehung ist in dieser Familie nicht vorhanden.')
    target.parent = relation.parent
    target.child = relation.child
  }
  const claim = field(data.claim, 'Aussage', true)
  const status = choice(data.status, evidenceStatuses, 'Einordnung')
  if (status === 'preferred' && project.citations.some((other) =>
    other.id !== id && other.status === 'preferred' && other.claim.toLowerCase() === claim.toLowerCase()
    && other.target.kind === target.kind && other.target.id === target.id && other.target.parent === target.parent && other.target.child === target.child,
  )) throw new Rejected(409, 'Für diese Aussage gibt es bereits eine bevorzugte Angabe. Stufe diese zuerst um.')
  return {
    id, target, claim, status, sourceId: ref(data.sourceId, project.sources, 'Quelle'),
    reference: field(data.reference, 'Fundstelle', true), value: field(data.value, 'Überlieferte Angabe'),
    transcription: text(data.transcription, 'Transkription', 12000), note: text(data.note, 'Forschungsnotiz'),
    confidence: data.confidence === undefined ? undefined : choice(data.confidence, confidenceLevels, 'Vertrauen'),
  }
}

function note(data: Input, project: Project, id: string): Note {
  const textValue = text(data.text, 'Inhalt', 12000)
  if (!textValue || !Array.isArray(data.links)) throw new Rejected(400, 'Gib einen Notizinhalt und gültige Verknüpfungen ein.')
  const seen = new Set<string>()
  const linked = { person: project.people, family: project.families, event: project.events, source: project.sources }
  const links = data.links.map((raw: unknown) => {
    const entry = object(raw)
    const kind = choice(entry.kind, { person: '', family: '', event: '', source: '' }, 'Verknüpfung')
    const id = ref(entry.id, linked[kind], 'Verknüpfung')
    if (seen.has(kind + ':' + id)) throw new Rejected(400, 'Diese Verknüpfung ist doppelt.')
    seen.add(kind + ':' + id)
    return { kind, id }
  })
  const previous = project.notes.find((record) => record.id === id)
  const now = new Date().toISOString()
  return {
    id, title: field(data.title, 'Titel', true), text: textValue, links,
    status: data.status === undefined ? undefined : choice(data.status, noteStatuses, 'Forschungsstatus'),
    createdAt: previous ? previous.createdAt : now, legacyDate: previous?.legacyDate, updatedAt: now,
  }
}

const readers = { events: event, places: place, sources: source, citations: citation, notes: note }

function remove(project: Project, key: keyof Records, id: string) {
  const notesRefer = (kind: 'source' | 'event') => project.notes.some((note) => note.links.some((link) => link.kind === kind && link.id === id))
  const blocked =
    (key === 'sources' && (notesRefer('source') || project.citations.some((record) => record.sourceId === id))) ||
    (key === 'events' && (notesRefer('event') || project.citations.some((record) => record.target.kind === 'event' && record.target.id === id))) ||
    (key === 'places' && (project.people.some((person) => person.placeId === id) || project.events.some((event) => event.placeId === id))) ||
    (key === 'citations' && project.citations.some((record) => record.id === id && record.status === 'preferred'))
  if (blocked) throw new Rejected(409, 'Dieser Eintrag ist verknüpft oder bevorzugt. Löse die Verknüpfung oder ändere die Einordnung vor dem Löschen.')
}

function handlers<K extends keyof Records>(key: K, parse: (data: Input, project: Project, id: string) => Records[K][number]) {
  const route = apiPath + '/trees/:treeId/' + key
  type Params = { treeId: string; recordId: string }
  function change(treeId: string, id: string | undefined, input?: Input) {
    return mockStore.change((projects) => {
      const project = tree(projects, treeId)
      const records: Records[K][number][] = project[key]
      const index = records.findIndex((entry) => entry.id === id)
      if (id && index < 0) throw new Rejected(404, 'Der Eintrag wurde nicht gefunden.')
      if (input) {
        const record = parse(input, project, id ?? crypto.randomUUID())
        if (index < 0) records.push(record)
        else records[index] = record
      } else if (id) {
        remove(project, key, id)
        records.splice(index, 1)
      }
      return project
    })
  }
  return [
    http.post<{ treeId: string }>(route, async ({ request, params }) => {
      const data = await body(request)
      return respond(() => change(params.treeId, undefined, data), 201)
    }),
    http.put<Params>(route + '/:recordId', async ({ request, params }) => {
      const data = await body(request)
      return respond(() => change(params.treeId, params.recordId, data))
    }),
    http.delete<Params>(route + '/:recordId', ({ params }) => respond(() => change(params.treeId, params.recordId))),
  ]
}

export const researchWrites = [
  ...handlers('events', readers.events), ...handlers('places', readers.places),
  ...handlers('sources', readers.sources), ...handlers('citations', readers.citations), ...handlers('notes', readers.notes),
]
