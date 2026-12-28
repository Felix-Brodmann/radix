export type Person = {
  id: string
  name: string
  alias?: string
  photo?: number
  birth?: string
  death?: string
  place?: string
  occupation?: string
  updated: string
  events?: { date: string; title: string; detail: string; source?: string }[]
}

export type Family = { partners: [string, string]; child: string }
export type Adoption = { parent: string; child: string }
export type Citation = {
  id: string
  person: string
  title: string
  reference: string
  excerpt: string
  date: string
}

export type Note = { person: string; title: string; text: string; date: string }

export type Project = {
  id: string
  name: string
  place: string
  focus: string
  people: Person[]
  families: Family[]
  adoptions: Adoption[]
  sources: Citation[]
  notes: Note[]
}

export const projects: Project[] = [
  {
    id: 'ahrens',
    name: 'Familie Ahrens',
    place: 'Lindenwerder',
    focus: 'clara',
    people: [
      {
        id: 'emil',
        name: 'Emil Heller',
        photo: 1,
        birth: '12. März 1911',
        death: '1984',
        place: 'Lindenwerder',
        occupation: 'Tischler',
        updated: 'Vor 12 Min.',
        events: [
          { date: '1917', title: 'Einschulung', detail: 'Volksschule Lindenwerder', source: 'schule' },
          {
            date: '1921',
            title: 'Adoption',
            detail: 'Otto Weber nimmt Emil als Sohn an.',
            source: 'adoption',
          },
          {
            date: '1926',
            title: 'Beginn der Tischlerlehre',
            detail: 'Werkstatt am Mühlengraben, Uferfelde',
          },
        ],
      },
      {
        id: 'clara',
        name: 'Clara Ahrens',
        alias: 'Clara Heller',
        photo: 0,
        birth: 'Mai 1887',
        death: '1962',
        place: 'Lindenwerder',
        occupation: 'Schneiderin',
        updated: 'Vor 1 Std.',
        events: [
          {
            date: '1909',
            title: 'Heirat mit Paul Heller',
            detail: 'Clara führt fortan den Namen Heller.',
          },
          { date: '12. März 1911', title: 'Geburt von Emil', detail: 'Lindenwerder', source: 'geburt' },
          { date: '1918', title: 'Geburt von Ida', detail: 'Lindenwerder' },
        ],
      },
      {
        id: 'johann',
        name: 'Johann Ahrens',
        photo: 3,
        birth: 'um 1858',
        death: '1927',
        place: 'Uferfelde',
        occupation: 'Bootsbauer',
        updated: 'Gestern',
        events: [{ date: '1886', title: 'Umzug', detail: 'Von Uferfelde nach Lindenwerder' }],
      },
      {
        id: 'marta',
        name: 'Marta Winter',
        photo: 4,
        birth: 'zwischen 1860 und 1863',
        death: '1931',
        place: 'Lindenwerder',
        updated: 'Gestern',
      },
      {
        id: 'ida',
        name: 'Ida Weber',
        photo: 2,
        birth: '1918',
        death: '1996',
        place: 'Lindenwerder',
        occupation: 'Lehrerin',
        updated: 'Vor 3 Tagen',
        events: [{ date: '1941', title: 'Erste Anstellung', detail: 'Dorfschule in Uferfelde' }],
      },
      {
        id: 'paul',
        name: 'Paul Heller',
        photo: 5,
        birth: 'vor 1885',
        death: '1915',
        place: 'Uferfelde',
        updated: 'Vor 4 Tagen',
        events: [{ date: '1909', title: 'Heirat mit Clara Ahrens', detail: 'Lindenwerder' }],
      },
      {
        id: 'otto',
        name: 'Otto Weber',
        photo: 6,
        death: '1954',
        updated: 'Vor 6 Tagen',
        events: [
          {
            date: '1921',
            title: 'Adoption von Emil Heller',
            detail: 'Lindenwerder',
            source: 'adoption',
          },
        ],
      },
    ],
    families: [
      { partners: ['johann', 'marta'], child: 'clara' },
      { partners: ['paul', 'clara'], child: 'emil' },
      { partners: ['clara', 'otto'], child: 'ida' },
    ],
    adoptions: [{ parent: 'otto', child: 'emil' }],
    sources: [
      {
        id: 'geburt',
        person: 'emil',
        title: 'Geburtsregister Lindenwerder',
        reference: 'Blatt 17, Eintrag 42',
        date: '1911',
        excerpt:
          'Emil Heller, geboren am 12. März 1911 zu Lindenwerder. Eltern Paul Heller und Clara Heller, geborene Ahrens.',
      },
      {
        id: 'schule',
        person: 'emil',
        title: 'Schulregister Lindenwerder',
        reference: 'Blatt 8',
        date: '1917',
        excerpt: 'Aufnahme zum Frühjahr 1917. Emil Heller, geboren am 12. März 1912 in Lindenwerder.',
      },
      {
        id: 'adoption',
        person: 'emil',
        title: 'Adoptionsvermerk',
        reference: 'Eintrag 5',
        date: '1921',
        excerpt:
          'Die Annahme des Emil Heller als Sohn durch Otto Weber zu Lindenwerder wird im Jahr 1921 vermerkt.',
      },
    ],
    notes: [
      {
        person: 'emil',
        title: 'Geburtsjahr überprüfen',
        text: 'Das Schulregister nennt 1912, das Geburtsregister 1911. Beide Einträge vergleichen.',
        date: 'Heute',
      },
      {
        person: 'marta',
        title: 'Taufeintrag suchen',
        text: 'Kirchenbücher von Lindenwerder für die Jahre 1860 bis 1863 durchsehen.',
        date: 'Gestern',
      },
      {
        person: 'otto',
        title: 'Herkunft klären',
        text: 'Gibt der Adoptionsvermerk einen Hinweis auf Ottos Geburtsort?',
        date: 'Vor 3 Tagen',
      },
    ],
  },
  {
    id: 'moeller',
    name: 'Familie Möller',
    place: 'Uferfelde',
    focus: 'rosa',
    people: [
      { id: 'rosa', name: 'Rosa Möller', birth: '1892', place: 'Uferfelde', updated: 'Gestern' },
      {
        id: 'grete',
        name: 'Margarethe Elisabeth Möller',
        birth: 'um 1865',
        place: 'Uferfelde am Mühlengraben',
        updated: 'Vor 4 Tagen',
        photo: 7,
      },
      { id: 'karl', name: 'Karl Lind', birth: '1861', updated: 'Vor 5 Tagen', photo: 8 },
    ],
    families: [{ partners: ['grete', 'karl'], child: 'rosa' }],
    sources: [],
    adoptions: [],
    notes: [
      {
        person: 'rosa',
        title: 'Geburtsurkunde anfragen',
        text: 'Das Standesamt von Uferfelde nach einem Eintrag für 1892 fragen.',
        date: 'Gestern',
      },
    ],
  },
]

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
  const terms = [person.name, person.alias, person.place, person.occupation, person.birth, person.death]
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
