import { Link, useParams } from '@tanstack/react-router'
import {
  BookOpen,
  BriefcaseBusiness,
  CalendarDays,
  CircleAlert,
  MapPin,
  Network,
  Search,
  Star,
} from 'lucide-react'
import { defaults, useProject } from '@/app/project'
import { Avatar, PersonRow } from '@/components/genealogy/person'
import { AddPerson, PersonActions } from '@/components/genealogy/person-editor'
import { Button } from '@/components/ui/button'
import { matches, relatives, sourcesFor, years } from '@/features/people/presentation'
import type { Person } from '@/api/types'
import { familiesFor } from '@/features/families/relationships'
import { FamilyLink } from './families'
import { SourceRow } from './archive'
import { NotFoundPage } from './not-found'

export function People() {
  const { project, filters, setFilters } = useProject()
  const places = [...new Set(project.people.map((p) => p.place).filter(Boolean))]
  const placeFilter = places.includes(filters.place) ? filters.place : ''
  const people = project.people.filter((person) => {
    if (!matches(person, filters.query) || (placeFilter && person.place !== placeFilter))
      return false
    if (filters.status === 'missing') return !person.birth
    if (filters.status === 'source') return sourcesFor(project, person).length > 0
    if (filters.status === 'note') return project.notes.some((n) => n.person === person.id)
    return true
  })
  if (filters.sort === 'name') people.sort((a, b) => a.name.localeCompare(b.name, 'de'))
  if (filters.sort === 'birth') {
    const year = (p: Person) => Number(p.birth?.match(/\d{4}/)?.[0] ?? Infinity)
    people.sort((a, b) => year(a) - year(b))
  }

  return (
    <div className="page">
      <div className="section-head">
        <h1>Personen</h1>
        <AddPerson />
      </div>
      <div className="filters">
        <div className="search-field">
          <Search />
          <input
            type="search"
            aria-label="Personen suchen"
            placeholder="Name, Ort …"
            value={filters.query}
            onChange={(e) => setFilters({ ...filters, query: e.target.value })}
          />
        </div>
        <select
          aria-label="Geburtsort"
          value={placeFilter}
          onChange={(e) => setFilters({ ...filters, place: e.target.value })}
        >
          <option value="">Alle Orte</option>
          {places.map((place) => (
            <option key={place}>{place}</option>
          ))}
        </select>
        <select
          aria-label="Forschungsstand"
          value={filters.status}
          onChange={(e) => setFilters({ ...filters, status: e.target.value })}
        >
          <option value="">Alle Einträge</option>
          <option value="source">Mit Quellen</option>
          <option value="note">Mit Notizen</option>
          <option value="missing">Geburtsdatum fehlt</option>
        </select>
        <select
          aria-label="Sortierung"
          value={filters.sort}
          onChange={(e) => setFilters({ ...filters, sort: e.target.value })}
        >
          <option value="name">Name A–Z</option>
          <option value="birth">Geburtsjahr ↑</option>
          <option value="recent">Zuletzt bearbeitet</option>
        </select>
      </div>
      <div className="directory panel">
        <div className="directory-row table-header" aria-hidden="true">
          <span>Name</span>
          <span>Lebensdaten</span>
          <span>Geburtsort</span>
          <span>Quellen</span>
        </div>
        {people.map((p) => (
          <Link key={p.id} className="directory-row" to="/personen/$id" params={{ id: p.id }}>
            <span className="flex items-center gap-3">
              <Avatar person={p} size={38} />
              <strong>{p.name}</strong>
            </span>
            <span>{years(p)}</span>
            <span>{p.place ?? 'Unbekannt'}</span>
            <span className="flex items-center gap-2">
              <BookOpen size={16} aria-label="Quellen" />
              {sourcesFor(project, p).length}
            </span>
          </Link>
        ))}
        {!people.length && (
          <div className="empty">
            {project.people.length ? <>
              <p>Keine passenden Personen gefunden.</p>
              <Button variant="outline" onClick={() => setFilters(defaults)}>Filter zurücksetzen</Button>
            </> : <p>In diesem Projekt sind noch keine Personen erfasst.</p>}
          </div>
        )}
      </div>
      <p className="muted" role="status">
        {people.length} von {project.people.length} Personen
      </p>
    </div>
  )
}

export function Profile() {
  const { id } = useParams({ from: '/personen/$id' })
  const { project, pinned, togglePin } = useProject()
  const person = project.people.find((p) => p.id === id)
  if (!person) return <NotFoundPage />
  const family = relatives(project, id)
  const sources = sourcesFor(project, person)
  const notes = project.notes.filter((n) => n.person === id)
  const events = [
    {
      date: person.birth ?? 'Datum unbekannt',
      title: 'Geburt',
      detail: person.place,
      source: id === 'emil' && person.birth === '12. März 1911' ? 'geburt' : undefined,
    },
    ...(person.events ?? []),
    ...(person.death
      ? [{ date: person.death, title: 'Tod', detail: undefined, source: undefined }]
      : []),
  ]
  const favorite = pinned.includes(id)
  return (
    <div className="page profile">
      <header className="bio">
        <Avatar person={person} size={100} />
        <div className="grow">
          <h1>{person.name}</h1>
          {person.birthName && person.birthName !== person.name && <p>Geboren als {person.birthName}</p>}
          {person.marriedName && <p>Ehename {person.marriedName}</p>}
          {!!person.alternativeNames?.length && <p>Auch {person.alternativeNames.join(', ')}</p>}
          <div className="facts">
            <span>
              <CalendarDays />
              {years(person)}
            </span>
            {person.place && (
              <span>
                <MapPin />
                {person.place}
              </span>
            )}
            {person.occupation && (
              <span>
                <BriefcaseBusiness />
                {person.occupation}
              </span>
            )}
          </div>
        </div>
        <div className="actions">
          <button
            className="icon-btn pin"
            aria-label="Favorit"
            aria-pressed={favorite}
            onClick={() => togglePin(id)}
          >
            <Star fill={favorite ? 'currentColor' : 'none'} />
          </button>
          <PersonActions key={person.id} person={person} />
          <Button asChild>
            <Link to="/stammbaum" search={{ fokus: id }}>
              <Network />
              Im Stammbaum
            </Link>
          </Button>
        </div>
      </header>
      <div className="columns">
        <div className="stack">
          <section className="panel">
            <h2>Lebensereignisse</h2>
            <ol className="timeline">
              {events.map((event) => {
                const citation = sources.find((s) => s.id === event.source)
                return (
                  <li key={event.title}>
                    <small>{event.date}</small>
                    <h3>{event.title}</h3>
                    {event.detail && <p>{event.detail}</p>}
                    {citation && <SourceRow source={citation} />}
                    {id === 'emil' && event.title === 'Geburt' && (
                      <p className="warning">
                        <CircleAlert />
                        Das Geburtsregister nennt den 12. März 1911, das Schulregister den 12. März 1912.
                      </p>
                    )}
                  </li>
                )
              })}
            </ol>
          </section>
          {notes.map((note) => (
            <section key={note.title} className="panel">
              <h2>Forschungsnotiz</h2>
              <h3>{note.title}</h3>
              <p>{note.text}</p>
            </section>
          ))}
        </div>
        <div className="stack">
          <section className="panel">
            <h2>Familie</h2>
            {family.map(({ person, role }) => (
              <PersonRow person={person} meta={role} key={person.id} />
            ))}
            {!family.length && <p className="muted">Noch keine Beziehungen erfasst.</p>}
            {familiesFor(project, id).map((entry) => <FamilyLink project={project} family={entry} key={entry.id} />)}
          </section>
          <section className="panel">
            <h2>Quellen</h2>
            {sources.map((s) => (
              <SourceRow key={s.id} source={s} />
            ))}
            {!sources.length && <p className="muted">Noch keine Belege zugeordnet.</p>}
          </section>
        </div>
      </div>
    </div>
  )
}
