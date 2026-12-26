import { useEffect, useMemo, useState } from 'react'
import { ReactFlow, Background, Controls, Handle, MiniMap, Position } from '@xyflow/react'
import '@xyflow/react/dist/style.css'
import { Compass, FlaskConical, Flag, History, PenLine, ShieldAlert, ShieldCheck, Target, TriangleAlert } from 'lucide-react'
import { buildGraph, casesOf, meaning } from './buildGraph.js'

const LOOK = {
  start: ['Check', '#5b6675', Flag],
  case: ['Case', '#0b8a5f', Target],
  idea: ['Idea', '#2563eb', Compass],
  fact: ['Fact', '#b45309', FlaskConical],
  memory: ['Earlier verdict', '#7c3aed', History],
  suspicious: ['Suspicious', '#d12c4b', ShieldAlert],
  cleared: ['Cleared', '#15803d', ShieldCheck],
  needs_review: ['Needs review', '#a16207', TriangleAlert],
}
const ARROWS = { 'leads to': '#5b6675', tested: '#0b8a5f', found: '#2563eb', raised: '#b45309', supports: '#b45309', remembers: '#7c3aed', verdict: '#0b8a5f' }

// A note has an ID that the agent chose. Other boxes need none.
const shortId = id => (/^n:[^/]+$/.test(id) ? '#' + id.slice(2) : '')

// The text comes from a model. React shows it as plain text, never as HTML.
function Box({ data }) {
  const [name, color, Icon] = LOOK[data.kind]
  return (
    <div className={'gbox' + (data.open ? ' open' : '')} style={{ '--c': color }}>
      <Handle type="target" position={Position.Left} />
      <div><i><Icon size={14} aria-hidden="true" /></i><b>{name}</b><small>{data.kind !== 'case' && shortId(data.id)}</small>
        {data.sql && <em>{data.value} ✓</em>}
        {data.kind === 'idea' && <em>{data.open ? 'Checking…' : 'Tested'}</em>}</div>
      <p>{data.text}</p>
      <Handle type="source" position={Position.Right} />
    </div>
  )
}
const nodeTypes = { box: Box }

export default function Graph({ session, working, onDraw }) {
  const [flow, setFlow] = useState(null)
  const [picked, setPicked] = useState(null)
  const [only, setOnly] = useState('')
  const graph = useMemo(() => buildGraph(session, only), [session, only])
  const cases = useMemo(() => casesOf(session), [session])
  const nodes = useMemo(() => graph.boxes.map(b => ({
    id: b.id, type: 'box', position: { x: b.x, y: b.y }, data: b, selected: b.id === picked,
  })), [graph, picked])
  const edges = useMemo(() => {
    const kind = Object.fromEntries(graph.boxes.map(b => [b.id, b]))
    return graph.arrows.map(([source, target]) => {
      const label = meaning(kind[source].kind, kind[target].kind)
      const color = ARROWS[label]
      return {
        id: source + '>' + target, source, target, animated: kind[target].open,
        style: { stroke: color }, markerEnd: { type: 'arrowclosed', color, width: 18, height: 18 },
      }
    })
  }, [graph])
  const kinds = Object.keys(LOOK).filter(k => graph.boxes.some(b => b.kind === k))
  const labels = [...new Set(edges.map(e => e.style.stroke))].map(color => [color,
    [...new Set(graph.arrows.map(([a, b]) => meaning(graph.boxes.find(x => x.id === a).kind, graph.boxes.find(x => x.id === b).kind)))].filter(l => ARROWS[l] === color).join(', ')])
  const small = matchMedia('(max-width: 860px)').matches
  const map = nodes.length > 14 && !small

  // Show the whole graph again each time the agent adds a box.
  useEffect(() => {
    if (!flow) return
    // A phone starts at the first two boxes, large enough to read. Drag to see the rest.
    const timer = setTimeout(() => flow.fitView({ nodes: small ? nodes.slice(0, 2) : undefined, padding: map ? { top: '20px', left: '20px', bottom: '20px', right: '190px' } : '24px', maxZoom: 1.1, duration: 300 }), 60)
    return () => clearTimeout(timer)
  }, [flow, nodes.length, only, map])

  const box = graph.boxes.find(b => b.id === picked)
  return (
    <div>
      {cases.length > 1 && (
        <div className="tabs" role="group" aria-label="Case">
          {['', ...cases].map(c => (
            <button key={c} aria-pressed={only === c} onClick={() => { setOnly(c); setPicked(null) }}>{c || 'All cases'}</button>
          ))}
        </div>
      )}
      <div className="legend">
        {kinds.map(k => { const [name, color, Icon] = LOOK[k]; return <span key={k} style={{ '--c': color }}><i><Icon size={13} aria-hidden="true" /></i>{name}</span> })}
        {labels.map(([color, name]) => <span key={color} style={{ '--c': color }}><hr />{name}</span>)}
      </div>
      <div className="graph">
        <ReactFlow nodes={nodes} edges={edges} nodeTypes={nodeTypes} onInit={setFlow}
          onNodeClick={(_, n) => {
            if (graph.brief && n.data.kind === 'case') setOnly(n.data.text)
            setPicked(n.id)
          }} onPaneClick={() => setPicked(null)}
          nodesDraggable={false} nodesConnectable={false} minZoom={0.15} zoomOnScroll={false} preventScrolling={false}>
          <Background />
          <Controls showInteractive={false} />
          {map && <MiniMap pannable style={{ width: 160, height: 110 }} nodeColor={n => LOOK[n.data.kind][1]} />}
        </ReactFlow>
      </div>
      <div className="gdetail" aria-live="polite">
        {box ? (
          <>
            <b>{LOOK[box.kind][0]}{box.sql ? `: ${box.value}` : ''}</b>
            <p>{box.text}{box.more ? `: ${box.more}` : ''}</p>
            {box.sql && <code>{box.sql}</code>}
          </>
        ) : onDraw ? (
          <div className="bar"><p className="dim">{working ? 'The agent is working. New boxes appear here.' : 'This graph has only the facts from the report. Ask the agent to draw it, and it adds the ideas it tested.'}</p>
            <button disabled={working} onClick={onDraw}><PenLine size={16} aria-hidden="true" /> Draw the graph</button></div>
        )
          : <p className="dim">{graph.brief ? 'Click a case to see its ideas and facts.' : (small ? 'Drag to see more. ' : '') + 'Click a box to read all of it. A fact also shows its SQL.'}</p>}
      </div>
    </div>
  )
}
