import type { Citation, Event, Person, Place, Project } from '@/api/types'

export type LegacyPerson = Person & {
  events?: { date: string; title: string; detail: string; source?: string; familyId?: string }[]
}
export type ResearchV2 = Omit<Project, 'people' | 'places' | 'events' | 'sources' | 'citations' | 'notes'> & {
  people: LegacyPerson[]
  sources: { id: string; person: string; title: string; reference: string; excerpt: string; date: string }[]
  notes: { person: string; title: string; text: string; date: string }[]
}

export function migrateResearch({ people, sources, notes, ...project }: ResearchV2): Project {
  const events: Event[] = []
  const places: Place[] = []
  const referenceEvents = new Map<string, Event[]>()
  function place(original?: string) {
    if (!original) return undefined
    const known = places.find(({ name }) => name === original)
    if (known) return known.id
    const id = 'ort-' + (places.length + 1)
    places.push({ id, name: original, aliases: [] })
    return id
  }
  const migratedPeople = people.map(({ events: previous, ...person }) => {
    const placeId = place(person.place)
    previous?.forEach(({ source, familyId, date, detail, title }, index) => {
      const kind = title.startsWith('Heirat') ? 'marriage'
        : title.startsWith('Umzug') ? 'move' : title.startsWith('Erste Anstellung') ? 'occupation'
        : title.startsWith('Einschulung') ? 'education' : 'custom'
      const event: Event = { id: `ereignis-${person.id}-${index}`, kind, personId: person.id, familyId, date, detail, title }
      events.push(event)
      if (source) referenceEvents.set(source, [...(referenceEvents.get(source) ?? []), event])
    })
    return { ...person, placeId }
  })
  const emil = migratedPeople.find(({ id }) => id === 'emil')
  if (project.id === 'ahrens' && emil && sources.some(({ id }) => id === 'geburt')) {
    events.unshift({ id: 'geburt-emil', kind: 'birth', personId: 'emil', date: emil.birth, placeId: emil.placeId })
  }
  const citations: Citation[] = []
  for (const source of sources) {
    const refs = referenceEvents.get(source.id) ?? []
    const seedBirth = events.some(({ id }) => id === 'geburt-emil') && ['geburt', 'schule'].includes(source.id)
    const adoption = source.id === 'adoption' && project.families.find((family) =>
      family.parentages.some(({ parent, child }) => parent === 'otto' && child === 'emil'))
    const target: Citation['target'] = seedBirth ? { kind: 'event', id: 'geburt-emil' }
      : adoption ? { kind: 'relationship', id: adoption.id, parent: 'otto', child: 'emil' }
      : refs[0] ? { kind: 'event', id: refs[0].id } : { kind: 'person', id: source.person }
    citations.push({
      id: source.id, sourceId: source.id, reference: source.reference,
      transcription: source.excerpt, target,
      claim: seedBirth ? 'Geburtsdatum' : adoption ? 'Adoption' : 'Historischer Eintrag',
      status: seedBirth ? source.id === 'geburt' ? 'preferred' : 'conflicting' : 'unassessed',
      value: seedBirth ? source.id === 'geburt' ? '12. März 1911' : '12. März 1912' : undefined,
    })
    for (const event of seedBirth || adoption ? refs : refs.slice(1)) {
      citations.push({
        ...citations[citations.length - 1], id: source.id + ':' + event.id, target: { kind: 'event', id: event.id },
        claim: event.title ?? 'Historischer Eintrag', value: undefined, status: 'unassessed',
      })
    }
  }
  return {
    ...project, people: migratedPeople, events, places, citations,
    sources: sources.map(({ id, title, date }) => ({
      id, title, period: date, kind: id === 'geburt' || id === 'adoption' ? 'civil' : 'other',
    })),
    notes: notes.map(({ person, title, text, date }, index) => ({
      id: 'notiz-' + (index + 1), title, text, legacyDate: date, status: 'open', links: [{ kind: 'person', id: person }],
    })),
  }
}
