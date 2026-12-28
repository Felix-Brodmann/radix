import { Link } from '@tanstack/react-router'
import { ArrowRight, BookOpen, HeartHandshake, Layers3, MapPin, Network, UsersRound } from 'lucide-react'
import { useProject } from '@/app/project'
import { PersonRow } from '@/components/genealogy/person'
import { AddPerson } from '@/components/genealogy/person-editor'
import { Button } from '@/components/ui/button'
import { NoteRow } from './archive'
import { generations } from '@/features/tree/layout'

export function HomePage() {
  const { project } = useProject()
  const generationCount = generations(project).size
  const stats = [
    { label: project.people.length === 1 ? 'Person' : 'Personen', value: project.people.length, icon: UsersRound, to: '/personen' },
    { label: 'Familien', value: project.families.length, icon: HeartHandshake, to: '/familien' },
    { label: generationCount === 1 ? 'Generation' : 'Generationen', value: generationCount, icon: Layers3, to: '/stammbaum' },
    { label: project.sources.length === 1 ? 'Quelle' : 'Quellen', value: project.sources.length, icon: BookOpen, to: '/quellen' },
  ] as const
  return (
    <div className="page overview">
      <section className="project-title">
        {project.id === 'ahrens' && (
          <img src="/demo/lindenwerder.jpg" alt="Fiktive Ansicht von Lindenwerder" />
        )}
        <div>
          <h1>{project.name}</h1>
          {project.place && <p><MapPin size={16} />{project.place}</p>}
          <div className="actions">
            <AddPerson />
            <Button asChild variant="outline">
              <Link to="/stammbaum">
                <Network />
                Stammbaum öffnen
              </Link>
            </Button>
          </div>
        </div>
      </section>
      <section className="stats" aria-label="Projektstatistik">
        {stats.map(({ label, value, icon: Icon, to }) => (
          <Link key={to} to={to}>
            <span className="stat-icon">
              <Icon />
            </span>
            <span>
              <b>{value}</b> {label}
            </span>
          </Link>
        ))}
      </section>
      {!project.people.length ? (
        <section className="panel">
          <h2>Die erste Person erfassen</h2>
          <p className="muted">Beginne mit einem Namen. Lebensdaten kannst du später ergänzen.</p>
        </section>
      ) : <div className="columns">
        <section className="panel">
          <div className="section-head">
            <h2>Zuletzt bearbeitet</h2>
            <Link to="/personen">
              Alle Personen <ArrowRight />
            </Link>
          </div>
          {project.people.slice(0, 5).map((p) => (
            <PersonRow key={p.id} person={p} meta={p.updated} />
          ))}
        </section>
        <section className="panel">
          <div className="section-head">
            <h2>Forschungsnotizen</h2>
            <Link to="/notizen">
              Alle <ArrowRight />
            </Link>
          </div>
          {project.notes.map((note) => (
            <NoteRow note={note} key={note.id} />
          ))}
        </section>
      </div>}
    </div>
  )
}
