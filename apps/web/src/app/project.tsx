import { createContext, useContext, useState, type ReactNode } from 'react'
import { useQuery } from '@tanstack/react-query'
import { treesQuery, workspaceQuery } from '@/api/queries'
import type { Person, Project, TreeSummary } from '@/api/types'
import { ReadState } from '@/components/genealogy/read-state'

export type Filters = { query: string; place: string; status: string; sort: string }
export const defaults = { query: '', place: '', status: '', sort: 'name' }

type Workspace = {
  project: Project
  projects: TreeSummary[]
  drafts: Person[]
  switchTo: (id: string) => void
  filters: Filters
  setFilters: (filters: Filters) => void
  addPerson: (person: Person) => void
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
  // Keep the existing temporary person form separate from server data.
  const [draftsByProject, setDrafts] = useState<Record<string, Person[]>>({})
  const trees = useQuery(treesQuery)
  const treeId = trees.data?.find(({ id }) => id === active)?.id ?? trees.data?.[0]?.id
  const workspace = useQuery(workspaceQuery(treeId))

  if (!trees.data) {
    return <ReadState loading="Familienprojekte werden geladen …" failure="Familienprojekte konnten nicht geladen werden."
      retry={trees.isError ? () => void trees.refetch() : undefined} />
  }
  if (!treeId) return <p className="page">Keine Familienprojekte vorhanden.</p>
  if (!workspace.data) {
    return <ReadState loading="Familienprojekt wird geladen …" failure="Das Familienprojekt konnte nicht geladen werden."
      retry={workspace.isError ? () => void workspace.refetch() : undefined} />
  }

  const drafts = draftsByProject[treeId] ?? []
  const project = { ...workspace.data, people: [...drafts, ...workspace.data.people] }

  function switchTo(id: string) {
    setFilters(defaults)
    setActive(id)
    sessionStorage.setItem('radix-project', id)
  }

  function addPerson(person: Person) {
    setDrafts((current) => ({ ...current, [project.id]: [person, ...(current[project.id] ?? [])] }))
  }

  function togglePin(id: string) {
    setPins((current) => (current.includes(id) ? current.filter((key) => key !== id) : [...current, id]))
  }

  const pinned = pins.filter((id) => project.people.some((person) => person.id === id))
  return (
    <Context.Provider value={{
      project, projects: trees.data, drafts, switchTo, filters, setFilters, addPerson, pinned, togglePin,
    }}>
      {children}
    </Context.Provider>
  )
}
