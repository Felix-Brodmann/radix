import { useState } from 'react'
import { Plus, X } from 'lucide-react'
import { commands, useWorkspaceMutation } from '@/api/commands'
import type { Family, FamilyInput, Parentage } from '@/api/types'
import { useProject } from '@/app/project'
import { Button } from '@/components/ui/button'
import { Modal } from '@/components/ui/dialog'
import { matches } from '@/features/people/presentation'
import { parentageLabels, unionLabels } from '@/features/families/relationships'
import { SaveError } from './manage-dialog'

type DraftPerson = NonNullable<FamilyInput['newPeople']>[number]
export type FamilyEdit = { family?: Family; adult?: string; child?: string; union?: Family['union'] }

function PersonPicker({ label, value, drafts, choose, add }: {
  label: string
  value: string
  drafts: DraftPerson[]
  choose: (id: string) => void
  add: (name: string) => void
}) {
  const { project } = useProject()
  const [query, setQuery] = useState('')
  const [newName, setNewName] = useState<string>()
  const results = project.people.filter((person) => person.id === value || matches(person, query, project))
  return (
    <div className="person-picker stack">
      <label>{label}
        <select aria-label={label} value={value} onChange={(event) => choose(event.target.value)}>
          <option value="">Unbekannt / nicht zugeordnet</option>
          {results.map(({ id, name }) => <option key={id} value={id}>{name}</option>)}
          {drafts.map(({ ref, name }) => <option key={ref} value={ref}>{name} (neu)</option>)}
        </select>
      </label>
      {newName === undefined ? (
        <div className="picker-actions">
          <input type="search" aria-label={label + ' suchen'} placeholder="Person suchen …" value={query} onChange={(event) => setQuery(event.target.value)} />
          <Button variant="outline" aria-label={label + ' neu anlegen'} onClick={() => setNewName('')}><Plus /><span>Neu</span></Button>
        </div>
      ) : (
        <div className="stack">
          <label>Name für {label}
            <input autoFocus value={newName} maxLength={100} onChange={(event) => setNewName(event.target.value)} />
          </label>
          <div className="actions">
            <Button disabled={!newName.trim()} variant="outline" onClick={() => {
              add(newName.trim())
              setNewName(undefined)
            }}>Übernehmen</Button>
            <Button variant="outline" onClick={() => setNewName(undefined)}>Abbrechen</Button>
          </div>
        </div>
      )}
    </div>
  )
}

export function FamilyEditor({ edit, close, saved }: {
  edit: FamilyEdit
  close: () => void
  saved?: (familyId: string) => void
}) {
  const { project } = useProject()
  const { family } = edit
  const [title, setTitle] = useState(family?.title ?? '')
  const [union, setUnion] = useState<Family['union']>(family?.union ?? edit.union ?? 'unknown')
  const [adults, setAdults] = useState([family?.adults[0] ?? edit.adult ?? '', family?.adults[1] ?? ''])
  const [children, setChildren] = useState(() =>
    (family?.children ?? (edit.child ? [edit.child] : [])).map((id) => ({ key: crypto.randomUUID(), id })),
  )
  const [links, setLinks] = useState<Parentage[]>(family?.parentages ?? [])
  const [drafts, setDrafts] = useState<DraftPerson[]>([])
  const [dirty, setDirty] = useState(false)
  const mutation = useWorkspaceMutation((data: FamilyInput) => commands.saveFamily(project.id, data, family?.id))

  function change() {
    setDirty(true)
    mutation.reset()
  }

  function cancel() {
    if (!mutation.isPending && (!dirty || window.confirm('Ungespeicherte Eingaben verwerfen?'))) close()
  }

  function add(name: string, choose: (id: string) => void) {
    const ref = crypto.randomUUID()
    setDrafts((existing) => [...existing, { ref, name }])
    choose(ref)
  }

  const adultIds = adults.filter(Boolean)
  const childIds = children.map(({ id }) => id).filter(Boolean)
  const activeLinks = links.filter(({ parent, child }) => adultIds.includes(parent) && childIds.includes(child))
  const removed = family?.parentages.filter((previous) =>
    !activeLinks.some(({ parent, child }) => parent === previous.parent && child === previous.child),
  ).length ?? 0

  function setKind(parent: string, child: string, value: string) {
    change()
    setLinks((current) => [
      ...current.filter((link) => link.parent !== parent || link.child !== child),
      ...(value ? [{ parent, child, kind: value as Parentage['kind'] }] : []),
    ])
  }

  function name(id: string) {
    return project.people.find((person) => person.id === id)?.name ?? drafts.find(({ ref }) => ref === id)?.name
  }

  return (
    <Modal wide title={family ? 'Familie bearbeiten' : 'Familie anlegen'} close={cancel}>
      <form className="stack" onSubmit={(event) => {
        event.preventDefault()
        mutation.mutate({
          title, union, adults: adultIds, children: childIds, parentages: activeLinks,
          newPeople: drafts.filter(({ ref }) => adultIds.includes(ref) || childIds.includes(ref)),
        }, { onSuccess: (updated) => {
          close()
          saved?.(family?.id ?? updated.families.at(-1)!.id)
        } })
      }}>
        <fieldset className="stack" disabled={mutation.isPending}>
          <div className="form-grid">
            <label>Familienname (optional)<input maxLength={100} value={title} onChange={(event) => { change(); setTitle(event.target.value) }} /></label>
            <label>Verbandstyp<select aria-label="Verbandstyp" value={union} onChange={(event) => { change(); setUnion(event.target.value as Family['union']) }}>
              {Object.entries(unionLabels).map(([id, label]) => <option key={id} value={id}>{label}</option>)}
            </select></label>
          </div>
          <div className="form-grid">
            {adults.map((id, index) => {
              const choose = (personId: string) => {
                change()
                setAdults((current) => current.map((adult, position) => position === index ? personId : adult))
              }
              return <PersonPicker key={index} label={`Erwachsene Person ${index + 1}`} value={id}
                choose={choose} drafts={drafts} add={(name) => add(name, choose)} />
            })}
          </div>
          <section aria-label="Kinder und Elternschaft" className="stack">
            <h3>Kinder und Elternschaft</h3>
            {children.map(({ key, id }, index) => {
              const choose = (personId: string) => {
                change()
                setChildren((current) => current.map((row) => row.key === key ? { ...row, id: personId } : row))
              }
              return (
                <div className="child-assignment stack" key={key}>
                  <div className="child-picker">
                    <PersonPicker label={`Kind ${index + 1}`} value={id} choose={choose}
                      drafts={drafts} add={(name) => add(name, choose)} />
                    <button className="icon-btn" type="button" aria-label={`Kind ${index + 1} aus Verband entfernen`} onClick={() => {
                      change()
                      setChildren((current) => current.filter((row) => row.key !== key))
                    }}><X /></button>
                  </div>
                  {!!id && !!adultIds.length && (
                    <div className="form-grid">
                      {[...new Set(adultIds)].map((parent) => (
                        <label key={parent}>Elternschaft · {name(parent)}
                          <select aria-label={`Elternschaft · ${name(parent)}`} value={links.find((link) => link.parent === parent && link.child === id)?.kind ?? ''}
                            onChange={(event) => setKind(parent, id, event.target.value)}>
                            <option value="">Keine Zuordnung</option>
                            {Object.entries(parentageLabels).map(([kind, label]) => <option key={kind} value={kind}>{label}</option>)}
                          </select>
                        </label>
                      ))}
                    </div>
                  )}
                </div>
              )
            })}
            <div><Button variant="outline" onClick={() => {
              change()
              setChildren([...children, { key: crypto.randomUUID(), id: '' }])
            }}><Plus /> Kind zuordnen</Button></div>
          </section>
        </fieldset>
        {!!removed && <p className="warning" role="status">{removed} Eltern-Kind-Zuordnung(en) werden beim Speichern entfernt. Die Personen bleiben erhalten.</p>}
        <SaveError error={mutation.error} />
        <div className="actions justify-end person-form-actions">
          <Button variant="outline" disabled={mutation.isPending} onClick={cancel}>Abbrechen</Button>
          <Button type="submit" disabled={mutation.isPending}>{mutation.isPending ? 'Wird gespeichert …' : 'Familie speichern'}</Button>
        </div>
      </form>
    </Modal>
  )
}
