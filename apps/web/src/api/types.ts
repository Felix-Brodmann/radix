import type { components, operations } from './schema'

export type TreeSummary = components['schemas']['Tree']
export type Project = components['schemas']['Workspace']
export type Person = components['schemas']['Person']
export type Citation = components['schemas']['Citation']
export type Note = components['schemas']['Note']
export type GraphRow = components['schemas']['GraphRow']
export type GraphParameters = operations['getGraph']['parameters']['query']
export type ErrorBody = components['schemas']['ApiError']

export type PersonInput = components['schemas']['PersonInput']
export type TreeInput = components['schemas']['TreeInput']

export type Family = components['schemas']['Family']
export type FamilyInput = components['schemas']['FamilyInput']
export type Parentage = components['schemas']['Parentage']

export type Event = components['schemas']['Event']
export type EventInput = components['schemas']['EventInput']
export type Place = components['schemas']['Place']
export type PlaceInput = components['schemas']['PlaceInput']
export type Source = components['schemas']['Source']
export type SourceInput = components['schemas']['SourceInput']
export type CitationInput = components['schemas']['CitationInput']
export type NoteInput = components['schemas']['NoteInput']
export type EvidenceTarget = components['schemas']['EvidenceTarget']
export type NoteTarget = components['schemas']['NoteTarget']
