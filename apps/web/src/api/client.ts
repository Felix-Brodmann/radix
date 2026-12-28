import createClient from 'openapi-fetch'
import type { paths } from './schema'
import type { ErrorBody } from './types'

export const apiPath = '/api/v1'
export const client = createClient<paths>({
  baseUrl: new URL(apiPath, window.location.origin).href,
  fetch: (request) => globalThis.fetch(request),
})

export class ApiError extends Error {
  constructor(public readonly status: number, public readonly body?: ErrorBody) {
    super(body?.message ?? 'Die API konnte die Anfrage nicht beantworten.')
    this.name = 'ApiError'
  }
}

export function readResponse<T>(result: {
  response: Response
  data?: T
  error?: ErrorBody
}): T {
  if (!result.response.ok || result.data === undefined) {
    throw new ApiError(result.response.status, result.error)
  }
  return result.data
}

