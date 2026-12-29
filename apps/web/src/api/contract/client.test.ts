// @vitest-environment node

import createClient from 'openapi-fetch'
import { describe, expect, it, vi } from 'vitest'
import type { components, paths } from './schema'

const treeId = '01939cc9-0800-7000-8000-000000000001'
const questionId = '01939cc9-0800-7000-8000-000000000009'
const operationId = '01939cc9-0800-7000-8000-00000000005b'
const baseUrl = 'http://radix.test/api/v1'
const condition = { 'If-Project-Revision': 11, 'Operation-Id': operationId }

describe('verbindlicher REST-Typvertrag mit openapi-fetch', () => {
  it('übergibt Filter, Cursor und Abbruchsignal an die projektbezogene Suche', async () => {
    const fetch = vi.fn(async (request: Request) => {
      const url = new URL(request.url)
      expect(url.pathname).toBe(`/api/v1/trees/${treeId}/persons`)
      expect(Object.fromEntries(url.searchParams)).toEqual({ q: 'ma', limit: '2', cursor: 'c2VpdGUy', sort: 'name' })
      expect(request.signal.aborted).toBe(false)
      return Response.json({ items: [], nextCursor: 'ZGllbmFjaHN0ZQ' }, { headers: { 'Project-Revision': '11' } })
    })
    const client = createClient<paths>({ baseUrl, fetch })
    const result = await client.GET('/trees/{treeId}/persons', {
      params: { path: { treeId }, query: { q: 'ma', limit: 2, cursor: 'c2VpdGUy', sort: 'name' } },
      signal: new AbortController().signal,
    })
    expect(result.data?.nextCursor).toBe('ZGllbmFjaHN0ZQ')
    expect(result.response.headers.get('Project-Revision')).toBe('11')
    expect(fetch).toHaveBeenCalledOnce()
  })

  it('überträgt explizites null und liest einen typisierten Revisionskonflikt', async () => {
    const body = {
      choices: [{ questionId, assertionId: null }], reason: 'Offene Forschung',
    } satisfies components['schemas']['PreferenceChange']
    const problem = {
      type: '/api/problems/revision_conflict', title: 'Der Projektstand hat sich geändert',
      status: 412, code: 'revision_conflict', currentRevision: 12,
    } satisfies components['schemas']['Problem']
    const fetch = vi.fn(async (request: Request) => {
      expect(request.headers.get('If-Project-Revision')).toBe('11')
      expect(request.headers.get('Operation-Id')).toBe(operationId)
      expect(await request.json()).toEqual(body)
      return Response.json(problem, { status: 412, headers: { 'Content-Type': 'application/problem+json' } })
    })
    const client = createClient<paths>({ baseUrl, fetch })
    const result = await client.POST('/trees/{treeId}/preferences', {
      params: { path: { treeId }, header: condition },
      body,
    })
    expect(result.error?.code).toBe('revision_conflict')
    expect(result.error?.currentRevision).toBe(12)
  })

  it('überträgt ein synthetisches Dokument als typisiertes Multipart-Formular', async () => {
    const file = new File(['Fiktiver Registereintrag'], 'register.txt', { type: 'text/plain' })
    const fetch = vi.fn(async (request: Request) => {
      expect(request.headers.get('Content-Type')).toMatch(/^multipart\/form-data; boundary=/)
      const upload = (await request.formData()).get('file')
      expect(upload).toBeInstanceOf(File)
      expect(await (upload as File).text()).toBe('Fiktiver Registereintrag')
      return Response.json({ revision: 12, auditId: operationId, created: [], affected: [], moreAffected: false }, {
        status: 201,
        headers: { 'Project-Revision': '12', Location: `/api/v1/trees/${treeId}/media/${operationId}` },
      })
    })
    const client = createClient<paths>({ baseUrl, fetch })
    const result = await client.POST('/trees/{treeId}/media', {
      params: { path: { treeId }, header: condition },
      body: { file },
      bodySerializer: (body) => {
        const form = new FormData()
        form.set('file', body.file)
        return form
      },
    })
    expect(result.data?.revision).toBe(12)
  })

  it('trennt redigierte Projektaktivität von Owner-Audit-Einträgen und kennt person_redirect sowie listPlaceHierarchies', async () => {
    const overview: components['schemas']['ProjectActivity'] = {
      id: operationId, action: 'preferences.change', createdAt: '2026-12-29T10:05:00.000Z', revision: 12,
      affected: [{ kind: 'person_redirect', id: treeId }],
    }
    const audit: components['schemas']['AuditEntry'] = {
      ...overview, actorUserId: treeId, reason: 'Primärregister bevorzugt',
    }
    expect(audit.actorUserId).toBe(treeId)
    const fetch = vi.fn(async (request: Request) => {
      const url = new URL(request.url)
      expect(url.pathname).toBe(`/api/v1/trees/${treeId}/places/${questionId}/hierarchies`)
      return Response.json({ items: [] }, { headers: { 'Project-Revision': '12', 'Cache-Control': 'no-store' } })
    })
    const client = createClient<paths>({ baseUrl, fetch })
    const result = await client.GET('/trees/{treeId}/places/{placeId}/hierarchies', {
      params: { path: { treeId, placeId: questionId } },
    })
    expect(result.data?.items).toEqual([])
  })
})
