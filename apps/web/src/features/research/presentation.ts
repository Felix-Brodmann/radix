import type { Citation, Event, Person, Project } from '@/api/types'
import { familyName } from '@/features/families/relationships'
import { eventKinds } from './labels'

export function eventName(event: Event) {
  return event.title || eventKinds[event.kind]
}

export function nameOf(project: Project, kind: 'person' | 'family' | 'event' | 'source' | 'place', id?: string) {
  if (kind === 'person') return project.people.find((p) => p.id === id)?.name
  if (kind === 'family') {
    const family = project.families.find((f) => f.id === id)
    return family && familyName(project, family)
  }
  if (kind === 'event') {
    const event = project.events.find((e) => e.id === id)
    return event && eventName(event)
  }
  if (kind === 'place') return project.places.find((p) => p.id === id)?.name
  return project.sources.find((s) => s.id === id)?.title
}

export function personPlace(project: Project, person: Person) {
  return nameOf(project, 'place', person.placeId) ?? person.place
}

export function evidenceFor(project: Project, personId: string) {
  return project.citations.filter(({ target }) => {
    if (target.kind === 'person') return target.id === personId
    if (target.kind === 'relationship') return target.parent === personId || target.child === personId
    return project.events.some((event) => event.id === target.id && event.personId === personId)
  })
}

export function evidenceTarget(project: Project, { target }: Citation) {
  if (target.kind === 'relationship') {
    return [nameOf(project, 'person', target.parent), nameOf(project, 'person', target.child)].join(' → ')
  }
  const name = nameOf(project, target.kind, target.id)
  const person = target.kind === 'event' ? project.events.find((event) => event.id === target.id)?.personId : undefined
  return [name, nameOf(project, 'person', person)].filter(Boolean).join(' · ')
}

export function noteDate(value?: string) {
  return value ? new Intl.DateTimeFormat('de-DE', { dateStyle: 'medium' }).format(new Date(value)) : undefined
}

export function matchesText(query: string, ...parts: (string | undefined)[]) {
  return parts.join(' ').toLocaleLowerCase('de').includes(query.trim().toLocaleLowerCase('de'))
}

export function timeline(project: Project, person: Person): Event[] {
  const events = project.events.filter(({ personId }) => personId === person.id)
  const displayed = [...events]
  for (const kind of ['birth', 'death'] as const) {
    if (events.some((event) => event.kind === kind)) continue
    const date = person[kind]
    if (kind === 'death' && !date) continue
    displayed.push({ id: 'legacy-' + kind, kind, date, placeId: kind === 'birth' ? person.placeId : undefined,
      detail: kind === 'birth' && !person.placeId ? person.place : undefined })
  }
  return displayed.sort((a, b) => year(a) - year(b) || (a.kind === 'birth' ? -1 : b.kind === 'birth' ? 1 : 0))
}

function year(event: Event) {
  return Number(event.date?.match(/\b\d{3,4}\b/)?.[0] ?? (event.kind === 'birth' ? -1 : 99999))
}

export function lifeDate(project: Project | undefined, person: Person, kind: 'birth' | 'death') {
  const event = project?.events.find((entry) => entry.personId === person.id && entry.kind === kind)
  return event ? event.date : person[kind]
}
