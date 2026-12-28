import type { Person, Project } from '@/api/types'
import { evidenceFor, lifeDate, personPlace } from '@/features/research/presentation'

export function years(person: Person, project?: Project) {
  // Only shorten unqualified calendar dates. Preserve historical qualifiers verbatim.
  const start = lifeDate(project, person, 'birth')?.replace(
    /^(?:\d{1,2}\. )?(?:Januar|Februar|März|April|Mai|Juni|Juli|August|September|Oktober|November|Dezember) (\d{4})$/,
    '$1',
  )
  const death = lifeDate(project, person, 'death')
  if (start?.startsWith('zwischen ') && death) {
    return start.replace('zwischen ', '').replace(' und ', '–') + ' · † ' + death
  }
  if (!start && !death) return 'Lebensdaten unbekannt'
  if (!death) return 'geb. ' + start
  return (start ?? '?') + ' – ' + death
}

export function matches(person: Person, query: string, project?: Project) {
  const terms = [person.name, person.birthName, person.marriedName, ...(person.alternativeNames ?? []), project ? personPlace(project, person) : person.place, person.occupation, lifeDate(project, person, 'birth'), lifeDate(project, person, 'death')]
  return terms.join(' ').toLowerCase().includes(query.trim().toLowerCase())
}

export function sourcesFor(project: Project, person: Person) {
  const ids = new Set(evidenceFor(project, person.id).map(({ sourceId }) => sourceId))
  return project.sources.filter(({ id }) => ids.has(id))
}

export { relatives } from '@/features/families/relationships'
