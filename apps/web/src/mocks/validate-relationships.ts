import type { Family } from '@/api/types'
import { Rejected } from './rejected'

export function validateRelationships(families: Family[]) {
  const couples = new Set<string>()
  const edges = new Set<string>()
  const successors = new Map<string, string[]>()
  const incoming = new Map<string, number>()
  for (const family of families) {
    if (family.adults.length === 2 && family.union !== 'parental') {
      const pair = JSON.stringify([...family.adults].sort())
      if (couples.has(pair)) throw new Rejected(409, 'Für diese Personen besteht bereits ein gemeinsamer Partnerschaftsverband.')
      couples.add(pair)
    }
    for (const { parent, child } of family.parentages) {
      const edge = JSON.stringify([parent, child])
      if (edges.has(edge)) throw new Rejected(409, 'Diese Eltern-Kind-Beziehung besteht bereits.')
      edges.add(edge)
      successors.set(parent, [...(successors.get(parent) ?? []), child])
      if (!incoming.has(parent)) incoming.set(parent, 0)
      incoming.set(child, (incoming.get(child) ?? 0) + 1)
    }
  }
  const queue = [...incoming].filter(([, count]) => count === 0).map(([id]) => id)
  for (let cursor = 0; cursor < queue.length; cursor++) {
    for (const child of successors.get(queue[cursor]) ?? []) {
      const count = (incoming.get(child) ?? 0) - 1
      incoming.set(child, count)
      if (count === 0) queue.push(child)
    }
  }
  if (queue.length < incoming.size) throw new Rejected(409, 'Diese Elternzuordnung würde einen Abstammungszyklus erzeugen.')
}
