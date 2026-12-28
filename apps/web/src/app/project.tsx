import { createContext, useContext, useState, type ReactNode } from 'react'
import { projects, type Person, type Project } from '@/mocks/projects'

export type Filters = { query: string; place: string; status: string; sort: string }
export const defaults = { query: '', place: '', status: '', sort: 'name' }

type Workspace = {
  project: Project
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
  const [all, setAll] = useState(projects)
  const [active, setActive] = useState(() => sessionStorage.getItem('radix-project'))
  const project = all.find((p) => p.id === active) ?? all[0]
  const [filters, setFilters] = useState(defaults)
  const [pins, setPins] = useState(['clara', 'emil', 'johann', 'rosa'])

  function switchTo(id: string) {
    setFilters(defaults)
    setActive(id)
    sessionStorage.setItem('radix-project', id)
  }

  function addPerson(person: Person) {
    setAll((current) =>
      current.map((p) => (p.id === project.id ? { ...p, people: [person, ...p.people] } : p)),
    )
  }

  function togglePin(id: string) {
    setPins((current) => (current.includes(id) ? current.filter((key) => key !== id) : [...current, id]))
  }

  const pinned = pins.filter((id) => project.people.some((person) => person.id === id))
  return (
    <Context.Provider value={{ project, switchTo, filters, setFilters, addPerson, pinned, togglePin }}>
      {children}
    </Context.Provider>
  )
}
