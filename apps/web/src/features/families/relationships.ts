import type { Family, Project } from '@/api/types'

export const unionLabels = {
  marriage: 'Ehe',
  partnership: 'Partnerschaft ohne Ehe',
  parental: 'Elternverband',
  unknown: 'Partnerschaftsstatus unbekannt',
}

export const parentageLabels = {
  biological: 'Biologisch',
  adoptive: 'Adoptiv',
  social: 'Sozial',
}

export function familyName(project: Project, family: Family) {
  if (family.title) return family.title
  const members = family.adults.length ? family.adults : family.children
  const names = members.map((id) => project.people.find((person) => person.id === id)?.name).filter(Boolean)
  return family.adults.length ? names.join(' & ') : 'Familie von ' + names.join(', ')
}

export function familiesFor(project: Project, id: string) {
  return project.families.filter(({ adults, children }) => adults.includes(id) || children.includes(id))
}

export function parentages(project: Project) {
  return project.families.flatMap((family) => family.parentages)
}

export function hasUnknownParent(project: Project, id: string) {
  return parentages(project).filter((link) => link.child === id && link.kind === 'biological').length < 2
}

export function relatives(project: Project, id: string) {
  const roles = new Map<string, Set<string>>()
  function role(person: string, label: string) {
    if (!roles.has(person)) roles.set(person, new Set())
    roles.get(person)?.add(label)
  }

  for (const family of familiesFor(project, id)) {
    if (family.adults.includes(id) && family.union !== 'parental') {
      for (const partner of family.adults) {
        if (partner !== id) role(partner, family.union === 'marriage' ? 'Ehe' : 'Partnerschaft')
      }
    }
  }
  const biological = new Map<string, Set<string>>()
  for (const { parent, child, kind } of parentages(project)) {
    if (kind === 'biological') {
      if (!biological.has(child)) biological.set(child, new Set())
      biological.get(child)?.add(parent)
    }
    if (id === child) role(parent, {
      biological: 'Elternteil · biologisch', adoptive: 'Adoptivelternteil', social: 'Sozialer Elternteil',
    }[kind])
    if (id === parent) role(child, {
      biological: 'Kind · biologisch', adoptive: 'Adoptivkind', social: 'Soziales Kind',
    }[kind])
  }
  const parents = biological.get(id)
  if (parents) {
    for (const [sibling, theirs] of biological) {
      if (id === sibling) continue
      const shared = [...theirs].filter((parent) => parents.has(parent)).length
      if (shared >= 2 && theirs.size === parents.size && shared === parents.size) role(sibling, 'Vollgeschwister')
      else if (shared && theirs.size >= 2 && parents.size >= 2 && shared < Math.max(theirs.size, parents.size)) role(sibling, 'Halbgeschwister')
      else if (shared) role(sibling, 'Geschwister · weiterer Elternteil ungeklärt')
    }
  }
  return [...roles].flatMap(([key, labels]) => {
    const person = project.people.find((entry) => entry.id === key)
    return person ? [{ person, role: [...labels].join(' · ') }] : []
  })
}
