import type { Parentage, Project } from '@/api/types'
import type { treeLayout } from './layout'

type Point = { x: number; y: number }
type Line = { id: string; path: string; kind: Parentage['kind'] | 'union'; heart?: Point }

export function diagramLines(project: Project, positions: ReturnType<typeof treeLayout>, compact: boolean) {
  const halfWidth = compact ? 53 : 110
  const halfHeight = compact ? 68 : 42
  const rowSpacing = compact ? 218 : 178
  const columnSpacing = compact ? 134 : 276
  const result: Line[] = []
  const lanes = new Map<number, number>()
  const upperLanes = new Map<number, number>()
  const outside = Math.max(0, ...[...positions.values()].map(({ x }) => x)) + halfWidth + 18

  for (const family of project.families) {
    const first = positions.get(family.adults[0])
    const second = positions.get(family.adults[1])
    const [left, right] = first && second && first.x > second.x ? [second, first] : [first, second]
    const adjacent = left && right && left.y === right.y && right.x - left.x <= columnSpacing + 1
    const union = left && right && family.union !== 'parental'
    const center = adjacent && left && right ? { x: (left.x + right.x) / 2, y: left.y } : undefined
    if (union && left && right) {
      const offset = (row: number) => 12 + 6 * ((upperLanes.get(row) ?? 0) % 4)
      const leftRail = left.y - halfHeight - offset(left.y)
      const rightRail = right.y - halfHeight - offset(right.y)
      // Occupy a separate port from descent lines at the top center of each card.
      const leftPort = left.x + 22 + 5 * ((upperLanes.get(left.y) ?? 0) % 3)
      const rightPort = right.x - 22 - 5 * ((upperLanes.get(right.y) ?? 0) % 3)
      const path = center
        ? `M ${left.x + halfWidth} ${left.y} H ${right.x - halfWidth}`
        : left.y === right.y
          ? `M ${leftPort} ${left.y - halfHeight} V ${leftRail} H ${rightPort} V ${right.y - halfHeight}`
          : `M ${leftPort} ${left.y - halfHeight} V ${leftRail} H ${outside} V ${rightRail} H ${rightPort} V ${right.y - halfHeight}`
      const heart = center ?? (left.y === right.y
        ? { x: (left.x + right.x) / 2, y: leftRail }
        : { x: outside, y: (leftRail + rightRail) / 2 })
      result.push({ id: family.id, path, kind: 'union', heart })
      if (!center) {
        upperLanes.set(left.y, (upperLanes.get(left.y) ?? 0) + 1)
        if (right.y !== left.y) upperLanes.set(right.y, (upperLanes.get(right.y) ?? 0) + 1)
      }
    }

    // Children of the same visible parent set share a rail and split in the row gap.
    const groups = new Map<string, { start: Point; kind: Parentage['kind']; children: Point[] }>()
    for (const child of family.children) {
      const end = positions.get(child)
      if (!end) continue
      const links = family.parentages.filter((link) => link.child === child && positions.has(link.parent))
      const samePair = center && union && links.length === 2 && links[0].kind === links[1].kind
      for (const { kind, parent } of samePair ? links.slice(0, 1) : links) {
        const node = positions.get(parent)!
        const start = samePair ? center : { x: node.x, y: node.y + halfHeight }
        const key = (samePair ? 'pair' : parent) + ':' + kind
        if (!groups.has(key)) groups.set(key, { start, kind, children: [] })
        groups.get(key)?.children.push(end)
      }
    }
    for (const [group, { start, kind, children }] of groups) {
      const sourceY = center === start ? start.y : start.y - halfHeight
      const lane = lanes.get(sourceY) ?? 0
      lanes.set(sourceY, lane + 1)
      const rail = sourceY + halfHeight + 10 + (lane % 7) * 6
      children.forEach((end, index) => {
        const approach = end.y - halfHeight
        const distant = end.y - sourceY > rowSpacing + 1
        const landingX = end.x + (kind === 'adoptive' ? 16 : kind === 'social' ? -16 : 0)
        const path = distant
          ? `M ${start.x} ${start.y} V ${rail} H ${outside + (lane % 4) * 5} V ${approach - 12} H ${landingX} V ${approach}`
          : `M ${start.x} ${start.y} V ${rail} H ${landingX} V ${approach}`
        result.push({ id: family.id + ':' + group + ':' + index, kind, path })
      })
    }
  }
  return result
}
