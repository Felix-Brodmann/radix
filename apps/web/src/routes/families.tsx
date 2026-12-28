import { useState } from 'react'
import { Link, useNavigate, useParams } from '@tanstack/react-router'
import { ArrowRight, HeartHandshake, Plus, Search, Trash2 } from 'lucide-react'
import { commands, useWorkspaceMutation } from '@/api/commands'
import type { Family, Project } from '@/api/types'
import { useProject } from '@/app/project'
import { FamilyEditor, type FamilyEdit } from '@/components/genealogy/family-editor'
import { ConfirmChange } from '@/components/genealogy/manage-dialog'
import { PersonRow } from '@/components/genealogy/person'
import { Button } from '@/components/ui/button'
import { familyName, parentageLabels, unionLabels } from '@/features/families/relationships'
import { matches } from '@/features/people/presentation'
import { AddCitation, AddEvent, CitationCard, EventEntry } from './archive'
import { NotFoundPage } from './not-found'

export function matchesFamily(project: Project, family: Family, query: string) {
  const term = query.trim().toLowerCase()
  return familyName(project, family).toLowerCase().includes(term) || project.people.some((person) =>
    (family.adults.includes(person.id) || family.children.includes(person.id)) && matches(person, query, project),
  )
}

export function FamilyLink({ project, family, close }: { project: Project; family: Family; close?: () => void }) {
  return (
    <Link className="person-row" to="/familien/$id" params={{ id: family.id }} onClick={close}>
      <HeartHandshake className="text-primary" />
      <span className="grow">
        <strong>{familyName(project, family)}</strong>
        <small>{unionLabels[family.union]} · {family.children.length === 1 ? '1 Kind' : family.children.length + ' Kinder'}</small>
      </span>
      <ArrowRight size={16} />
    </Link>
  )
}

export function Families() {
  const { project } = useProject()
  const [query, setQuery] = useState('')
  const [kind, setKind] = useState('')
  const [children, setChildren] = useState('')
  const [edit, setEdit] = useState<FamilyEdit>()
  const navigate = useNavigate()
  const families = project.families.filter((family) =>
    matchesFamily(project, family, query) && (!kind || family.union === kind)
    && (!children || (children === 'with') === !!family.children.length),
  )
  return (
    <div className="page stack">
      <div className="section-head">
        <h1>Familien</h1>
        <Button onClick={() => setEdit({})}><Plus /> Familie anlegen</Button>
      </div>
      <div className="filters">
        <div className="search-field">
          <Search />
          <input type="search" aria-label="Familien suchen" placeholder="Familie oder Name …" value={query} onChange={(event) => setQuery(event.target.value)} />
        </div>
        <select aria-label="Verbandstyp filtern" value={kind} onChange={(event) => setKind(event.target.value)}>
          <option value="">Alle Verbandstypen</option>
          {Object.entries(unionLabels).map(([id, label]) => <option key={id} value={id}>{label}</option>)}
        </select>
        <select aria-label="Nach Kindern filtern" value={children} onChange={(event) => setChildren(event.target.value)}>
          <option value="">Alle Familien</option><option value="with">Mit Kindern</option><option value="without">Ohne Kinder</option>
        </select>
      </div>
      <section className="panel reading stack" aria-label="Familienverbände">
        {families.map((family) => <FamilyLink project={project} family={family} key={family.id} />)}
        {!families.length && <p className="empty">{project.families.length ? 'Keine Familien mit diesen Filtern gefunden.' : 'Lege den ersten Familienverband an.'}</p>}
      </section>
      <p className="muted" role="status">{families.length} von {project.families.length} Familien</p>
      {edit && <FamilyEditor edit={edit} close={() => setEdit(undefined)} saved={(id) => void navigate({ to: '/familien/$id', params: { id } })} />}
    </div>
  )
}

export function FamilyProfile() {
  const { id } = useParams({ from: '/familien/$id' })
  const { project } = useProject()
  const navigate = useNavigate()
  const [dialog, setDialog] = useState<'edit' | 'delete'>()
  const remove = useWorkspaceMutation(() => commands.deleteFamily(project.id, id))
  const family = project.families.find((entry) => entry.id === id)
  if (!family) return <NotFoundPage />
  const named = (personId: string) => project.people.find((person) => person.id === personId)!
  const events = project.events.filter((event) => event.familyId === id)
  return (
    <div className="page stack">
      <Link to="/familien" className="muted">Alle Familien</Link>
      <header className="section-head family-heading">
        <div><h1>{familyName(project, family)}</h1><p className="muted">{unionLabels[family.union]}</p></div>
        <div className="actions">
          <Button variant="outline" onClick={() => setDialog('edit')}>Familie bearbeiten</Button>
          <Button variant="outline" aria-label="Familie löschen" onClick={() => { remove.reset(); setDialog('delete') }}><Trash2 /></Button>
        </div>
      </header>
      <div className="columns family-columns">
        <div className="stack">
          <section className="panel">
            <h2>Erwachsene</h2>
            {family.adults.map((personId) => <PersonRow key={personId} person={named(personId)} />)}
            {family.adults.length < 2 && family.children.length > 0 && (
              <Button variant="outline" onClick={() => setDialog('edit')}>Unbekannten Elternteil zuordnen</Button>
            )}
          </section>
          <section className="panel stack">
            <h2>Kinder</h2>
            {family.children.map((child) => {
              const edges = family.parentages.filter((link) => link.child === child)
              return <div key={child} className="family-child">
                <PersonRow person={named(child)} />
                <ul className="family-roles">
                  {edges.map(({ parent, kind }) => <li key={parent}><strong>{parentageLabels[kind]}</strong> · {named(parent).name}
                    <details className="relationship-research"><summary>Belege zur Beziehung</summary>
                      {project.citations.filter(({ target }) => target.kind === 'relationship' && target.id === id && target.parent === parent && target.child === child)
                        .map((citation) => <CitationCard citation={citation} key={citation.id} />)}
                      <AddCitation target={{ kind: 'relationship', id, parent, child }} />
                    </details>
                  </li>)}
                  {edges.filter(({ kind }) => kind === 'biological').length < 2 && <li className="muted">Biologische Elternschaft teilweise oder ganz unbekannt</li>}
                </ul>
              </div>
            })}
            {!family.children.length && <p className="muted">Keine Kinder zugeordnet.</p>}
          </section>
        </div>
        <section className="panel">
          <div className="section-head research-heading"><h2>Vorhandene Ereignisse</h2><AddEvent initial={{ familyId: id, kind: 'marriage' }} /></div>
          {events.map((event) => <div className="family-event" key={event.id}><EventEntry compact event={event} /></div>)}
          {!events.length && <p className="muted">Keine Familienereignisse zugeordnet.</p>}
        </section>
      </div>
      {dialog === 'edit' && <FamilyEditor edit={{ family }} close={() => setDialog(undefined)} />}
      {dialog === 'delete' && (
        <ConfirmChange title="Familie löschen" confirm="Familie löschen" busy={remove.isPending}
          error={remove.error} close={() => setDialog(undefined)}
          submit={() => { void remove.mutateAsync(undefined).then(() => navigate({ to: '/familien' })).catch(() => undefined) }}>
          { `„${familyName(project, family)}“ und die darin erfassten Eltern-Kind-Zuordnungen werden entfernt. Personen, Ereignisse und Belege bleiben erhalten.` }
        </ConfirmChange>
      )}
    </div>
  )
}
