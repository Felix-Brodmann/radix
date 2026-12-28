import { ApiError } from '@/api/client'
import { Button } from '@/components/ui/button'
import { Modal } from '@/components/ui/dialog'

export function SaveError({ error }: { error: Error | null }) {
  if (!error) return null
  return <p role="alert" className="text-destructive">
    {error instanceof ApiError ? error.message : 'Die Änderung konnte nicht gespeichert werden. Versuche es erneut.'}
  </p>
}

export function ConfirmChange({ title, children, confirm, busy, error, close, submit }: {
  title: string
  children: string
  confirm: string
  busy: boolean
  error: Error | null
  close: () => void
  submit: () => void
}) {
  return (
    <Modal title={title} close={() => { if (!busy) close() }}>
      <div className="stack">
        <p>{children}</p>
        <SaveError error={error} />
        <div className="actions justify-end">
          <Button variant="outline" disabled={busy} onClick={close}>Abbrechen</Button>
          <Button variant="destructive" disabled={busy} onClick={submit}>
            {busy ? 'Wird ausgeführt …' : confirm}
          </Button>
        </div>
      </div>
    </Modal>
  )
}
