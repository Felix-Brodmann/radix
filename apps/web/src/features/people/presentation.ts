import type { Person, Project } from '@/api/types'

export function years(person: Person) {
  // Only shorten unqualified calendar dates. Preserve historical qualifiers verbatim.
  const start = person.birth?.replace(
    /^(?:\d{1,2}\. )?(?:Januar|Februar|März|April|Mai|Juni|Juli|August|September|Oktober|November|Dezember) (\d{4})$/,
    '$1',
  )
  if (start?.startsWith('zwischen ') && person.death) {
    return start.replace('zwischen ', '').replace(' und ', '–') + ' · † ' + person.death
  }
  if (!start && !person.death) return 'Lebensdaten unbekannt'
  if (!person.death) return 'geb. ' + start
  return (start ?? '?') + ' – ' + person.death
}

export function matches(person: Person, query: string) {
  const terms = [person.name, person.birthName, person.marriedName, ...(person.alternativeNames ?? []), person.place, person.occupation, person.birth, person.death]
  return terms.join(' ').toLowerCase().includes(query.trim().toLowerCase())
}

export function sourcesFor(project: Project, person: Person) {
  return project.sources.filter(
    (source) =>
      source.person === person.id || person.events?.some((event) => event.source === source.id),
  )
}

export function relatives(project: Project, id: string) {
  const roles = new Map<string, string>()
  const parents: string[] = project.families.find((family) => family.child === id)?.partners ?? []
  for (const { partners, child } of project.families) {
    if (child === id) partners.forEach((parent) => roles.set(parent, 'Elternteil · biologisch'))
    else if (partners.includes(id)) {
      roles.set(partners.find((p) => p !== id)!, 'Partnerschaft')
      roles.set(child, 'Kind · biologisch')
    } else {
      const shared = partners.filter((parent) => parents.includes(parent)).length
      if (shared) roles.set(child, shared === 1 ? 'Halbgeschwister' : 'Geschwister')
    }
  }
  for (const { parent, child } of project.adoptions) {
    if (child === id) roles.set(parent, 'Adoptivelternteil')
    if (parent === id) roles.set(child, 'Adoptivkind')
  }
  return [...roles].map(([key, role]) => ({ person: project.people.find((p) => p.id === key)!, role }))
}
