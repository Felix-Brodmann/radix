import type { Project } from '@/api/types'
import { confidenceLevels, eventKinds, evidenceStatuses, noteStatuses, precisions, sourceKinds } from '@/features/research/labels'
import { validateRelationships } from './validate-relationships'

export class InvalidSnapshot extends Error {
  constructor(public readonly version: string, cause: unknown) {
    super('Der lokale Demodatenstand ist beschädigt oder unvollständig.', { cause })
    this.name = 'InvalidSnapshot'
  }
}

type ObjectRecord = Record<string, unknown>

function invariant(ok: unknown, detail: string): asserts ok {
  if (!ok) throw new Error(detail)
}

function record(value: unknown): ObjectRecord {
  invariant(value && typeof value === 'object' && !Array.isArray(value), 'Objekt erwartet')
  return value as ObjectRecord
}

function array(value: unknown): unknown[] {
  invariant(Array.isArray(value), 'Liste erwartet')
  return value
}

function strings(value: unknown): string[] {
  const values = array(value)
  invariant(values.every((v) => typeof v === 'string'), 'Textliste erwartet')
  return values as string[]
}

function fields(data: ObjectRecord, required: string[], optional: string[] = []) {
  for (const field of required) invariant(typeof data[field] === 'string', field)
  for (const field of optional) invariant(data[field] === undefined || typeof data[field] === 'string', field)
}

function kind(value: unknown, options: object, optional = false) {
  invariant(optional && value === undefined || typeof value === 'string' && Object.hasOwn(options, value), 'Ungültige Kategorie')
}

function collection(raw: unknown) {
  const values = array(raw).map(record)
  const ids = new Set<unknown>()
  for (const value of values) {
    invariant(typeof value.id === 'string' && value.id && !ids.has(value.id), 'Ungültige oder doppelte ID')
    ids.add(value.id)
  }
  return { values, ids }
}

function workspace(value: ObjectRecord) {
  fields(value, ['id', 'name', 'place', 'focus'])
  const people = collection(value.people)
  const families = collection(value.families)
  const events = collection(value.events)
  const places = collection(value.places)
  const sources = collection(value.sources)
  const citations = collection(value.citations)
  const notes = collection(value.notes)
  invariant(people.ids.has(value.focus) || !people.ids.size && value.focus === '', 'Ungültige Fokusperson')

  for (const person of people.values) {
    fields(person, ['name', 'updated'], ['birthName', 'marriedName', 'birth', 'death', 'place', 'occupation', 'placeId'])
    if (person.alternativeNames !== undefined) strings(person.alternativeNames)
    invariant(person.placeId === undefined || places.ids.has(person.placeId), 'Geburtsort fehlt')
    invariant(person.photo === undefined || Number.isInteger(person.photo) && Number(person.photo) >= 0 && Number(person.photo) <= 8, 'Ungültiges Porträt')
  }
  for (const family of families.values) {
    fields(family, ['union'], ['title'])
    kind(family.union, { unknown: '', marriage: '', partnership: '', parental: '' })
    const adults = strings(family.adults)
    const children = strings(family.children)
    invariant(adults.length <= 2 && new Set(adults).size === adults.length && new Set(children).size === children.length, 'Ungültige Familienrollen')
    invariant(adults.every((id) => !children.includes(id)), 'Doppelte Familienrolle')
    invariant([...adults, ...children].every((id) => people.ids.has(id)), 'Familienmitglied fehlt')
    for (const link of array(family.parentages).map(record)) {
      kind(link.kind, { biological: '', adoptive: '', social: '' })
      invariant(typeof link.parent === 'string' && adults.includes(link.parent)
        && typeof link.child === 'string' && children.includes(link.child), 'Elternschaft passt nicht zur Familie')
    }
  }
  validateRelationships(families.values as Project['families'])

  for (const event of events.values) {
    kind(event.kind, eventKinds)
    kind(event.precision, precisions, true)
    fields(event, [], ['title', 'date', 'detail'])
    const family = event.familyId === undefined ? undefined : families.values.find(({ id }) => id === event.familyId)
    invariant(event.personId !== undefined || family, 'Ereignis ohne Bezug')
    invariant(event.personId === undefined || people.ids.has(event.personId), 'Ereignisperson fehlt')
    invariant(event.familyId === undefined || family, 'Ereignisfamilie fehlt')
    if (family && typeof event.personId === 'string') {
      invariant([...strings(family.adults), ...strings(family.children)].includes(event.personId), 'Person gehört nicht zur Ereignisfamilie')
    }
    invariant(event.placeId === undefined || places.ids.has(event.placeId), 'Ereignisort fehlt')
  }
  for (const place of places.values) {
    fields(place, ['name'], ['region'])
    if (place.aliases !== undefined) strings(place.aliases)
    if (place.latitude !== undefined || place.longitude !== undefined) {
      invariant(typeof place.latitude === 'number' && Math.abs(place.latitude) <= 90
        && typeof place.longitude === 'number' && Math.abs(place.longitude) <= 180, 'Ungültiges Koordinatenpaar')
    }
  }
  for (const source of sources.values) {
    kind(source.kind, sourceKinds)
    fields(source, ['title'], ['author', 'archive', 'signature', 'period', 'url', 'description'])
  }
  const preferred = new Set<string>()
  for (const cite of citations.values) {
    kind(cite.status, evidenceStatuses)
    kind(cite.confidence, confidenceLevels, true)
    fields(cite, ['sourceId', 'reference', 'claim'], ['value', 'transcription', 'note'])
    invariant(sources.ids.has(cite.sourceId), 'Belegquelle fehlt')
    const target = record(cite.target)
    if (target.kind === 'relationship') {
      const family = families.values.find(({ id }) => id === target.id)
      invariant(family && array(family.parentages).map(record).some(({ parent, child }) => parent === target.parent && child === target.child), 'Belegte Elternschaft fehlt')
    } else {
      invariant((target.kind === 'person' && people.ids.has(target.id)) || (target.kind === 'event' && events.ids.has(target.id)), 'Belegbezug fehlt')
    }
    if (cite.status === 'preferred') {
      const key = JSON.stringify([target.kind, target.id, target.parent, target.child, String(cite.claim).toLowerCase()])
      invariant(!preferred.has(key), 'Doppelte bevorzugte Aussage')
      preferred.add(key)
    }
  }
  const noteTargets = { person: people.ids, family: families.ids, event: events.ids, source: sources.ids }
  for (const note of notes.values) {
    kind(note.status, noteStatuses, true)
    fields(note, ['title', 'text'], ['legacyDate', 'createdAt', 'updatedAt'])
    for (const date of [note.createdAt, note.updatedAt]) {
      invariant(date === undefined || Number.isFinite(Date.parse(String(date))), 'Ungültiger Notizzeitpunkt')
    }
    for (const link of array(note.links).map(record)) {
      invariant(typeof link.kind === 'string' && Object.hasOwn(noteTargets, link.kind)
        && noteTargets[link.kind as keyof typeof noteTargets].has(link.id), 'Notizbezug fehlt')
    }
  }
}

export function decodeSnapshot<T>(raw: string, version: string, migrate: (entries: T[]) => unknown) {
  try {
    const input = JSON.parse(raw) as unknown
    collection(input)
    const projected = migrate(input as T[])
    for (const project of collection(projected).values) workspace(project)
    return projected as Project[]
  } catch (error) {
    throw new InvalidSnapshot(version, error)
  }
}
