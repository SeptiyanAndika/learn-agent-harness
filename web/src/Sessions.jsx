import { lazy, Suspense, useEffect, useState } from 'react'
import { api } from './api.js'
import Timeline from './Timeline.jsx'
import Talk from './Talk.jsx'

// Loaded only when someone opens a graph, so the page stays small.
const Graph = lazy(() => import('./Graph.jsx'))

const ago = iso => {
  const s = Math.round((Date.now() - new Date(iso)) / 1000)
  if (s < 60) return s + 's ago'
  if (s < 3600) return Math.round(s / 60) + 'm ago'
  return Math.round(s / 3600) + 'h ago'
}

// Which skills this session loaded, so you can see one agent use several.
const skillsOf = s => [...new Set((s.steps || [])
  .filter(st => st.tool === 'load_skill')
  .map(st => { try { return JSON.parse(st.input).name } catch { return null } })
  .filter(Boolean))]

export default function Sessions({ sessions, onAsked }) {
  const [pick, setPick] = useState(null)
  const [view, setView] = useState('steps')
  const [full, setFull] = useState(null)
  const id = (sessions.find(s => s.id === pick) || sessions[0])?.id

  // The list is short. Load all steps of the open session only when it changed.
  const now = sessions.find(s => s.id === id)
  const fresh = full != null && full.id === id && full.status === now?.status && full.count === now?.count
  useEffect(() => {
    if (!id || fresh) return
    let stale = false
    api('GET', '/sessions/' + id).then(s => { if (!stale) setFull(s) }, () => {})
    return () => { stale = true }
  }, [id, fresh, now?.status, now?.count])

  if (sessions.length === 0) return <p className="dim">No runs yet. Press a button above to start one.</p>
  const open = full?.id === id ? full : null
  return (
    <div className={'sessions' + (view === 'graph' ? ' wide' : '')}>
      <ul className="slist" aria-label="Sessions">
        {sessions.map(s => {
          const skills = skillsOf(s)
          return (
            <li key={s.id}>
              <button className={s.id === id ? 'on' : ''} onClick={() => setPick(s.id)}>
                <b>{s.title}</b>
                <span><i className={'dot ' + s.status} /> {s.status} · {ago(s.started)}</span>
                {skills.length > 0 && (
                  <span className="chips">{skills.map(k => <i key={k}>{k}</i>)}</span>
                )}
              </button>
            </li>
          )
        })}
      </ul>
      {!open ? <p className="dim">Loading the session…</p> : <div>
        <div className="views" role="group" aria-label="Show as">
          <button aria-pressed={view === 'steps'} onClick={() => setView('steps')}>Steps</button>
          <button aria-pressed={view === 'graph'} onClick={() => setView('graph')}>Graph</button>
        </div>
        {view === 'graph'
          ? <Suspense fallback={<p className="dim">Loading the graph…</p>}><Graph key={open.id} session={open} /></Suspense>
          : <Timeline session={open} />}
        <Talk key={open.id} session={open} onAsked={onAsked} onDraw={() => { setPick(open.id); setView('graph') }} />
      </div>}
    </div>
  )
}
