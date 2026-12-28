import { Link, useNavigate } from '@tanstack/react-router'
import { ChevronRight, Plus } from 'lucide-react'
import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { Modal } from '@/components/ui/dialog'
import { useProject } from '@/app/project'
import { years } from '@/features/people/presentation'
import type { Person } from '@/api/types'

export function Avatar({ person, size = 40 }: { person: Person; size?: number }) {
  const { photo, name } = person
  const initials = name
    .split(' ')
    .map((part) => part[0])
    .slice(0, 2)
    .join('')
  const image =
    photo === undefined
      ? {}
      : {
          backgroundImage: 'url(/demo/portraets.jpg)',
          backgroundPosition: (photo % 3) * 50 + '% ' + Math.floor(photo / 3) * 50 + '%',
        }
  return (
    <span
      aria-hidden="true"
      className="avatar"
      style={{ width: size, height: size, fontSize: size * 0.34, ...image }}
    >
      {photo === undefined && initials}
    </span>
  )
}

export function PersonRow({
  person,
  meta,
  close,
}: {
  person: Person
  meta?: string
  close?: () => void
}) {
  return (
    <Link className="person-row" to="/personen/$id" params={{ id: person.id }} onClick={close}>
      <Avatar person={person} />
      <span className="grow">
        <strong>{person.name}</strong>
        <small>{years(person)}</small>
      </span>
      {meta && <span className="meta">{meta}</span>}
      <ChevronRight className="muted" size={16} />
    </Link>
  )
}

export function AddPerson() {
  const [open, setOpen] = useState(false)
  const [name, setName] = useState('')
  const [birth, setBirth] = useState('')
  const [error, setError] = useState(false)
  const { addPerson } = useProject()
  const navigate = useNavigate()

  function reset() {
    setOpen(false)
    setName('')
    setBirth('')
    setError(false)
  }

  function cancel() {
    if ((!name && !birth) || window.confirm('Eingaben verwerfen?')) reset()
  }

  return (
    <>
      <Button onClick={() => setOpen(true)}>
        <Plus /> Person hinzufügen
      </Button>
      {open && (
        <Modal title="Person hinzufügen" close={cancel}>
          <form
            className="stack"
            onSubmit={(event) => {
              event.preventDefault()
              if (!name.trim()) return setError(true)
              const id = crypto.randomUUID()
              addPerson({
                id,
                name: name.trim(),
                birth: birth.trim() || undefined,
                updated: 'Gerade eben',
              })
              reset()
              void navigate({ to: '/personen/$id', params: { id } })
            }}
          >
            <p className="muted">
              Nur fiktive Angaben verwenden. Neue Personen bleiben bis zum Neuladen im Demoprojekt.
            </p>
            <label>
              Name
              <input value={name} onChange={(e) => setName(e.target.value)} required maxLength={100} />
            </label>
            {error && <p role="alert">Bitte einen Namen eingeben.</p>}
            <label>
              Geburtsdatum (optional)
              <input
                placeholder="z. B. um 1850"
                maxLength={64}
                value={birth}
                onChange={(e) => setBirth(e.target.value)}
              />
            </label>
            <div className="actions justify-end">
              <Button variant="outline" onClick={cancel}>
                Abbrechen
              </Button>
              <Button type="submit">Hinzufügen</Button>
            </div>
          </form>
        </Modal>
      )}
    </>
  )
}
