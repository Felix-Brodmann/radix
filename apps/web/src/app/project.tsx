import { createContext, useContext, useState, type ReactNode } from 'react'
import { useQuery } from '@tanstack/react-query'
import { treesQuery, workspaceQuery } from '@/api/queries'
import type { Project, TreeSummary } from '@/api/types'
import { NoProjects } from '@/components/genealogy/project-manager'
import { ReadState } from '@/components/genealogy/read-state'

export type Filters = { query: string; place: string; status: string; sort: string }
export const defaults = { query: '', place: '', status: '', sort: 'name' }

type Workspace = {
  project: Project
  projects: TreeSummary[]
  switchTo: (id: string) => void
  filters: Filters
  setFilters: (filters: Filters) => void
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
  const [pins, setPins] = useState(['clara', 'emil', 'johann', 'rosa'])
  const trees = useQuery(treesQuery)
  const treeId = trees.data?.find(({ id }) => id === active)?.id ?? trees.data?.[0]?.id
  const workspace = useQuery(workspaceQuery(treeId))

  function switchTo(id: string) {
    setFilters(defaults)
    setActive(id)
    sessionStorage.setItem('radix-project', id)
  }

  if (!trees.data) {
    return <ReadState loading="Familienprojekte werden geladen …" failure="Familienprojekte konnten nicht geladen werden."
      retry={trees.isError ? () => void trees.refetch() : undefined} />
  }
  if (!treeId) return <NoProjects select={switchTo} />
  if (!workspace.data) {
    return <ReadState loading="Familienprojekt wird geladen …" failure="Das Familienprojekt konnte nicht geladen werden."
      retry={workspace.isError ? () => void workspace.refetch() : undefined} />
  }

  const project = workspace.data

  function togglePin(id: string) {
    setPins((current) => (current.includes(id) ? current.filter((key) => key !== id) : [...current, id]))
  }

  const pinned = pins.filter((id) => project.people.some((person) => person.id === id))
  return (
    <Context.Provider value={{
      project, projects: trees.data, switchTo, filters, setFilters, pinned, togglePin,
    }}>
      {children}
    </Context.Provider>
  )
}
