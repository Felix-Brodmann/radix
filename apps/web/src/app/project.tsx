import { createContext, useContext, useEffect, useState, type ReactNode } from 'react'
import { useQuery } from '@tanstack/react-query'
import { treesQuery, workspaceQuery } from '@/api/queries'
import type { Project, TreeSummary } from '@/api/types'
import { ApiError } from '@/api/client'
import { demoMode } from '@/api/runtime'
import { Button } from '@/components/ui/button'
import { NoProjects, ResetDemoDialog } from '@/components/genealogy/project-manager'
import { ReadState } from '@/components/genealogy/read-state'

export type Filters = { query: string; place: string; status: string; sort: string }
export const defaults = { query: '', place: '', status: '', sort: 'name' }

type Workspace = {
  project: Project
  projects: TreeSummary[]
  switchTo: (id: string) => void
  filters: Filters
  setFilters: (filters: Filters) => void
  theme: string
  setTheme: (theme: string) => void
  pinned: string[]
  togglePin: (id: string) => void
}

const Context = createContext<Workspace | null>(null)

export function useProject() {
  const value = useContext(Context)
  if (!value) throw new Error('Das Familienprojekt fehlt.')
  return value
}

export function WorkspaceProvider({ children }: { children: ReactNode }) {
  const [active, setActive] = useState(() => sessionStorage.getItem('radix-project'))
  const [filters, setFilters] = useState(defaults)
  const [pins, setPins] = useState<Record<string, string[]>>({ ahrens: ['clara', 'emil', 'johann'], moeller: ['rosa'] })
  const [theme, setTheme] = useState(() => localStorage.getItem('radix-theme') ?? 'system')
  const [recovery, setRecovery] = useState(false)
  useEffect(() => {
    const media = window.matchMedia('(prefers-color-scheme: dark)')
    function apply() {
      document.documentElement.classList.toggle('dark', theme === 'dark' || theme === 'system' && media.matches)
    }
    apply()
    media.addEventListener('change', apply)
    return () => media.removeEventListener('change', apply)
  }, [theme])

  function changeTheme(value: string) {
    localStorage.setItem('radix-theme', value)
    setTheme(value)
  }
  const trees = useQuery(treesQuery)
  const legacyTrees = Array.isArray(trees.data) ? trees.data : undefined
  const treeId = legacyTrees?.find(({ id }) => id === active)?.id ?? legacyTrees?.[0]?.id
  const workspace = useQuery(workspaceQuery(treeId))

  function switchTo(id: string) {
    setFilters(defaults)
    setActive(id)
    sessionStorage.setItem('radix-project', id)
  }

  const error = trees.error ?? workspace.error
  if (demoMode && error instanceof ApiError && error.body?.code === 'invalid_mock_snapshot') {
    return (
      <main className="page reading stack">
        <h1>Demodaten können nicht geladen werden</h1>
        <p role="alert">Der lokale Demodatenstand ist beschädigt oder unvollständig. Er bleibt bis zu deiner Bestätigung erhalten.</p>
        <div className="actions">
          <Button variant="outline" onClick={() => void (trees.error ? trees.refetch() : workspace.refetch())}>Erneut versuchen</Button>
          <Button variant="destructive" onClick={() => setRecovery(true)}>Demodaten zurücksetzen</Button>
        </div>
        {recovery && <ResetDemoDialog recovery close={() => setRecovery(false)} />}
      </main>
    )
  }

  if (trees.data && !legacyTrees) {
    return (
      <main className="page reading stack">
        <h1>Familienprojekte</h1>
        <p role="status">Die Projekt-API ist verfügbar. Die Oberfläche verwendet noch den Prototyp-Vertrag.</p>
      </main>
    )
  }
  if (!legacyTrees) {
    let failure = 'Familienprojekte konnten nicht geladen werden.'
    if (!demoMode && error instanceof ApiError) {
      if (error.status === 401) failure = 'Die lokale Sitzung fehlt. Öffne den aktuellen Einmal-Link aus dem Radix-Launcher.'
      if (error.status === 503 && String(error.body?.code) === 'temporarily_unavailable') {
        failure = 'Familienprojekte sind in dieser Backend-Etappe noch nicht verfügbar.'
      }
    }
    return <ReadState loading="Familienprojekte werden geladen …" failure={failure}
      retry={trees.isError ? () => void trees.refetch() : undefined} />
  }
  if (!treeId) return <NoProjects select={switchTo} />
  if (!workspace.data) {
    return <ReadState loading="Familienprojekt wird geladen …" failure="Das Familienprojekt konnte nicht geladen werden."
      retry={workspace.isError ? () => void workspace.refetch() : undefined} />
  }

  const project = workspace.data

  function togglePin(id: string) {
    setPins((current) => {
      const existing = current[project.id] ?? []
      return { ...current, [project.id]: existing.includes(id) ? existing.filter((key) => key !== id) : [...existing, id] }
    })
  }

  const pinned = (pins[project.id] ?? []).filter((id) => project.people.some((person) => person.id === id))
  return (
    <Context.Provider value={{
      project, projects: legacyTrees, switchTo, filters, setFilters, theme, setTheme: changeTheme, pinned, togglePin,
    }}>
      {children}
    </Context.Provider>
  )
}
