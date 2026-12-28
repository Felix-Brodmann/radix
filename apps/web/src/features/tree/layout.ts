import type { GraphRow, GraphParameters, Project } from '@/api/types'
import { parentages } from '@/features/families/relationships'

export type Direction = GraphParameters['direction']

function groupedRanks(project: Project) {
  const links = parentages(project)
  const groups = new Map(project.people.map(({ id }) => [id, id]))

  function outgoing() {
    const next = new Map<string, Set<string>>()
    for (const { parent, child } of links) {
      const from = groups.get(parent)!
      if (!next.has(from)) next.set(from, new Set())
      next.get(from)?.add(groups.get(child)!)
    }
    return next
  }

  function reaches(next: Map<string, Set<string>>, from: string, target: string) {
    const queue = [from]
    const seen = new Set(queue)
    for (const current of queue) {
      if (current === target) return true
      for (const child of next.get(current) ?? []) {
        if (!seen.has(child)) {
          seen.add(child)
          queue.push(child)
        }
      }
    }
    return false
  }

  for (const { adults, union } of project.families) {
    if (adults.length !== 2 || union === 'parental') continue
    const a = groups.get(adults[0])!
    const b = groups.get(adults[1])!
    const next = outgoing()
    // Put partners on the same row only when this preserves the ancestry order.
    if (!reaches(next, a, b) && !reaches(next, b, a)) {
      for (const [id, group] of groups) if (group === b) groups.set(id, a)
    }
  }

  const next = outgoing()
  const incoming = new Map([...groups.values()].map((group) => [group, 0]))
  for (const targets of next.values()) {
    for (const target of targets) incoming.set(target, (incoming.get(target) ?? 0) + 1)
  }
  const queue = [...incoming].filter(([, count]) => count === 0).map(([id]) => id)
  const ranks = new Map(queue.map((id) => [id, 0]))
  for (const current of queue) {
    for (const target of next.get(current) ?? []) {
      ranks.set(target, Math.max(ranks.get(target) ?? 0, (ranks.get(current) ?? 0) + 1))
      const count = (incoming.get(target) ?? 1) - 1
      incoming.set(target, count)
      if (!count) queue.push(target)
    }
  }
  return new Map([...groups].map(([id, group]) => [id, ranks.get(group) ?? 0]))
}

export function generations(project: Project) {
  const rank = groupedRanks(project)
  const rows = new Map<number, Set<string>>()
  const order = new Set([
    ...project.families.flatMap(({ adults }) => adults),
    ...project.families.flatMap(({ children }) => children),
    ...project.people.map(({ id }) => id),
  ])
  for (const id of order) {
    const level = rank.get(id) ?? 0
    if (!rows.has(level)) rows.set(level, new Set())
    rows.get(level)?.add(id)
  }
  return new Map([...rows].sort(([a], [b]) => a - b))
}

export function graphRows(project: Project, focus: string, direction: Direction, depth: number) {
  const links = parentages(project)
  const visible = new Set([focus])
  if (direction === 'family') {
    // Partners cost no generation. Moving across a parent-child edge costs one.
    let frontier = [focus]
    for (let distance = 0; distance <= depth; distance++) {
      for (const id of frontier) {
        for (const { adults, union } of project.families) {
          if (union !== 'parental' && adults.includes(id)) {
            for (const partner of adults) {
              if (!visible.has(partner)) {
                visible.add(partner)
                frontier.push(partner)
              }
            }
          }
        }
      }
      const next = new Set<string>()
      for (const { parent, child } of links) {
        if (frontier.includes(parent) && !visible.has(child)) next.add(child)
        if (frontier.includes(child) && !visible.has(parent)) next.add(parent)
      }
      if (distance < depth) next.forEach((id) => visible.add(id))
      frontier = [...next]
    }
  } else {
    let frontier = new Set([focus])
    for (let step = 0; step < depth; step++) {
      const next = new Set<string>()
      for (const { parent, child } of links) {
        if (direction === 'ancestors' && frontier.has(child)) next.add(parent)
        if (direction === 'descendants' && frontier.has(parent)) next.add(child)
      }
      next.forEach((id) => visible.add(id))
      frontier = next
    }
  }

  let paths = new Map([[focus, 1]])
  const totals = new Map<string, number>()
  for (let step = 0; step < depth; step++) {
    const next = new Map<string, number>()
    for (const { parent, child, kind } of links) {
      const count = kind === 'biological' ? paths.get(child) ?? 0 : 0
      if (count) next.set(parent, Math.min(2, (next.get(parent) ?? 0) + count))
    }
    for (const [id, count] of next) totals.set(id, Math.min(2, (totals.get(id) ?? 0) + count))
    paths = next
  }

  const rows: GraphRow[] = []
  for (const [generation, ids] of generations(project)) {
    const people = [...ids].filter((id) => visible.has(id))
    if (people.length) {
      const sharedAncestors = people.filter((id) => (totals.get(id) ?? 0) > 1)
      rows.push(sharedAncestors.length ? { generation, people, sharedAncestors } : { generation, people })
    }
  }
  return rows
}

export function treeLayout(rows: GraphRow[], compact: boolean) {
  const positions = new Map<string, { x: number; y: number }>()
  const origin = rows[0]?.generation ?? 0
  for (const { generation, people } of rows) {
    people.forEach((id, index) => {
      positions.set(id, {
        x: (index - (people.length - 1) / 2) * (compact ? 134 : 276),
        y: (generation - origin) * (compact ? 218 : 178),
      })
    })
  }
  return positions
}
