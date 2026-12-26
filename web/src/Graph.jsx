import { useEffect, useMemo, useState } from 'react'
import { ReactFlow, Background, Controls, Handle, MiniMap, Position } from '@xyflow/react'
import '@xyflow/react/dist/style.css'
import { buildGraph, casesOf } from './buildGraph.js'

const LOOK = {
  start: ['Check', '#5b6675'],
  case: ['Case', '#5b4bc4'],
  idea: ['Idea', '#2563c9'],
  fact: ['Fact, checked', '#946200'],
  memory: ['Earlier verdict', '#7a4fa3'],
  suspicious: ['Suspicious', '#c22f2f'],
  cleared: ['Cleared', '#157a45'],
  needs_review: ['Needs review', '#946200'],
}

// The text comes from a model. React shows it as plain text, never as HTML.
function Box({ data }) {
  const [name, color] = LOOK[data.kind]
  return (
    <div className={'gbox' + (data.open ? ' open' : '')} style={{ '--c': color }}>
      <Handle type="target" position={Position.Left} />
      <b>{data.open ? 'Idea, checking…' : name}{data.sql ? `: ${data.value}` : ''}</b>
      <p>{data.text}</p>
      <Handle type="source" position={Position.Right} />
    </div>
  )
}
const nodeTypes = { box: Box }

export default function Graph({ session }) {
  const [flow, setFlow] = useState(null)
  const [picked, setPicked] = useState(null)
  const [only, setOnly] = useState('')
  const graph = useMemo(() => buildGraph(session, only), [session, only])
  const cases = useMemo(() => casesOf(session), [session])
  const nodes = useMemo(() => graph.boxes.map(b => ({
    id: b.id, type: 'box', position: { x: b.x, y: b.y }, data: b, selected: b.id === picked,
  })), [graph, picked])
  const edges = useMemo(() => graph.arrows.map(([source, target]) => ({
    id: source + '>' + target, source, target, markerEnd: { type: 'arrowclosed' },
    animated: !!graph.boxes.find(b => b.id === target)?.open,
  })), [graph])

  // Show the whole graph again each time the agent adds a box.
  useEffect(() => {
    if (!flow) return
    const timer = setTimeout(() => flow.fitView({ padding: '20px', maxZoom: 1.15, duration: 300 }), 60)
    return () => clearTimeout(timer)
  }, [flow, nodes.length, only])

  const box = graph.boxes.find(b => b.id === picked)
  const drawn = session.steps.some(s => s.tool === 'note' && !s.isError)
  return (
    <div>
      {cases.length > 1 && (
        <div className="views" role="group" aria-label="Case">
          {['', ...cases].map(c => (
            <button key={c} aria-pressed={only === c} onClick={() => { setOnly(c); setPicked(null) }}>{c || 'All cases'}</button>
          ))}
        </div>
      )}
      <div className="graph">
        <ReactFlow nodes={nodes} edges={edges} nodeTypes={nodeTypes} onInit={setFlow}
          onNodeClick={(_, n) => {
            if (graph.brief && n.data.kind === 'case') setOnly(n.data.text)
            setPicked(n.id)
          }} onPaneClick={() => setPicked(null)}
          nodesDraggable={false} nodesConnectable={false} minZoom={0.15} zoomOnScroll={false} preventScrolling={false}>
          <Background />
          <Controls showInteractive={false} />
          {nodes.length > 30 && <MiniMap pannable nodeColor={n => LOOK[n.data.kind][1]} />}
        </ReactFlow>
      </div>
      <div className="gdetail" aria-live="polite">
        {box ? (
          <>
            <b>{LOOK[box.kind][0]}{box.sql ? `: ${box.value}` : ''}</b>
            <p>{box.text}{box.more ? `: ${box.more}` : ''}</p>
            {box.sql && <code>{box.sql}</code>}
          </>
        ) : !drawn ? <p className="dim">This graph has only the facts from the report. Ask the agent to draw it, and it adds the ideas it tested.</p>
          : <p className="dim">{graph.brief ? 'Click a case to see its ideas and facts.' : 'Click a box to read all of it. A fact also shows its SQL.'}</p>}
      </div>
    </div>
  )
}
