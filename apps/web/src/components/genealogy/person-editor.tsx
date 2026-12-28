import { useState } from 'react'
import { useNavigate } from '@tanstack/react-router'
import { Pencil, Plus, Trash2 } from 'lucide-react'
import { commands, useWorkspaceMutation } from '@/api/commands'
import type { Person } from '@/api/types'
import { useProject } from '@/app/project'
import { Button } from '@/components/ui/button'
import { Modal } from '@/components/ui/dialog'
import { ConfirmChange, SaveError } from './manage-dialog'

const fields = [
  ['name', 'Anzeigename'], ['birthName', 'Geburtsname'], ['marriedName', 'Ehename'],
  ['birth', 'Geburt'], ['death', 'Tod'], ['place', 'Geburtsort'], ['occupation', 'Beruf'],
] as const

function PersonForm({ person, close, saved }: { person?: Person; close: () => void; saved?: (id: string) => void }) {
  const { project } = useProject()
  const navigate = useNavigate()
  const eventDates = new Set(project.events.filter(({ personId }) => personId === person?.id).map(({ kind }) => kind))
  const [dirty, setDirty] = useState(false)
  const [validation, setValidation] = useState('')
  const save = useWorkspaceMutation((data: Parameters<typeof commands.savePerson>[1]) =>
    commands.savePerson(project.id, data, person?.id),
  )

  function cancel() {
    if (!save.isPending && (!dirty || window.confirm('Ungespeicherte Eingaben verwerfen?'))) close()
  }

  return (
    <Modal title={person ? 'Person bearbeiten' : 'Person hinzufügen'} close={cancel}>
      <form className="stack" onChange={() => { setDirty(true); setValidation(''); save.reset() }}
        onSubmit={(event) => {
          event.preventDefault()
          const data = new FormData(event.currentTarget)
          const values = Object.fromEntries(fields.map(([key]) => [key, String(data.get(key) ?? person?.[key] ?? '').trim()]))
          if (!values.name) {
            setValidation('Bitte einen Anzeigenamen eingeben.')
            event.currentTarget.querySelector<HTMLInputElement>('[name="name"]')?.focus()
            return
          }
          const placeId = String(data.get('placeId') ?? '') || undefined
          const alternativeNames = String(data.get('alternativeNames')).split('\n').map((name) => name.trim()).filter(Boolean)
          save.mutate({ ...values, name: values.name, alternativeNames, placeId }, {
            onSuccess: (updated) => {
              close()
              if (!person) {
                const id = updated.people[0].id
                if (saved) saved(id)
                else void navigate({ to: '/personen/$id', params: { id } })
              }
            },
          })
        }}>
        <fieldset disabled={save.isPending} className="form-grid" aria-describedby="date-hint">
          {fields.map(([name, label]) => (
            <label key={name}>
              {label}
              <input name={name} defaultValue={person?.[name]} disabled={(name === "birth" || name === "death") && eventDates.has(name)} required={name === 'name'} maxLength={100}
                aria-invalid={name === 'name' && !!validation}
                placeholder={name === 'birth' ? 'z. B. um 1850' : undefined} />
            </label>
          ))}
          <label>Geburtsort aus Ortsliste
            <select name="placeId" aria-label="Geburtsort aus Ortsliste" defaultValue={person?.placeId ?? ''}>
              <option value="">Freitext verwenden</option>
              {project.places.map(({ id, name }) => <option key={id} value={id}>{name}</option>)}
            </select>
          </label>
          <label>
            Alternative Namen
            <textarea name="alternativeNames" rows={2} maxLength={1010}
              defaultValue={person?.alternativeNames?.join('\n')} aria-describedby="names-hint" />
            <small id="names-hint" className="muted">Eine Namensform pro Zeile.</small>
          </label>
        </fieldset>
        {(eventDates.has('birth') || eventDates.has('death')) && <p className="muted">Daten aus erfassten Ereignissen bearbeitest du in der Lebenszeitleiste.</p>}
        <p id="date-hint" className="muted">Historische Angaben wie „vor 1885“ sind möglich. Unbekannte Daten bleiben leer.</p>
        {validation && <p role="alert" className="text-destructive">{validation}</p>}
        <SaveError error={save.error} />
        <div className="actions justify-end person-form-actions">
          <Button variant="outline" disabled={save.isPending} onClick={cancel}>Abbrechen</Button>
          <Button type="submit" disabled={save.isPending}>{save.isPending ? 'Wird gespeichert …' : person ? 'Speichern' : 'Hinzufügen'}</Button>
        </div>
      </form>
    </Modal>
  )
}

export function AddPerson({ saved }: { saved?: (id: string) => void }) {
  const [open, setOpen] = useState(false)
  return <>
    <Button onClick={() => setOpen(true)}><Plus /> Person hinzufügen</Button>
    {open && <PersonForm close={() => setOpen(false)} saved={saved} />}
  </>
}

export function PersonActions({ person }: { person: Person }) {
  const [dialog, setDialog] = useState<'edit' | 'delete'>()
  const { project } = useProject()
  const navigate = useNavigate()
  const remove = useWorkspaceMutation(() => commands.deletePerson(project.id, person.id))
  return <>
    <Button variant="outline" onClick={() => setDialog('edit')}><Pencil /> Bearbeiten</Button>
    <Button variant="outline" aria-label="Person löschen" onClick={() => { remove.reset(); setDialog('delete') }}><Trash2 /></Button>
    {dialog === 'edit' && <PersonForm person={person} close={() => setDialog(undefined)} />}
    {dialog === 'delete' && (
      <ConfirmChange title="Person löschen" confirm="Person löschen" busy={remove.isPending}
        error={remove.error} close={() => setDialog(undefined)}
        submit={() => {
          void remove.mutateAsync(undefined).then(() => navigate({ to: '/personen' })).catch(() => undefined)
        }}>
        {`„${person.name}“ wird aus diesem Projekt gelöscht. Bestehende Familienbeziehungen, Belege und Notizen verhindern das Löschen.`}
      </ConfirmChange>
    )}
  </>
}
