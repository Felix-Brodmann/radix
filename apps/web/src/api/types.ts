import type { components, operations } from './schema'

export type TreeSummary = components['schemas']['Tree']
export type Project = components['schemas']['Workspace']
export type Person = components['schemas']['Person']
export type Citation = components['schemas']['Citation']
export type Note = components['schemas']['Note']
export type GraphRow = components['schemas']['GraphRow']
export type GraphParameters = operations['getGraph']['parameters']['query']
export type ErrorBody = components['schemas']['ApiError']
