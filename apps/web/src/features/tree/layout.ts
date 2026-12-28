import type { Project } from '@/mocks/projects'

export type Direction = 'Familie' | 'Vorfahren' | 'Nachfahren'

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

export function treeLayout(
  project: Project,
  focus: string,
  direction: Direction,
  depth: number,
  compact = false,
) {
  const rows = generations(project)
  const visible = new Set([focus])
  const links = [
    ...project.families.flatMap(({ partners, child }) => partners.map((parent) => ({ parent, child }))),
    ...project.adoptions,
  ]
  if (direction === 'Familie') {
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
        if (direction === 'Vorfahren' && current.has(child)) visible.add(parent)
        if (direction === 'Nachfahren' && current.has(parent)) visible.add(child)
      }
    }
  }

  const positions = new Map<string, { x: number; y: number }>()
  for (const [row, ids] of rows) {
    const members = [...ids].filter((id) => visible.has(id))
    members.forEach((id, index) => {
      positions.set(id, {
        x: (index - (members.length - 1) / 2) * (compact ? 128 : 292),
        y: row * (compact ? 182 : 172),
      })
    })
  }
  if (!positions.has(focus)) positions.set(focus, { x: 0, y: 0 })
  return positions
}
