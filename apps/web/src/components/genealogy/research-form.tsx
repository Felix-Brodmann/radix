import { useState, type ReactNode } from 'react'
import { commands, useWorkspaceMutation } from '@/api/commands'
import type {
  Citation, CitationInput, Event, EventInput, EvidenceTarget, Note, NoteInput,
  Place, PlaceInput, Project, Source, SourceInput,
} from '@/api/types'
import { useProject } from '@/app/project'
import { familyName, parentageLabels } from '@/features/families/relationships'
import { confidenceLevels, eventKinds, evidenceStatuses, noteStatuses, precisions, sourceKinds } from '@/features/research/labels'
import { eventName } from '@/features/research/presentation'
import { Button } from '@/components/ui/button'
import { Modal } from '@/components/ui/dialog'
import { ConfirmChange, SaveError } from './manage-dialog'

type FormProps = { close: () => void }
type Option = [string, string]
const options = (values: Record<string, string>): Option[] => Object.entries(values)
const get = (form: FormData, key: string) => String(form.get(key) ?? '').trim() || undefined
const required = (form: FormData, key: string) => get(form, key) ?? ''
const people = (project: Project): Option[] => project.people.map(({ id, name }) => [id, name])
const families = (project: Project): Option[] => project.families.map((entry) => [entry.id, familyName(project, entry)])
const sources = (project: Project): Option[] => project.sources.map(({ id, title }) => [id, title])
const events = (project: Project): Option[] => project.events.map((event) => [
  event.id, [eventName(event), event.date, project.people.find((person) => person.id === event.personId)?.name,
    project.families.find((family) => family.id === event.familyId)?.title].filter(Boolean).join(' · '),
])

function Input({ name, label, value, required, placeholder, type = 'text' }: {
  name: string; label: string; value?: string | number; required?: boolean; placeholder?: string; type?: string
}) {
  return <label>{label}<input name={name} defaultValue={value} required={required}
    placeholder={placeholder} type={type} step={type === 'number' ? 'any' : undefined} maxLength={name === 'url' ? 2000 : 100} /></label>
}

function Text({ name, label, value, required }: {
  name: string; label: string; value?: string; required?: boolean
}) {
  return <label>{label}<textarea name={name} defaultValue={value} required={required} rows={3} maxLength={12000} /></label>
}

function Select({ name, label, values, value, empty, changed }: {
  name: string; label: string; values: Option[]; value?: string; empty?: string; changed?: (value: string) => void
}) {
  return <label>{label}<select name={name} aria-label={label} defaultValue={value ?? ''} required={!empty}
    onChange={(event) => changed?.(event.target.value)}>
    <option value="" disabled={!empty}>{empty ?? "Bitte auswählen"}</option>
    {values.map(([id, title]) => <option value={id} key={id}>{title}</option>)}
  </select></label>
}

function Form<T>({ close, title, children, write, parse }: FormProps & {
  title: string; children: ReactNode; write: (data: T) => Promise<Project>; parse: (form: FormData) => T
}) {
  const [dirty, setDirty] = useState(false)
  const save = useWorkspaceMutation(write)
  function cancel() {
    if (!save.isPending && (!dirty || window.confirm('Ungespeicherte Eingaben verwerfen?'))) close()
  }
  return <Modal title={title} wide close={cancel}>
    <form className="stack" onChange={() => { setDirty(true); save.reset() }} onSubmit={(event) => {
      event.preventDefault()
      save.mutate(parse(new FormData(event.currentTarget)), { onSuccess: close })
    }}>
      <fieldset className="stack research-fields" disabled={save.isPending}>{children}</fieldset>
      <SaveError error={save.error} />
      <div className="actions justify-end person-form-actions">
        <Button variant="outline" disabled={save.isPending} onClick={cancel}>Abbrechen</Button>
        <Button disabled={save.isPending} type="submit">{save.isPending ? 'Wird gespeichert …' : 'Speichern'}</Button>
      </div>
    </form>
  </Modal>
}

export function RemoveResearch({ close, title, message, write, saved }: FormProps & {
  title: string; message: string; write: () => Promise<Project>; saved?: () => void
}) {
  const remove = useWorkspaceMutation(write)
  return <ConfirmChange title={title} confirm="Löschen" busy={remove.isPending} error={remove.error} close={close}
    submit={() => { void remove.mutateAsync(undefined).then(() => { close(); saved?.() }).catch(() => undefined) }}>
    {message}
  </ConfirmChange>
}

export function EventEditor({ close, record, initial }: FormProps & { record?: Event; initial?: Partial<EventInput> }) {
  const { project } = useProject()
  const draft = record ?? initial
  const [kind, setKind] = useState(draft?.kind ?? 'birth')
  return <Form<EventInput> title={record ? 'Ereignis bearbeiten' : 'Ereignis anlegen'} close={close}
    write={(data) => commands.saveEvent(project.id, data, record?.id)}
    parse={(form) => ({
      kind: kind as EventInput['kind'], title: get(form, 'title'), date: get(form, 'date'),
      precision: get(form, 'precision') as EventInput['precision'], detail: get(form, 'detail'),
      personId: get(form, 'personId'), familyId: get(form, 'familyId'), placeId: get(form, 'placeId'),
    })}>
    <div className="form-grid">
      <Select name="kind" label="Ereignistyp" values={options(eventKinds)} value={kind} changed={(value) => setKind(value as EventInput['kind'])} />
      <Input name="title" label="Bezeichnung" value={draft?.title} required={kind === 'custom'} />
      <Input name="date" label="Historische Datumsangabe" value={draft?.date} placeholder="z. B. um Ostern 1850" />
      <Select name="precision" label="Datumsgenauigkeit" values={options(precisions)} value={draft?.precision} empty="Nicht eingeordnet" />
    </div>
    <p className="muted">Übernimm die Originalangabe. Lass das Feld leer, wenn das Datum unbekannt ist.</p>
    <div className="form-grid">
      <Select name="personId" label="Person" values={people(project)} value={draft?.personId} empty="Keine Person" />
      <Select name="familyId" label="Familienverband" values={families(project)} value={draft?.familyId} empty="Keine Familie" />
      <Select name="placeId" label="Ort" values={project.places.map(({ id, name, aliases }) => [id, [name, ...(aliases ?? [])].join(' · ')])}
        value={draft?.placeId} empty="Kein Ort" />
    </div>
    <Text name="detail" label="Beschreibung" value={draft?.detail} />
  </Form>
}

export function PlaceEditor({ record, close }: FormProps & { record?: Place }) {
  const { project } = useProject()
  return <Form<PlaceInput> title={record ? 'Ort bearbeiten' : 'Ort anlegen'} close={close}
    write={(data) => commands.savePlace(project.id, data, record?.id)}
    parse={(form) => ({
      name: required(form, 'name'), region: get(form, 'region'),
      aliases: required(form, 'aliases').split('\n').map((entry) => entry.trim()).filter(Boolean),
      latitude: get(form, 'latitude') === undefined ? undefined : Number(get(form, 'latitude')),
      longitude: get(form, 'longitude') === undefined ? undefined : Number(get(form, 'longitude')),
    })}>
    <Input name="name" label="Ortsname" value={record?.name} required />
    <Text name="aliases" label="Historische und alternative Namen (eine Angabe pro Zeile)" value={record?.aliases?.join('\n')} />
    <Input name="region" label="Geografische Zuordnung" value={record?.region} />
    <div className="form-grid">
      <Input name="latitude" label="Breitengrad" value={record?.latitude} type="number" />
      <Input name="longitude" label="Längengrad" value={record?.longitude} type="number" />
    </div>
  </Form>
}

export function SourceEditor({ record, close }: FormProps & { record?: Source }) {
  const { project } = useProject()
  const fields = [['author', 'Autor oder Herausgeber'], ['archive', 'Archiv'], ['signature', 'Signatur'], ['period', 'Zeitraum']] as const
  return <Form<SourceInput> title={record ? 'Quelle bearbeiten' : 'Quelle anlegen'} close={close}
    write={(data) => commands.saveSource(project.id, data, record?.id)}
    parse={(form) => ({
      title: required(form, 'title'), kind: required(form, 'kind') as SourceInput['kind'], url: get(form, 'url'),
      description: get(form, 'description'), ...Object.fromEntries(fields.map(([key]) => [key, get(form, key)])),
    })}>
    <Input name="title" label="Titel" value={record?.title} required />
    <div className="form-grid">
      <Select name="kind" label="Quellentyp" values={options(sourceKinds)} value={record?.kind ?? 'church'} />
      {fields.map(([name, label]) => <Input key={name} name={name} label={label} value={record?.[name]} />)}
      <Input name="url" label="URL" value={record?.url} type="url" />
    </div>
    <Text name="description" label="Beschreibung" value={record?.description} />
  </Form>
}

export function CitationEditor({ record, close, sourceId, target }: FormProps & { record?: Citation; sourceId?: string; target?: EvidenceTarget }) {
  const { project } = useProject()
  const initial = record?.target ?? target
  const [kind, setKind] = useState<EvidenceTarget['kind']>(initial?.kind ?? 'event')
  const relationships = project.families.flatMap((family) => family.parentages.map(({ parent, child, kind }) => ({
    key: JSON.stringify([family.id, parent, child]),
    label: project.people.find(({ id }) => id === parent)?.name + ' → ' + project.people.find(({ id }) => id === child)?.name
      + ' · ' + parentageLabels[kind] + ' · ' + familyName(project, family),
  })))
  const targets: Option[] = kind === 'relationship' ? relationships.map(({ key, label }) => [key, label])
    : kind === 'person' ? people(project) : events(project)
  function parse(form: FormData): CitationInput {
    const selected = required(form, 'target')
    const [id, parent, child] = kind === 'relationship' && selected ? JSON.parse(selected) as string[] : [selected]
    return {
      sourceId: required(form, 'sourceId'), reference: required(form, 'reference'), target: { kind, id, parent, child },
      claim: required(form, 'claim'), value: get(form, 'value'), status: required(form, 'status') as CitationInput['status'],
      confidence: get(form, 'confidence') as CitationInput['confidence'],
      note: get(form, 'note'), transcription: get(form, 'transcription'),
    }
  }
  return <Form<CitationInput> title={record ? 'Beleg bearbeiten' : 'Beleg erfassen'} close={close} parse={parse}
    write={(data) => commands.saveCitation(project.id, data, record?.id)}>
    <div className="form-grid">
      <Select name="sourceId" label="Zugehörige Quelle" values={sources(project)} value={record?.sourceId ?? sourceId} />
      <Input name="reference" label="Fundstelle" value={record?.reference} placeholder="z. B. Seite 12, Nr. 7" required />
      <Select name="targetKind" label="Bezugstyp" values={[['event', 'Ereignis'], ['person', 'Person'], ['relationship', 'Eltern-Kind-Beziehung']]}
        value={kind} changed={(value) => setKind(value as EvidenceTarget['kind'])} />
      <Select key={kind} name="target" label="Konkreter Bezug" values={targets} value={kind === initial?.kind
        ? kind === 'relationship' ? JSON.stringify([initial.id, initial.parent, initial.child]) : initial.id : undefined} />
      <Input name="claim" label="Aussage" value={record?.claim} placeholder="z. B. Geburtsdatum" required />
      <Input name="value" label="Überlieferte Angabe" value={record?.value} />
      <Select name="status" label="Einordnung" values={options(evidenceStatuses)} value={record?.status ?? 'unassessed'} />
      <Select name="confidence" label="Vertrauen" values={options(confidenceLevels)} value={record?.confidence} empty="Nicht bewertet" />
    </div>
    <p className="muted">Die Einordnung hält deine Bewertung fest. Bevorzugte und widersprechende Angaben bleiben nebeneinander erhalten.</p>
    <Text name="transcription" label="Transkription" value={record?.transcription} />
    <Text name="note" label="Forschungsnotiz zum Beleg" value={record?.note} />
  </Form>
}

export function NoteEditor({ record, close }: FormProps & { record?: Note }) {
  const { project } = useProject()
  const groups = [
    { kind: 'person', label: 'Personen', values: people(project) },
    { kind: 'family', label: 'Familien', values: families(project) },
    { kind: 'event', label: 'Ereignisse', values: events(project) },
    { kind: 'source', label: 'Quellen', values: sources(project) },
  ] as const
  return <Form<NoteInput> title={record ? 'Notiz bearbeiten' : 'Notiz anlegen'} close={close}
    write={(data) => commands.saveNote(project.id, data, record?.id)}
    parse={(form) => ({
      title: required(form, 'title'), text: required(form, 'text'), status: get(form, 'status') as NoteInput['status'],
      links: form.getAll('links').map((entry) => {
        const [kind, id] = JSON.parse(String(entry)) as [NoteInput['links'][number]['kind'], string]
        return { kind, id }
      }),
    })}>
    <Input name="title" label="Titel" value={record?.title} required />
    <Text name="text" label="Inhalt" value={record?.text} required />
    <Select name="status" label="Forschungsstatus" values={options(noteStatuses)} value={record?.status ?? 'open'} empty="Ohne Status" />
    <fieldset className="research-links">
      <legend>Verknüpfungen</legend>
      {groups.filter(({ values }) => values.length).map(({ kind, label, values }) => (
        <details key={kind} open={record?.links.some((link) => link.kind === kind)}>
          <summary>{label}</summary>
          {values.map(([id, name]) => <label key={id}>
            <input type="checkbox" name="links" value={JSON.stringify([kind, id])}
              defaultChecked={record?.links.some((link) => link.kind === kind && link.id === id)} />{name}
          </label>)}
        </details>
      ))}
    </fieldset>
  </Form>
}
