import { useEffect, useState } from 'react'
import { Link, Outlet, useLocation, useNavigate } from '@tanstack/react-router'
import {
  BookOpen,
  CalendarDays,
  ChevronRight,
  MapPin,
  ChevronsUpDown,
  FolderOpen,
  GitFork,
  House,
  LayoutDashboard,
  Menu,
  Monitor,
  Moon,
  Network,
  NotebookPen,
  PanelLeft,
  Search,
  Settings2,
  Star,
  Sun,
  UsersRound,
} from 'lucide-react'
import { demoMode, ProjectManager, ResetDemoDialog } from '@/components/genealogy/project-manager'
import { useProject } from './project'
import { matches } from '@/features/people/presentation'
import { Button } from '@/components/ui/button'
import { Modal } from '@/components/ui/dialog'
import { Avatar, PersonRow } from '@/components/genealogy/person'
import { FamilyLink, matchesFamily } from '@/routes/families'
import { SourceRow } from '@/routes/archive'

const navigation = [
  { path: '/', name: 'Übersicht', icon: LayoutDashboard },
  { path: '/stammbaum', name: 'Stammbaum', icon: Network },
  { path: '/personen', name: 'Personen', icon: UsersRound },
  { path: '/familien', name: 'Familien', icon: House },
  { path: '/ereignisse', name: 'Ereignisse', icon: CalendarDays },
  { path: '/orte', name: 'Orte', icon: MapPin },
  { path: '/quellen', name: 'Quellen', icon: BookOpen },
  { path: '/notizen', name: 'Forschungsnotizen', icon: NotebookPen },
] as const

const themes = [
  { value: 'light', name: 'Hell', icon: Sun },
  { value: 'dark', name: 'Dunkel', icon: Moon },
  { value: 'system', name: 'System', icon: Monitor },
]
type DialogName = 'navigation' | 'search' | 'projects' | 'settings' | 'reset'

function SearchDialog({ close }: { close: () => void }) {
  const { project } = useProject()
  const [query, setQuery] = useState('')
  const people = project.people.filter((p) => matches(p, query, project))
  const families = query.trim() ? project.families.filter((family) => matchesFamily(project, family, query)) : []
  const sources = project.sources.filter((source) =>
    [source.title, source.archive, source.signature, source.description]
      .join(' ')
      .toLowerCase()
      .includes(query.trim().toLowerCase()),
  )
  return (
    <Modal title="Projekt durchsuchen" close={close}>
      <div className="search-field">
        <Search />
        <input
          aria-label="Suchbegriff"
          placeholder="Namen, Orte, Quellen …"
          value={query}
          onChange={(event) => setQuery(event.target.value)}
        />
      </div>
      <div className="results">
        {!!people.length && (
          <section aria-label="Personen">
            <h3>Personen</h3>
            {people.map((p) => <PersonRow key={p.id} person={p} close={close} />)}
          </section>
        )}
        {!!families.length && (
          <section aria-label="Familien">
            <h3>Familien</h3>
            {families.map((family) => <FamilyLink project={project} family={family} close={close} key={family.id} />)}
          </section>
        )}
        {!!sources.length && (
          <section aria-label="Quellen">
            <h3>Quellen</h3>
            {sources.map((s) => <SourceRow key={s.id} source={s} onNavigate={close} />)}
          </section>
        )}
        {!people.length && !sources.length && !families.length && <p role="status">Keine Treffer in diesem Projekt.</p>}
      </div>
    </Modal>
  )
}

export function AppShell() {
  const { project, projects, switchTo, pinned } = useProject()
  const path = useLocation({ select: (location) => location.pathname })
  const navigate = useNavigate()
  const [dialog, setDialog] = useState<DialogName>()
  const [collapsed, setCollapsed] = useState(false)
  const [theme, setTheme] = useState(() => localStorage.getItem('radix-theme') ?? 'system')
  const current = navigation.find((item) => path === item.path || path.startsWith(item.path + '/'))
  const person = project.people.find((p) => path === '/personen/' + p.id)
  const close = () => setDialog(undefined)
  useEffect(() => {
    const media = window.matchMedia('(prefers-color-scheme: dark)')
    function apply() {
      document.documentElement.classList.toggle(
        'dark',
        theme === 'dark' || (theme === 'system' && media.matches),
      )
    }
    apply()
    localStorage.setItem('radix-theme', theme)
    media.addEventListener('change', apply)
    return () => media.removeEventListener('change', apply)
  }, [theme])
  useEffect(() => {
    function shortcut(event: KeyboardEvent) {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
        event.preventDefault()
        if (!document.querySelector('[role="dialog"]')) setDialog('search')
      }
    }
    document.addEventListener('keydown', shortcut)
    return () => document.removeEventListener('keydown', shortcut)
  }, [])
  useEffect(() => {
    document.title = (person?.name ?? current?.name ?? 'Seite nicht gefunden') + ' · Radix'
  }, [current, person])

  function sidebar(compact: boolean) {
    return (
      <aside className={compact ? 'rail compact' : 'rail'}>
        <Link to="/" className="brand" aria-label="Radix Startseite" onClick={close}>
          <img src="/radix.svg" alt="" width="36" height="36" />
          <span>Radix</span>
        </Link>
        <button
          className="project-picker"
          onClick={() => setDialog('projects')}
          aria-label={'Projekt wechseln, ' + project.name}
        >
          <FolderOpen />
          <strong>{project.name}</strong>
          <ChevronsUpDown />
        </button>
        <nav aria-label="Hauptnavigation">
          {navigation.map(({ path: to, name, icon: Icon }) => (
            <Link
              key={to}
              to={to}
              title={compact ? name : undefined}
              aria-label={name}
              activeOptions={{ exact: to === '/' }}
              onClick={close}
              className="nav-item"
            >
              <Icon />
              <span>{name}</span>
            </Link>
          ))}
        </nav>
        {pinned.length > 0 && (
          <section className="pinned">
            <h2>
              <Star size={15} /> <span>Favoriten</span>
            </h2>
            {pinned.map((id) => {
              const p = project.people.find((entry) => entry.id === id)!
              return (
                <Link
                  key={id}
                  className="nav-item"
                  to="/personen/$id"
                  params={{ id }}
                  onClick={close}
                  aria-label={p.name}
                  title={compact ? p.name : undefined}
                >
                  <Avatar person={p} size={26} />
                  <span>{p.name}</span>
                </Link>
              )
            })}
          </section>
        )}
        <div className="rail-foot">
          <button className="nav-item" aria-label="Einstellungen" onClick={() => setDialog('settings')}>
            <Settings2 />
            <span>Einstellungen</span>
          </button>
          {demoMode && <button
            className="demo"
            onClick={() => setDialog('settings')}
          >
            <GitFork />
            <span>Simulierter Betrieb</span>
          </button>}
        </div>
      </aside>
    )
  }

  return (
    <div className="workspace">
      <a className="skip" href="#inhalt">
        Zum Inhalt
      </a>
      <div className="desktop-rail">{sidebar(collapsed)}</div>
      <div className="workspace-body">
        <header className="topbar">
          <button
            className="icon-btn desktop-toggle"
            onClick={() => setCollapsed(!collapsed)}
            aria-label={collapsed ? 'Sidebar ausklappen' : 'Sidebar einklappen'}
          >
            <PanelLeft />
          </button>
          <button
            className="icon-btn mobile-toggle"
            aria-label="Navigation öffnen"
            onClick={() => setDialog('navigation')}
          >
            <Menu />
          </button>
          <div className="crumbs">
            {person ? (
              <>
                <Link to="/personen">Personen</Link>
                <ChevronRight size={14} />
                <strong>{person.name}</strong>
              </>
            ) : (
              <strong>{current?.name ?? 'Radix'}</strong>
            )}
          </div>
          <button
            className="global-search"
            onClick={() => setDialog('search')}
            aria-keyshortcuts="Meta+k Control+k"
          >
            <Search />
            <span>Projekt durchsuchen</span>
            <kbd aria-hidden="true">{/Mac|iPhone|iPad/.test(navigator.platform) ? '⌘ K' : 'Strg K'}</kbd>
          </button>
          <button
            className="icon-btn"
            aria-label="Darstellung ändern"
            onClick={() => setDialog('settings')}
          >
            <Sun className="dark:hidden" />
            <Moon className="hidden dark:block" />
          </button>
        </header>
        <main id="inhalt" tabIndex={-1}>
          <Outlet />
        </main>
      </div>
      {dialog === 'navigation' && (
        <Modal title="Navigation" drawer close={close}>
          {sidebar(false)}
        </Modal>
      )}
      {dialog === 'search' && <SearchDialog close={close} />}
      {dialog === 'projects' && (
        <ProjectManager projects={projects} active={project.id} close={close} select={(id) => {
          switchTo(id)
          close()
          void navigate({ to: '/' })
        }} />
      )}
      {dialog === 'reset' && <ResetDemoDialog close={() => setDialog('settings')} />}
      {dialog === 'settings' && (
        <Modal title="Einstellungen" close={close}>
          <h3>Darstellung</h3>
          <div className="segments">
            {themes.map(({ value, name, icon: Icon }) => (
              <button key={value} aria-pressed={theme === value} onClick={() => setTheme(value)}>
                <Icon />
                {name}
              </button>
            ))}
          </div>
          <h3>Über Radix</h3>
          {demoMode && <>
            <p className="muted">
              Simulierter Betrieb. Änderungen bleiben in diesem Browser gespeichert. Verwende ausschließlich fiktive Daten.
            </p>
            <Button variant="outline" onClick={() => setDialog('reset')}>Demodaten zurücksetzen</Button>
          </>}
        </Modal>
      )}
    </div>
  )
}
