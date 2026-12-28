import { useState } from 'react'
import { Link, useLocation } from '@tanstack/react-router'
import { BookOpen, ChevronRight, FileText, NotebookPen } from 'lucide-react'
import { useProject } from '@/app/project'
import { Modal } from '@/components/ui/dialog'
import { PersonRow } from '@/components/genealogy/person'
import type { Citation, Note } from '@/mocks/projects'

export function SourceRow({ source, onNavigate }: { source: Citation; onNavigate?: () => void }) {
  const [open, setOpen] = useState(false)
  const { project } = useProject()
  const person = project.people.find((p) => p.id === source.person)!
  return (
    <>
      <button className="person-row" onClick={() => setOpen(true)}>
        <FileText className="text-primary" />
        <span className="grow">
          <strong>{source.title}</strong>
          <small>
            {source.date} · {source.reference}
          </small>
        </span>
        <ChevronRight size={16} />
      </button>
      {open && (
        <Modal title={source.title} close={() => setOpen(false)}>
          <p className="muted">
            {source.date} · {source.reference}
          </p>
          <blockquote>{source.excerpt}</blockquote>
          <small>Synthetischer Auszug aus dem Demoprojekt</small>
          <PersonRow
            person={person}
            close={() => {
              setOpen(false)
              onNavigate?.()
            }}
          />
        </Modal>
      )}
    </>
  )
}

export function NoteRow({ note }: { note: Note }) {
  const { project } = useProject()
  const person = project.people.find((p) => p.id === note.person)!
  return (
    <Link className="note" to="/personen/$id" params={{ id: person.id }}>
      <NotebookPen size={18} />
      <span>
        <strong>{note.title}</strong>
        <small>
          {person.name} · {note.date}
        </small>
        <span className="note-body">{note.text}</span>
      </span>
    </Link>
  )
}

export function Archive() {
  const { project } = useProject()
  const sources = useLocation({ select: (location) => location.pathname === '/quellen' })
  return (
    <div className="page">
      <h1>{sources ? 'Quellen' : 'Forschungsnotizen'}</h1>
      <section className="panel reading">
        {sources
          ? project.sources.map((s) => <SourceRow key={s.id} source={s} />)
          : project.notes.map((n) => <NoteRow key={n.title} note={n} />)}
        {sources && !project.sources.length && (
          <p className="empty">
            <BookOpen /> Für dieses Projekt sind noch keine Quellen erfasst.
          </p>
        )}
      </section>
    </div>
  )
}

export function Families() {
  const { project } = useProject()
  return (
    <div className="page">
      <h1>Familien</h1>
      <div className="columns">
        {project.families.map(({ partners, child }) => (
          <section key={child} className="panel">
            <h2>{partners.map((id) => project.people.find((p) => p.id === id)!.name).join(' & ')}</h2>
            {[...partners, child].map((id) => (
              <PersonRow
                key={id}
                person={project.people.find((p) => p.id === id)!}
                meta={child === id ? 'Kind' : 'Elternteil'}
              />
            ))}
            {project.adoptions
              .filter((a) => partners.includes(a.parent))
              .map((a) => (
                <PersonRow
                  key={a.child}
                  person={project.people.find((p) => p.id === a.child)!}
                  meta={'Adoptiert von ' + project.people.find((p) => p.id === a.parent)!.name}
                />
              ))}
          </section>
        ))}
      </div>
    </div>
  )
}
