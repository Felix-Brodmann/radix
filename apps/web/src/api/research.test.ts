import { setupServer } from 'msw/node'
import { afterAll, afterEach, beforeAll, expect, test } from 'vitest'
import { handlers } from '@/mocks/handlers'
import { commands } from './commands'
import { createQueryClient, workspaceQuery } from './queries'

const server = setupServer(...handlers)
beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
afterAll(() => server.close())
afterEach(() => localStorage.clear())

test('erhält unsichere Datumsangaben, wiederverwendbare Orte und unterschiedliche Aussagen', async () => {
  const withPlace = await commands.savePlace('ahrens', { name: 'Fiktives Falkenau', aliases: ['Falckenaw'], latitude: 52.3, longitude: 12.2 })
  const placeId = withPlace.places.at(-1)!.id
  const born = await commands.saveEvent('ahrens', { kind: 'birth', personId: 'clara', placeId, date: 'um Ostern 1887', precision: 'approximate' })
  const baptized = await commands.saveEvent('ahrens', { kind: 'baptism', personId: 'clara', placeId, date: 'Mai 1887' })
  const event = born.events.at(-1)!
  expect(event.date).toBe('um Ostern 1887')
  expect(baptized.events.filter((e) => e.placeId === placeId)).toHaveLength(2)
  const withSource = await commands.saveSource('ahrens', { title: 'Fiktives Kirchenbuch', kind: 'church' })
  const sourceId = withSource.sources.at(-1)!.id
  const c = { sourceId, reference: 'Bl. 2 Nr. 3', target: { kind: 'event' as const, id: event.id }, claim: 'Geburtsdatum' }
  await commands.saveCitation('ahrens', { ...c, status: 'preferred', value: 'Ostern 1887' })
  await commands.saveCitation('ahrens', { ...c, sourceId: 'schule', status: 'conflicting', value: 'Pfingsten 1888' })
  await expect(commands.saveCitation('ahrens', { ...c, status: 'preferred' })).rejects.toMatchObject({ status: 409 })
  await expect(commands.deleteSource('ahrens', sourceId)).rejects.toMatchObject({ status: 409 })
  await expect(commands.deleteEvent('ahrens', event.id)).rejects.toMatchObject({ status: 409 })
  await expect(commands.deletePlace('ahrens', placeId)).rejects.toMatchObject({ status: 409 })
  const read = await createQueryClient().fetchQuery(workspaceQuery('ahrens'))
  expect(read.citations.filter(({ target }) => target.id === event.id).map(({ value }) => value)).toEqual(['Ostern 1887', 'Pfingsten 1888'])
  expect(read.events.find(({ id }) => id === event.id)?.date).toBe('um Ostern 1887')
})

test('schützt Projektgrenzen und Beziehungen und bewahrt die Notiz-Erstellung', async () => {
  await expect(commands.saveEvent('ahrens', { kind: 'birth', personId: 'rosa' })).rejects.toMatchObject({ status: 400 })
  await expect(commands.savePlace('ahrens', { name: 'Fiktiver Ort', latitude: 93, longitude: 14 })).rejects.toMatchObject({ status: 400 })
  await expect(commands.saveSource('ahrens', { title: 'Testquelle', kind: 'website', url: 'javascript:alert(1)' })).rejects.toMatchObject({ status: 400 })
  const project = await createQueryClient().fetchQuery(workspaceQuery('ahrens'))
  const family = project.families.find((f) => f.parentages.some(({ kind }) => kind === 'adoptive'))!
  const target = { kind: 'relationship' as const, id: family.id, parent: 'otto', child: 'emil' }
  await expect(commands.saveCitation('ahrens', {
    sourceId: 'adoption', reference: 'Testvermerk', target: { ...target, child: 'rosa' }, claim: 'Adoption', status: 'alternative',
  })).rejects.toMatchObject({ status: 400 })
  await commands.saveCitation('ahrens', {
    sourceId: 'adoption', reference: 'Fiktiver Randvermerk', target, claim: 'Adoption', status: 'alternative',
  })
  await expect(commands.saveFamily('ahrens', { ...family, parentages: family.parentages.filter(({ kind }) => kind !== 'adoptive') }, family.id))
    .rejects.toMatchObject({ status: 409 })
  const input = { title: 'Fiktive Frage', text: 'Register vergleichen.', links: [{ kind: 'family' as const, id: family.id }] }
  const created = (await commands.saveNote('ahrens', { ...input, status: 'open' })).notes.at(-1)!
  await expect(commands.saveNote('moeller', input)).rejects.toMatchObject({ status: 400 })
  const closed = (await commands.saveNote('ahrens', { ...input, status: 'closed' }, created.id)).notes.at(-1)!
  expect(closed).toMatchObject({ status: 'closed', createdAt: created.createdAt, links: input.links })
  expect(closed.updatedAt).toBeDefined()
})

test('migriert vorhandene Einträge mit Originaltext, Verweisen und ohne erfundene Zeitstempel', async () => {
  localStorage.setItem('radix-demo-v2', JSON.stringify([{
    id: 'vorher', name: 'Fiktives Altprojekt', place: '', focus: 'p', families: [],
    people: [{ id: 'p', name: 'Fiktive Person', updated: 'Heute', place: 'Fiktiver Ort',
      events: [{ title: 'Taufe', date: 'um 1888', detail: 'Eintrag', source: 's' }] }],
    sources: [{ id: 's', person: 'p', title: 'Fiktives Register', date: '1888', reference: 'Blatt 4', excerpt: 'Originaltext' }],
    notes: [{ person: 'p', title: 'Fiktive Notiz', text: 'Offene Frage', date: 'Gestern' }],
  }]))
  const read = await createQueryClient().fetchQuery(workspaceQuery('vorher'))
  expect(read.events[0]).toMatchObject({ title: 'Taufe', date: 'um 1888', personId: 'p' })
  expect(read.citations[0]).toMatchObject({ sourceId: 's', transcription: 'Originaltext', target: { id: read.events[0].id } })
  expect(read.notes[0].createdAt).toBeUndefined()
  expect(read.notes[0].legacyDate).toBe('Gestern')
  expect(read.people[0].placeId).toBe(read.places[0].id)
  await commands.renameTree('vorher', 'Migriert')
  expect(localStorage.getItem('radix-demo-v3')).toContain('Migriert')
})

test('bearbeitet und löscht ungebundene Forschungsdatensätze', async () => {
  const tree = await commands.createTree('Fiktives Arbeitsprojekt')
  const person = (await commands.savePerson(tree.id, { name: 'Fiktive Person' })).people[0]
  const place = (await commands.savePlace(tree.id, { name: 'Fiktiver Ort' })).places[0]
  await commands.savePlace(tree.id, { ...place, name: 'Historischer Ortsname' }, place.id)
  const event = (await commands.saveEvent(tree.id, {
    kind: 'custom', title: 'Fiktives Ereignis', personId: person.id, placeId: place.id,
  })).events[0]
  const changed = await commands.saveEvent(tree.id, { ...event, date: 'vor 1820', precision: 'approximate' }, event.id)
  expect(changed.events[0].date).toBe('vor 1820')
  const source = (await commands.saveSource(tree.id, { title: 'Fiktive Chronik', kind: 'chronicle' })).sources[0]
  await commands.saveSource(tree.id, { ...source, signature: 'F-12' }, source.id)
  const citation = (await commands.saveCitation(tree.id, {
    sourceId: source.id, target: { kind: 'event', id: event.id }, claim: 'Datum', reference: 'Bl. 5', status: 'unassessed',
  })).citations[0]
  await commands.saveCitation(tree.id, { ...citation, status: 'alternative' }, citation.id)
  await commands.deleteCitation(tree.id, citation.id)
  await commands.deleteSource(tree.id, source.id)
  await commands.deleteEvent(tree.id, event.id)
  await commands.deletePlace(tree.id, place.id)
  const note = (await commands.saveNote(tree.id, { title: 'Frage', text: 'Vergleichen', links: [] })).notes[0]
  expect((await commands.deleteNote(tree.id, note.id))).toMatchObject({
    events: [], places: [], sources: [], citations: [], notes: [], people: [{ id: person.id }],
  })
})
