import { Link } from '@tanstack/react-router'
import { ChevronRight } from 'lucide-react'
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
  const { project } = useProject()
  return (
    <Link className="person-row" to="/personen/$id" params={{ id: person.id }} onClick={close}>
      <Avatar person={person} />
      <span className="grow">
        <strong>{person.name}</strong>
        <small>{years(person, project)}</small>
      </span>
      {meta && <span className="meta">{meta}</span>}
      <ChevronRight className="muted" size={16} />
    </Link>
  )
}
