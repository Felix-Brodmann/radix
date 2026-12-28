import { useEffect, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link, useNavigate, useSearch } from '@tanstack/react-router'
import {
  ReactFlow,
  ViewportPortal,
  useReactFlow,
  useViewport,
  type Node,
  type NodeProps,
} from '@xyflow/react'
import '@xyflow/react/dist/style.css'
import { ArrowRight, Heart, List, Maximize, Minus, Network, Plus, X } from 'lucide-react'
import { useProject } from '@/app/project'
import { AddPerson } from '@/components/genealogy/person-editor'
import { Avatar, PersonRow } from '@/components/genealogy/person'
import { Button } from '@/components/ui/button'
import { years, relatives } from '@/features/people/presentation'
import type { GraphParameters, Person } from '@/api/types'
import { graphQuery } from '@/api/queries'
import { ReadState } from '@/components/genealogy/read-state'
import { treeLayout, type Direction } from '@/features/tree/layout'

type CardNode = Node<{ person: Person; selected: boolean; open: () => void }, 'person'>

function PersonNode({ data }: NodeProps<CardNode>) {
  return (
    <button className="tree-node nodrag nopan" aria-pressed={data.selected} onClick={data.open}>
      <Avatar person={data.person} size={46} />
      <span>
        <strong>{data.person.name}</strong>
        <small>{years(data.person)}</small>
      </span>
    </button>
  )
}

const fitOptions = { padding: { x: '5%', top: 48, bottom: 76 }, maxZoom: 1.15 } as const
const nodeTypes = { person: PersonNode }

function Zoom() {
  const { zoomIn, zoomOut, fitView } = useReactFlow()
  const { zoom } = useViewport()
  return (
    <div className="zoom">
      <button className="icon-btn" aria-label="Verkleinern" onClick={() => void zoomOut()}>
        <Minus />
      </button>
      <output>{Math.round(zoom * 100)} %</output>
      <button className="icon-btn" aria-label="Vergrößern" onClick={() => void zoomIn()}>
        <Plus />
      </button>
      <button className="icon-btn" aria-label="Einpassen" onClick={() => void fitView(fitOptions)}>
        <Maximize />
      </button>
    </div>
  )
}

function Connections({
  positions,
  compact,
}: {
  positions: ReturnType<typeof treeLayout>
  compact: boolean
}) {
  const halfWidth = compact ? 53 : 110
  const halfHeight = compact ? 68 : 42
  const radius = compact ? 9 : 13
  const { project } = useProject()
  return (
    <ViewportPortal>
      <svg className="connections" width="1" height="1" aria-hidden="true">
        {project.families.map(({ partners, child }) => {
          const first = positions.get(partners[0])
          const second = positions.get(partners[1])
          const target = positions.get(child)
          const source = first ?? second
          if (!source) return null
          const pair = first && second
          const x = pair ? (first.x + second.x) / 2 : source.x
          const y = source.y + (pair ? 0 : halfHeight)
          return (
            <g key={child}>
              {pair && <path d={`M ${first.x + halfWidth} ${y} H ${second.x - halfWidth}`} />}
              {target && (
                <path d={`M ${x} ${y} V ${source.y + 86} H ${target.x} V ${target.y - halfHeight}`} />
              )}
              {pair && (
                <>
                  <circle cx={x} cy={y} r={radius} />
                  <Heart x={x - radius / 2} y={y - radius / 2} size={radius} />
                </>
              )}
            </g>
          )
        })}
        {project.adoptions.map(({ parent, child }) => {
          const a = positions.get(parent)
          const b = positions.get(child)
          if (!a || !b) return null
          const outside =
            Math.max(...[...positions.values()].map((point) => point.x)) +
            halfWidth +
            (compact ? 10 : 20)
          return (
            <path
              className="adoption"
              key={child}
              d={`M ${a.x + halfWidth} ${a.y} H ${outside} V ${b.y + halfHeight + 20} H ${b.x} V ${b.y + halfHeight}`}
            />
          )
        })}
      </svg>
    </ViewportPortal>
  )
}

export function Tree() {
  const { project } = useProject()
  if (project.people.length) return <PopulatedTree key={project.id} />
  return (
    <div className="page stack">
      <h1>Stammbaum</h1>
      <p className="muted">Erfasse die erste Person, um den Stammbaum zu beginnen.</p>
      <div><AddPerson /></div>
    </div>
  )
}

function PopulatedTree() {
  const { project } = useProject()
  const { fokus } = useSearch({ from: '/stammbaum' })
  const navigate = useNavigate()
  const focus = project.people.find((p) => p.id === fokus)?.id ?? project.focus
  const [selectedId, setSelectedId] = useState<string>()
  const selected = project.people.find((person) => person.id === selectedId)
  const setSelected = (person?: Person) => setSelectedId(person?.id)
  const [direction, setDirection] = useState<Direction>('family')
  const [depth, setDepth] = useState<GraphParameters['depth']>(2)
  const [list, setList] = useState(false)
  const [compact, setCompact] = useState(() => matchMedia('(max-width: 720px)').matches)
  useEffect(() => {
    const media = matchMedia('(max-width: 720px)')
    const update = () => setCompact(media.matches)
    media.addEventListener('change', update)
    return () => media.removeEventListener('change', update)
  }, [])
  const graph = useQuery(graphQuery(project.id, { focus, direction, depth }))
  const rows = graph.data
  const positions = treeLayout(rows ?? [], compact)
  const nodes: CardNode[] = [...positions].flatMap(([id, position]) => {
    const person = project.people.find((p) => p.id === id)
    if (!person) return []
    return [{
      id,
      position,
      type: 'person',
      data: { person, selected: id === (selected?.id ?? focus), open: () => setSelected(person) },
    }]
  })
  function refocus(id: string) {
    setSelected(undefined)
    void navigate({ to: '/stammbaum', search: { fokus: id } })
  }

  return (
    <div className="tree">
      <h1 className="sr-only">Stammbaum</h1>
      <div className="tree-tools">
        <select aria-label="Fokusperson" value={focus} onChange={(event) => refocus(event.target.value)}>
          {project.people.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name}
            </option>
          ))}
        </select>
        <select
          aria-label="Ansicht"
          value={direction}
          onChange={(event) => {
            setDirection(event.target.value as Direction)
            setSelected(undefined)
          }}
        >
          <option value="family">Familie</option>
          <option value="ancestors">Vorfahren</option>
          <option value="descendants">Nachfahren</option>
        </select>
        <select
          aria-label="Generationentiefe"
          value={depth}
          onChange={(event) => {
            setDepth(event.target.value === '1' ? 1 : 2)
            setSelected(undefined)
          }}
        >
          <option value="1">± 1 Generation</option>
          <option value="2">± 2 Generationen</option>
        </select>
        <button
          className="icon-btn"
          aria-label={list ? 'Baumansicht' : 'Listenansicht'}
          onClick={() => {
            setList(!list)
            setSelected(undefined)
          }}
        >
          {list ? <Network /> : <List />}
        </button>
      </div>
      <div className="tree-body">
        {!rows ? (
          <ReadState
            loading="Stammbaum wird geladen …"
            failure="Der Stammbaum konnte nicht geladen werden."
            retry={graph.isError ? () => void graph.refetch() : undefined}
          />
        ) : list ? (
          <div className="page grow overflow-auto">
            <div className="panel reading">
              {nodes.map((node) => (
                <PersonRow key={node.id} person={node.data.person} />
              ))}
            </div>
          </div>
        ) : (
          <div className="canvas">
            <ReactFlow
              key={[focus, direction, depth, compact, !!selected].join('-')}
              nodes={nodes}
              nodeTypes={nodeTypes}
              nodeOrigin={[0.5, 0.5]}
              minZoom={0.25}
              maxZoom={2}
              fitView
              fitViewOptions={fitOptions}
              nodesDraggable={false}
              nodesConnectable={false}
              nodesFocusable={false}
              elementsSelectable={false}
              onPaneClick={() => setSelected(undefined)}
              aria-label="Familienbaum"
            >
              <Connections positions={positions} compact={compact} />
              <Zoom />
            </ReactFlow>
            <div className="legend">
              <span>Elternschaft</span>
              {project.adoptions.length > 0 && <span>Adoption</span>}
              <span>
                <Heart size={14} />
                Partnerschaft
              </span>
            </div>
          </div>
        )}
        {selected && (
          <aside
            className="inspector"
            aria-label="Personendetails"
            onKeyDown={(e) => {
              if (e.key === 'Escape') setSelected(undefined)
            }}
          >
            <button
              autoFocus
              className="icon-btn close"
              aria-label="Details schließen"
              onClick={() => setSelected(undefined)}
            >
              <X />
            </button>
            <Avatar person={selected} size={72} />
            <h2>{selected.name}</h2>
            <p className="muted">{years(selected)}</p>
            <Button asChild>
              <Link to="/personen/$id" params={{ id: selected.id }}>
                Profil öffnen <ArrowRight />
              </Link>
            </Button>
            <Button variant="outline" onClick={() => refocus(selected.id)}>
              Als Fokusperson wählen
            </Button>
            <h3>Familie</h3>
            {relatives(project, selected.id).map(({ person, role }) => (
              <button key={person.id} className="person-row" onClick={() => setSelected(person)}>
                <Avatar person={person} size={32} />
                <span>
                  <strong>{person.name}</strong>
                  <small>{role}</small>
                </span>
              </button>
            ))}
          </aside>
        )}
      </div>
    </div>
  )
}
