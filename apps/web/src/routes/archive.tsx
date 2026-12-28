import { useState, type ReactNode } from 'react'
import { Link, useNavigate, useParams } from '@tanstack/react-router'
import { ArrowRight, BookOpen, FileText, MapPin, NotebookPen, Plus, Search } from 'lucide-react'
import { commands } from '@/api/commands'
import type { Citation, Event, EventInput, EvidenceTarget, Note, Place, Source } from '@/api/types'
import { useProject } from '@/app/project'
import { Button } from '@/components/ui/button'
import { Modal } from '@/components/ui/dialog'
import { CitationEditor, EventEditor, NoteEditor, PlaceEditor, RemoveResearch, SourceEditor } from '@/components/genealogy/research-form'
import { confidenceLevels, eventKinds, evidenceStatuses, noteStatuses, precisions, sourceKinds } from '@/features/research/labels'
import { eventName, evidenceTarget, matchesText, nameOf, noteDate } from '@/features/research/presentation'
import { NotFoundPage } from './not-found'

type Filter = { label: string; values: Record<string, string>; value: string; change: (value: string) => void }

function ResearchPage({ title, addLabel, add, query, search, filter, empty, children }: {
  title: string; addLabel: string; add: () => void; query: string; search: (value: string) => void;
  filter?: Filter; empty?: string; children: ReactNode
}) {
  return <div className="page stack">
    <div className="section-head research-heading"><h1>{title}</h1><Button onClick={add}><Plus />{addLabel}</Button></div>
    <div className="filters">
      <div className="search-field"><Search /><input type="search" aria-label={title + ' suchen'} placeholder="Suchen …" value={query} onChange={(event) => search(event.target.value)} /></div>
      {filter && <select aria-label={filter.label} value={filter.value} onChange={(event) => filter.change(event.target.value)}>
        <option value="">Alle anzeigen</option>
        {Object.entries(filter.values).map(([id, label]) => <option value={id} key={id}>{label}</option>)}
      </select>}
    </div>
    {empty && <p className="panel muted" role="status">{empty}</p>}
    <div className="research-list stack">{children}</div>
  </div>
}

export function SourceRow({ source, onNavigate }: { source: Source; onNavigate?: () => void }) {
  return <Link className="person-row" to="/quellen/$id" params={{ id: source.id }} onClick={onNavigate}>
    <BookOpen className="text-primary" /><span className="grow">
      <strong>{source.title}</strong><small>{[sourceKinds[source.kind], source.archive, source.period].filter(Boolean).join(' · ')}</small>
    </span><ArrowRight size={16} />
  </Link>
}

export function CitationCard({ citation }: { citation: Citation }) {
  const { project } = useProject()
  const [dialog, setDialog] = useState<'view' | 'edit' | 'delete'>()
  const source = project.sources.find(({ id }) => id === citation.sourceId)
  if (!source) return null
  return <div className="citation-card">
    <button className="person-row" onClick={() => setDialog('view')}>
      <FileText className="text-primary" />
      <span className="grow"><strong>{source.title}</strong>
        <small>{citation.reference} · {evidenceStatuses[citation.status]}</small>
        <small>{citation.claim}{citation.value ? ' · ' + citation.value : ''}</small>
      </span><ArrowRight size={16} />
    </button>
    {dialog === 'view' && <Modal title={source.title} close={() => setDialog(undefined)}>
      <div className="stack">
        <p className="muted">{citation.reference} · {evidenceStatuses[citation.status]}</p>
        <p>{evidenceTarget(project, citation)} · {citation.claim}{citation.value ? ' · ' + citation.value : ''}</p>
        {citation.confidence && <p className="muted">Vertrauen: {confidenceLevels[citation.confidence]}</p>}
        {citation.transcription && <blockquote className="research-text">{citation.transcription}</blockquote>}
        {citation.note && <p className="research-text">{citation.note}</p>}
        <div className="actions">
          <Button asChild variant="outline"><Link to="/quellen/$id" params={{ id: source.id }} onClick={() => setDialog(undefined)}>Quelle öffnen</Link></Button>
          <Button variant="outline" onClick={() => setDialog('edit')}>Beleg bearbeiten</Button>
          <Button variant="outline" onClick={() => setDialog('delete')}>Beleg löschen</Button>
        </div>
      </div>
    </Modal>}
    {dialog === 'edit' && <CitationEditor record={citation} close={() => setDialog(undefined)} />}
    {dialog === 'delete' && <RemoveResearch title="Beleg löschen" message="Die Fundstelle und ihre Zuordnung werden entfernt. Quelle und genealogischer Eintrag bleiben erhalten."
      write={() => commands.deleteCitation(project.id, citation.id)} close={() => setDialog(undefined)} />}
  </div>
}

export function AddCitation({ sourceId, target }: { sourceId?: string; target?: EvidenceTarget }) {
  const { project } = useProject()
  const [open, setOpen] = useState(false)
  if (!project.sources.length) {
    return <Button variant="outline" asChild><Link to="/quellen">Quellen verwalten</Link></Button>
  }
  return <>
    <Button variant="outline" onClick={() => setOpen(true)}><Plus /> Beleg erfassen</Button>
    {open && <CitationEditor sourceId={sourceId} target={target} close={() => setOpen(false)} />}
  </>
}

export function Sources() {
  const { project } = useProject()
  const [query, search] = useState('')
  const [kind, change] = useState('')
  const [open, setOpen] = useState(false)
  const rows = project.sources.filter((s) => (!kind || s.kind === kind) &&
    matchesText(query, s.title, s.archive, s.signature, s.period, s.author, s.description, s.url,
      ...project.citations.filter((c) => c.sourceId === s.id).map((c) => c.reference + ' ' + (c.transcription ?? ''))))
  return <ResearchPage title="Quellen" addLabel="Quelle anlegen" add={() => setOpen(true)} query={query} search={search}
    filter={{ label: 'Quellentyp filtern', values: sourceKinds, value: kind, change }}
    empty={rows.length ? undefined : project.sources.length ? 'Keine passenden Quellen.' : 'Lege die erste Quelle an.'}>
    {!!rows.length && <section className="panel">{rows.map((source) => <SourceRow source={source} key={source.id} />)}</section>}
    {open && <SourceEditor close={() => setOpen(false)} />}
  </ResearchPage>
}

export function SourceProfile() {
  const { project } = useProject()
  const { id } = useParams({ from: '/quellen/$id' })
  const navigate = useNavigate()
  const [dialog, setDialog] = useState<'edit' | 'delete'>()
  const source = project.sources.find((record) => record.id === id)
  if (!source) return <NotFoundPage />
  const citations = project.citations.filter((c) => c.sourceId === id)
  const fields = [['Autor oder Herausgeber', source.author], ['Archiv', source.archive], ['Signatur', source.signature], ['Zeitraum', source.period]]
  return <div className="page stack">
    <Link className="muted" to="/quellen">Alle Quellen</Link>
    <header className="section-head research-heading">
      <div><h1>{source.title}</h1><p className="muted">{sourceKinds[source.kind]}</p></div>
      <div className="actions">
        <Button variant="outline" onClick={() => setDialog('edit')}>Quelle bearbeiten</Button>
        <Button variant="outline" onClick={() => setDialog('delete')}>Quelle löschen</Button>
      </div>
    </header>
    <div className="columns family-columns">
      <section className="panel stack">
        <h2>Quellenbeschreibung</h2>
        <dl className="research-meta">{fields.filter(([, value]) => value).map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value}</dd></div>)}</dl>
        {source.description && <p className="research-text">{source.description}</p>}
        {source.url && /^https?:\/\//i.test(source.url) && <a className="underline" href={source.url} target="_blank" rel="noreferrer">Webseite der Quelle öffnen</a>}
        {!fields.some(([, value]) => value) && !source.description && !source.url && <p className="muted">Noch keine weiteren Angaben erfasst.</p>}
      </section>
      <section className="panel stack">
        <div className="section-head research-heading"><h2>Fundstellen</h2><AddCitation sourceId={source.id} /></div>
        {citations.map((citation) => <div key={citation.id}>
          <p className="muted">{evidenceTarget(project, citation)}</p><CitationCard citation={citation} />
        </div>)}
        {!citations.length && <p className="muted">Zu dieser Quelle sind noch keine Belege erfasst.</p>}
      </section>
    </div>
    {dialog === 'edit' && <SourceEditor record={source} close={() => setDialog(undefined)} />}
    {dialog === 'delete' && <RemoveResearch title="Quelle löschen" message="Die Quellenbeschreibung wird gelöscht, sofern keine Fundstellen oder Notizen auf sie verweisen."
      close={() => setDialog(undefined)} write={() => commands.deleteSource(project.id, id)} saved={() => void navigate({ to: '/quellen' })} />}
  </div>
}

export function AddEvent({ initial, label = 'Ereignis anlegen' }: { initial?: Partial<EventInput>; label?: string }) {
  const [open, setOpen] = useState(false)
  return <>
    <Button variant="outline" onClick={() => setOpen(true)}><Plus />{label}</Button>
    {open && <EventEditor initial={initial} close={() => setOpen(false)} />}
  </>
}

export function EventEntry({ event, legacy = false, compact = false }: { event: Event; legacy?: boolean; compact?: boolean }) {
  const { project } = useProject()
  const [dialog, setDialog] = useState<'edit' | 'delete'>()
  const citations = project.citations.filter(({ target }) => target.kind === 'event' && target.id === event.id)
  const actions = (
    <div className="actions research-actions">
      <Button variant="outline" onClick={() => setDialog('edit')}>{legacy ? 'Als Ereignis erfassen' : 'Ereignis bearbeiten'}</Button>
      {!legacy && <>
        <AddCitation target={{ kind: 'event', id: event.id }} />
        <Button variant="outline" onClick={() => setDialog('delete')}>Ereignis löschen</Button>
      </>}
    </div>
  )
  return <div className="stack research-entry" id={event.id}>
    <div>
      <small className="muted">{event.date ?? 'Datum unbekannt'}{event.precision ? ' · ' + precisions[event.precision] : ''}</small>
      <h3>{eventName(event)}</h3>
      {event.placeId && <p className="muted">{nameOf(project, 'place', event.placeId)}</p>}
      {event.detail && <p className="research-text">{event.detail}</p>}
    </div>
    {citations.map((citation) => <CitationCard citation={citation} key={citation.id} />)}
    {compact && !legacy ? <details className="timeline-actions">
      <summary>Ereignis verwalten</summary>{actions}
    </details> : actions}
    {dialog === 'edit' && <EventEditor record={legacy ? undefined : event} initial={legacy ? event : undefined} close={() => setDialog(undefined)} />}
    {dialog === 'delete' && <RemoveResearch title="Ereignis löschen" message="Das Ereignis wird gelöscht, sofern keine Belege oder Notizen darauf verweisen."
      write={() => commands.deleteEvent(project.id, event.id)} close={() => setDialog(undefined)} />}
  </div>
}

export function Events() {
  const { project } = useProject()
  const [query, search] = useState('')
  const [kind, change] = useState('')
  const [open, setOpen] = useState(false)
  const rows = project.events.filter((e) => (!kind || e.kind === kind) && matchesText(query, eventName(e), e.date, e.detail,
    nameOf(project, 'person', e.personId), nameOf(project, 'family', e.familyId), nameOf(project, 'place', e.placeId)))
  return <ResearchPage title="Ereignisse" addLabel="Ereignis anlegen" add={() => setOpen(true)} query={query} search={search}
    filter={{ label: 'Ereignistyp filtern', values: eventKinds, value: kind, change }} empty={rows.length ? undefined : 'Keine passenden Ereignisse.'}>
    {rows.map((event) => <article className="panel stack" key={event.id}>
      <p className="muted">{[nameOf(project, 'person', event.personId), nameOf(project, 'family', event.familyId)].filter(Boolean).join(' · ')}</p>
      <EventEntry event={event} />
    </article>)}
    {open && <EventEditor close={() => setOpen(false)} />}
  </ResearchPage>
}

export function Places() {
  const { project } = useProject()
  const [query, search] = useState('')
  const [dialog, setDialog] = useState<{ type: 'edit' | 'delete'; record?: Place }>()
  const rows = project.places.filter((place) => matchesText(query, place.name, place.region, ...place.aliases ?? []))
  return <ResearchPage title="Orte" addLabel="Ort anlegen" add={() => setDialog({ type: 'edit' })} query={query} search={search}
    empty={rows.length ? undefined : 'Keine passenden Orte.'}>
    {rows.map((place) => {
      const people = project.people.filter(({ placeId }) => placeId === place.id)
      const events = project.events.filter(({ placeId }) => placeId === place.id)
      return <article className="panel stack" key={place.id}>
        <div className="section-head research-heading"><h2><MapPin size={16} /> {place.name}</h2>
          <div className="actions">
            <Button variant="outline" onClick={() => setDialog({ type: 'edit', record: place })}>Ort bearbeiten</Button>
            <Button variant="outline" onClick={() => setDialog({ type: 'delete', record: place })}>Ort löschen</Button>
          </div>
        </div>
        {place.region && <p>{place.region}</p>}
        {!!place.aliases?.length && <p className="muted">Auch {place.aliases.join(', ')}</p>}
        {place.latitude !== undefined && <p className="muted">{place.latitude}° Breite · {place.longitude}° Länge</p>}
        <details><summary>{people.length} Personen · {events.length} Ereignisse</summary>
          <ul className="research-references">
            {people.map((p) => <li key={p.id}><Link to="/personen/$id" params={{ id: p.id }}>{p.name}</Link></li>)}
            {events.map((event) => <li key={event.id}><Link to="/ereignisse" hash={event.id}>{eventName(event)} · {event.date ?? 'Datum unbekannt'}</Link></li>)}
            {!people.length && !events.length && <li>Keine Verknüpfungen.</li>}
          </ul>
        </details>
      </article>
    })}
    {dialog?.type === 'edit' && <PlaceEditor record={dialog.record} close={() => setDialog(undefined)} />}
    {dialog?.type === 'delete' && dialog.record && <RemoveResearch title="Ort löschen" message="Der Ort wird gelöscht, sofern keine Personen oder Ereignisse auf ihn verweisen."
      write={() => commands.deletePlace(project.id, dialog.record!.id)} close={() => setDialog(undefined)} />}
  </ResearchPage>
}

export function NoteRow({ note }: { note: Note }) {
  return <Link className="note" to="/notizen" hash={note.id}>
    <NotebookPen size={18} /><span><strong>{note.title}</strong>
      <small>{[note.status ? noteStatuses[note.status] : undefined, noteDate(note.updatedAt) ?? note.legacyDate].filter(Boolean).join(' · ')}</small>
      <span className="note-body">{note.text}</span>
    </span>
  </Link>
}

export function Notes() {
  const { project } = useProject()
  const [query, search] = useState('')
  const [status, change] = useState('')
  const [dialog, setDialog] = useState<{ type: 'edit' | 'delete'; record?: Note }>()
  const rows = project.notes.filter((note) => (!status || note.status === status) &&
    matchesText(query, note.title, note.text, ...note.links.map((link) => nameOf(project, link.kind, link.id))))
  return <ResearchPage title="Forschungsnotizen" addLabel="Notiz anlegen" add={() => setDialog({ type: 'edit' })} query={query} search={search}
    filter={{ label: 'Forschungsstatus filtern', values: noteStatuses, value: status, change }}
    empty={rows.length ? undefined : 'Keine passenden Forschungsnotizen.'}>
    {rows.map((note) => <article className="panel stack" id={note.id} key={note.id}>
      <div className="section-head research-heading"><h2>{note.title}</h2><div className="actions">
        <Button variant="outline" onClick={() => setDialog({ type: 'edit', record: note })}>Notiz bearbeiten</Button>
        <Button variant="outline" onClick={() => setDialog({ type: 'delete', record: note })}>Notiz löschen</Button>
      </div></div>
      <small className="muted">{[note.status && noteStatuses[note.status], note.createdAt && 'Erstellt ' + noteDate(note.createdAt),
        note.updatedAt ? 'Geändert ' + noteDate(note.updatedAt) : note.legacyDate].filter(Boolean).join(' · ')}</small>
      <p className="research-text">{note.text}</p>
      {!!note.links.length && <ul className="research-references">{note.links.map(({ kind, id }) => {
        const name = nameOf(project, kind, id)
        return <li key={kind + ':' + id}>{kind === 'person' ? <Link to="/personen/$id" params={{ id }}>{name}</Link>
          : kind === 'family' ? <Link to="/familien/$id" params={{ id }}>{name}</Link>
          : kind === 'source' ? <Link to="/quellen/$id" params={{ id }}>{name}</Link>
          : <Link to="/ereignisse" hash={id}>{name}</Link>}</li>
      })}</ul>}
    </article>)}
    {dialog?.type === 'edit' && <NoteEditor record={dialog.record} close={() => setDialog(undefined)} />}
    {dialog?.type === 'delete' && dialog.record && <RemoveResearch title="Notiz löschen" message="Die Forschungsnotiz wird gelöscht. Verknüpfte Einträge bleiben erhalten."
      write={() => commands.deleteNote(project.id, dialog.record!.id)} close={() => setDialog(undefined)} />}
  </ResearchPage>
}
