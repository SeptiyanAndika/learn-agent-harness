import { useState } from 'react'
import Timeline from './Timeline.jsx'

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

export default function Sessions({ sessions }) {
  const [pick, setPick] = useState(null)
  if (sessions.length === 0) return <p className="dim">No runs yet. Press a button above to start one.</p>
  const open = sessions.find(s => s.id === pick) || sessions[0]
  return (
    <div className="sessions">
      <ul className="slist" aria-label="Sessions">
        {sessions.map(s => {
          const skills = skillsOf(s)
          return (
            <li key={s.id}>
              <button className={s.id === open.id ? 'on' : ''} onClick={() => setPick(s.id)}>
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
      <Timeline session={open} />
    </div>
  )
}
