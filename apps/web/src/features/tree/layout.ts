import type { GraphRow, GraphParameters, Project } from '@/api/types'

export type Direction = GraphParameters['direction']

// Keep adjacent partners together in the order of the demo families.
export function generations(project: Project) {
  const rows = new Map<number, Set<string>>()
  const rank = new Map<string, number>()
  for (const { partners, child } of project.families) {
    const level = Math.max(...partners.map((id) => rank.get(id) ?? 0))
    if (!rows.has(level)) rows.set(level, new Set())
    partners.forEach((id) => rows.get(level)!.add(id))
    rank.set(child, level + 1)
  }
  for (const [id, level] of rank) {
    if (!rows.has(level)) rows.set(level, new Set())
    rows.get(level)!.add(id)
  }
  return rows
}

export function graphRows(
  project: Project,
  focus: string,
  direction: Direction,
  depth: number,
) {
  const rows = generations(project)
  const visible = new Set([focus])
  const links = [
    ...project.families.flatMap(({ partners, child }) => partners.map((parent) => ({ parent, child }))),
    ...project.adoptions,
  ]
  if (direction === 'family') {
    const center = [...rows].find(([, ids]) => ids.has(focus))?.[0]
    if (center !== undefined) {
      for (const [row, ids] of rows) {
        if (Math.abs(row - center) <= depth) ids.forEach((id) => visible.add(id))
      }
    }
  } else {
    for (let step = 0; step < depth; step++) {
      const current = new Set(visible)
      for (const { parent, child } of links) {
        if (direction === 'ancestors' && current.has(child)) visible.add(parent)
        if (direction === 'descendants' && current.has(parent)) visible.add(child)
      }
    }
  }

  const result: GraphRow[] = []
  for (const [generation, ids] of rows) {
    const people = [...ids].filter((id) => visible.has(id))
    if (people.length) result.push({ generation, people })
  }
  return result.length ? result : [{ generation: 0, people: [focus] }]
}

export function treeLayout(rows: GraphRow[], compact: boolean) {
  const positions = new Map<string, { x: number; y: number }>()
  for (const { generation, people } of rows) {
    people.forEach((id, index) => {
      positions.set(id, {
        x: (index - (people.length - 1) / 2) * (compact ? 128 : 292),
        y: generation * (compact ? 182 : 172),
      })
    })
  }
  return positions
}
