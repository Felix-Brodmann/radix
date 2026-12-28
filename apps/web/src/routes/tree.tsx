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
import { FamilyEditor, type FamilyEdit } from '@/components/genealogy/family-editor'
import { Avatar, PersonRow } from '@/components/genealogy/person'
import { Button } from '@/components/ui/button'
import { years, relatives } from '@/features/people/presentation'
import type { GraphParameters, Person } from '@/api/types'
import { graphQuery } from '@/api/queries'
import { ReadState } from '@/components/genealogy/read-state'
import { treeLayout, type Direction } from '@/features/tree/layout'
import { diagramLines } from '@/features/tree/connections'
import { familiesFor, familyName, hasUnknownParent, parentages } from '@/features/families/relationships'

type CardNode = Node<{ person: Person; selected: boolean; shared: boolean; open: () => void }, 'person'>

function PersonNode({ data }: NodeProps<CardNode>) {
  const { project } = useProject()
  return (
    <button className="tree-node nodrag nopan" aria-pressed={data.selected} data-person-id={data.person.id} title={data.person.name + ' · ' + years(data.person, project)} onClick={data.open}>
      <Avatar person={data.person} size={46} />
      <span>
        <strong>{data.person.name}</strong>
        <small>{years(data.person, project)}</small>
        {data.shared && <small className="shared-ancestor">Gemeinsamer Vorfahr</small>}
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
  const { project } = useProject()
  const radius = compact ? 8 : 10
  return (
    <ViewportPortal>
      <svg className="connections" width="1" height="1" aria-hidden="true">
        {diagramLines(project, positions, compact).map(({ id, path, kind, heart }) => (
          <g key={id}>
            <path d={path} className={kind === 'adoptive' ? 'adoption' : kind} />
            {heart && <>
              <circle cx={heart.x} cy={heart.y} r={radius} />
              <Heart x={heart.x - radius / 2} y={heart.y - radius / 2} size={radius} />
            </>}
          </g>
        ))}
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
  const [edit, setEdit] = useState<FamilyEdit>()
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
  const anchor = positions.get(focus)
  if (anchor) {
    for (const [id, point] of positions) positions.set(id, { x: point.x - anchor.x, y: point.y - anchor.y })
  }
  const shared = new Set(rows?.flatMap((row) => row.sharedAncestors ?? []))
  const links = parentages(project).filter(({ parent, child }) => positions.has(parent) && positions.has(child))
  const editFamilies = selected ? familiesFor(project, selected.id) : []
  const nodes: CardNode[] = [...positions].flatMap(([id, position]) => {
    const person = project.people.find((p) => p.id === id)
    if (!person) return []
    return [{
      id,
      position,
      type: 'person',
      data: { person, shared: shared.has(id), selected: id === (selected?.id ?? focus), open: () => setSelected(person) },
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
        <div className="tree-tools-actions">
          <AddPerson saved={(id) => refocus(id)} />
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
              <span className="biological">Biologisch</span>
              {links.some(({ kind }) => kind === 'adoptive') && <span className="adoption">Adoption</span>}
              {links.some(({ kind }) => kind === 'social') && <span className="social">Sozial</span>}
              <span><Heart size={14} /> Partnerschaft</span>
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
            <p className="muted">{years(selected, project)}</p>
            <Button asChild>
              <Link to="/personen/$id" params={{ id: selected.id }}>
                Profil öffnen <ArrowRight />
              </Link>
            </Button>
            <Button variant="outline" onClick={() => refocus(selected.id)}>
              Als Fokusperson wählen
            </Button>
            <h3>Zuordnungen</h3>
            <Button variant="outline" onClick={() => {
              const known = editFamilies.find(({ children, adults, union }) =>
                children.includes(selected.id) && adults.length < 2 && union !== 'marriage' && union !== 'partnership',
              )
              setEdit(known ? { family: known } : { child: selected.id, union: 'parental' })
            }}>
              {hasUnknownParent(project, selected.id) ? 'Unbekannten Elternteil zuordnen' : 'Weitere Eltern zuordnen'}
            </Button>
            <Button variant="outline" onClick={() => setEdit({ adult: selected.id, union: 'partnership' })}>Partner zuordnen</Button>
            <Button variant="outline" onClick={() => setEdit({ adult: selected.id, union: 'parental' })}>Kind zuordnen</Button>
            {editFamilies.map((family) => (
              <button key={family.id} className="person-row" onClick={() => setEdit({ family })}>
                <span><strong>{familyName(project, family)}</strong><small>Zuordnungen bearbeiten</small></span>
              </button>
            ))}
            <h3>Verwandte</h3>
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
      {edit && <FamilyEditor edit={edit} close={() => setEdit(undefined)} />}
    </div>
  )
}
