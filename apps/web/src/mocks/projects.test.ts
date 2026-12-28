import { test, expect } from 'vitest'
import { matches, relatives, sourcesFor, years } from '@/features/people/presentation'
import { mockStore } from './store'
import { generations, graphRows, treeLayout } from '@/features/tree/layout'

const [project, other] = mockStore.listTrees().map(({ id }) => mockStore.workspace(id)!)
const emil = project.people.find((p) => p.id === 'emil')!

test('beide Namensformen führen zu derselben Clara', () => {
  for (const name of ['clara heller', 'Clara Ahrens']) {
    expect(project.people.filter((p) => matches(p, name)).map((p) => p.id)).toEqual(['clara'])
  }
})

test('Familien und Belege unterscheiden biologische Eltern, Adoption und Halbgeschwister', () => {
  const family = relatives(project, 'emil')
  expect(family.filter((r) => r.role === 'Elternteil · biologisch')).toHaveLength(2)
  expect(family.find((r) => r.person.id === 'otto')?.role).toBe('Adoptivelternteil')
  expect(family.find((r) => r.person.id === 'ida')?.role).toBe('Halbgeschwister')
  expect(sourcesFor(project, emil).map((s) => s.id)).toEqual(['geburt', 'schule', 'adoption'])
  expect(years(project.people.find((p) => p.id === 'otto')!)).toBe('? – 1954')
})

test('Generationen und Fokus bleiben auf das Projekt beschränkt', () => {
  expect(generations(project).size).toBe(3)
  expect(generations(other).size).toBe(2)
  expect(treeLayout(graphRows(project, 'emil', 'ancestors', 1), false).size).toBe(4)
  expect(treeLayout(graphRows(project, 'emil', 'ancestors', 2), false).size).toBe(6)
  expect(treeLayout(graphRows(project, 'clara', 'descendants', 2), false).size).toBe(3)
  expect(treeLayout(graphRows(other, 'rosa', 'family', 2), false).has('emil')).toBe(false)
})
