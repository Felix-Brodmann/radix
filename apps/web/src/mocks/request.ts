import { HttpResponse } from 'msw'
import type { ErrorBody, Project } from '@/api/types'

import { Rejected } from './rejected'
import { InvalidSnapshot } from './snapshot'

export { Rejected }

export function respond<T extends Record<string, unknown> | object[]>(write: () => T, status = 200) {
  try {
    return HttpResponse.json(write(), { status })
  } catch (error) {
    if (error instanceof InvalidSnapshot) {
      return HttpResponse.json<ErrorBody>(
        { code: 'invalid_mock_snapshot', message: error.message }, { status: 500 },
      )
    }
    if (error instanceof Rejected) {
      const codes = { 400: 'invalid_request', 404: 'not_found', 409: 'conflict' } as const
      return HttpResponse.json<ErrorBody>(
        { code: codes[error.status], message: error.message }, { status: error.status },
      )
    }
    return HttpResponse.json<ErrorBody>(
      { code: 'internal_error', message: 'Die Demodaten konnten nicht gespeichert werden. Versuche es erneut.' },
      { status: 500 },
    )
  }
}

export async function body(request: Request): Promise<Record<string, unknown>> {
  const data: unknown = await request.json().catch(() => null)
  return data !== null && typeof data === 'object' && !Array.isArray(data)
    ? data as Record<string, unknown> : {}
}

export function field(value: unknown, label: string, required?: false): string | undefined
export function field(value: unknown, label: string, required: true): string
export function field(value: unknown, label: string, required = false) {
  if (value === undefined && !required) return undefined
  if (typeof value !== 'string' || value.trim().length > 100) {
    throw new Rejected(400, `${label}: Bitte höchstens 100 Zeichen eingeben.`)
  }
  if (required && !value.trim()) throw new Rejected(400, `${label} ist erforderlich.`)
  return value.trim() || undefined
}

export function tree(projects: Project[], id: string) {
  const project = projects.find((entry) => entry.id === id)
  if (!project) throw new Rejected(404, 'Das Familienprojekt wurde nicht gefunden.')
  return project
}
