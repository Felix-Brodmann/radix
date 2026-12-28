import { useState } from 'react'
import { Check, FolderOpen, Pencil, Plus, Trash2 } from 'lucide-react'
import { commands, useTreeMutation } from '@/api/commands'
import type { TreeSummary } from '@/api/types'
import { Button } from '@/components/ui/button'
import { Modal } from '@/components/ui/dialog'
import { ConfirmChange, SaveError } from './manage-dialog'

import { demoMode } from '@/api/runtime'

export function ProjectManager({ projects, active, select, close }: {
  projects: TreeSummary[]
  active?: string
  select: (id: string) => void
  close: () => void
}) {
  const [action, setAction] = useState<'list' | 'create' | 'rename' | 'delete'>('list')
  const [target, setTarget] = useState<TreeSummary>()
  const [name, setName] = useState('')
  const [validation, setValidation] = useState(false)
  const write = useTreeMutation((value: string) => {
    if (action === 'delete' && target) return commands.deleteTree(target.id)
    if (action === 'rename' && target) return commands.renameTree(target.id, value)
    return commands.createTree(value)
  })

  function back() {
    write.reset()
    setAction('list')
  }

  function edit(next: 'create' | 'rename' | 'delete', project?: TreeSummary) {
    setTarget(project)
    setName(project?.name ?? '')
    setValidation(false)
    write.reset()
    setAction(next)
  }

  if (action === 'delete' && target) {
    return <ConfirmChange title="Projekt löschen" confirm="Projekt löschen"
      busy={write.isPending} error={write.error} close={back}
      submit={() => {
        void write.mutateAsync('').then((result) => {
          if (target.id === active && Array.isArray(result) && result.length) select(result[0].id)
          else back()
        }).catch(() => undefined)
      }}>
      {`„${target.name}“ und alle zugehörigen Personen, Beziehungen, Belege und Notizen werden aus dem lokalen Speicher gelöscht.`}
    </ConfirmChange>
  }

  if (action === 'create' || action === 'rename') {
    return (
      <Modal key={action} title={action === 'create' ? 'Projekt erstellen' : 'Projekt umbenennen'}
        close={() => {
          if (!write.isPending && (name === (target?.name ?? '') || window.confirm('Ungespeicherte Eingaben verwerfen?'))) back()
        }}>
        <form className="stack" onSubmit={(event) => {
          event.preventDefault()
          if (!name.trim()) return setValidation(true)
          write.mutate(name.trim(), { onSuccess: (result) => {
            if (action === 'create' && !Array.isArray(result)) select(result.id)
            else back()
          } })
        }}>
          <label>Projektname
            <input value={name} onChange={(event) => {
              setName(event.target.value)
              setValidation(false)
              write.reset()
            }} required maxLength={100} disabled={write.isPending} aria-invalid={validation} />
          </label>
          {validation && <p role="alert" className="text-destructive">Bitte einen Projektnamen eingeben.</p>}
          <SaveError error={write.error} />
          <div className="actions justify-end">
            <Button variant="outline" disabled={write.isPending} onClick={back}>Abbrechen</Button>
            <Button type="submit" disabled={write.isPending}>{write.isPending ? 'Wird gespeichert …' : action === 'create' ? 'Erstellen' : 'Speichern'}</Button>
          </div>
        </form>
      </Modal>
    )
  }

  return (
    <Modal key="list" title="Projekt wechseln" close={close}>
      <div className="stack">
        {projects.map((project) => (
          <div key={project.id} className="project-option">
            <button className="person-row" onClick={() => select(project.id)}>
              <FolderOpen />
              <strong className="grow">{project.name}</strong>
              {active === project.id && <Check aria-label="Aktiv" />}
            </button>
            <button className="icon-btn" aria-label={`${project.name} umbenennen`} onClick={() => edit('rename', project)}><Pencil /></button>
            <button className="icon-btn" aria-label={`${project.name} löschen`} onClick={() => edit('delete', project)}><Trash2 /></button>
          </div>
        ))}
        <div className="actions">
          <Button onClick={() => edit('create')}><Plus /> Neues Projekt</Button>
        </div>
      </div>
    </Modal>
  )
}

export function ResetDemoDialog({ close, recovery = false }: { close: () => void; recovery?: boolean }) {
  const reset = useTreeMutation(commands.resetDemo)
  return <ConfirmChange title="Demodaten zurücksetzen" confirm="Jetzt zurücksetzen"
    busy={reset.isPending} error={reset.error} close={close}
    submit={() => {
      void reset.mutateAsync(undefined).then(() => {
        sessionStorage.removeItem('radix-project')
        window.location.assign('/')
      }).catch(() => undefined)
    }}>
    {recovery
      ? 'Der beschädigte lokale Datenstand wird durch die beiden ursprünglichen Demoprojekte ersetzt. Eigene lokale Änderungen gehen dabei verloren.'
      : 'Alle lokalen Änderungen und neu angelegten Projekte werden gelöscht. Die beiden ursprünglichen Demoprojekte werden wiederhergestellt.'}
  </ConfirmChange>
}

export function NoProjects({ select }: { select: (id: string) => void }) {
  const [open, setOpen] = useState(false)
  const [reset, setReset] = useState(false)
  return (
    <main className="page reading stack">
      <h1>Familienprojekte</h1>
      {demoMode && <p className="muted">Simulierter Betrieb · Nur fiktive Daten</p>}
      <p>Lege ein Projekt an, um mit deiner Familienforschung zu beginnen.</p>
      <div className="actions">
        <Button onClick={() => setOpen(true)}><Plus /> Projekt anlegen</Button>
        {demoMode && <Button variant="outline" onClick={() => setReset(true)}>Demodaten zurücksetzen</Button>}
      </div>
      {reset && <ResetDemoDialog close={() => setReset(false)} />}
      {open && <ProjectManager projects={[]} select={select} close={() => setOpen(false)} />}
    </main>
  )
}
