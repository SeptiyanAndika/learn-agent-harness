import { ChevronRight } from 'lucide-react'
import { link } from './route.js'
import { ago } from './useLoad.js'
import Status from './Status.jsx'

// Which skills this session loaded, so you can see one agent use several.
const skillsOf = s => [...new Set((s.steps || [])
  .filter(st => st.tool === 'load_skill')
  .map(st => { try { return JSON.parse(st.input).name } catch { return null } })
  .filter(Boolean))]

export default function Sessions({ sessions }) {
  if (!sessions.length) return <p className="card dim">No runs yet. Start a check on the dashboard, or ask the agent.</p>
  return (
    <ul className="rows">
      {sessions.map(s => (
        <li key={s.id}>
          <a href={link('sessions', s.id)}>
            <span className="grow"><b>{s.title}</b>
              <span className="chips">{skillsOf(s).map(k => <i key={k}>{k}</i>)}</span></span>
            <span className="dim">{s.count} steps</span>
            <span className="dim">{ago(s.started)}</span>
            <Status is={s.status} />
            <ChevronRight size={18} aria-hidden="true" />
          </a>
        </li>
      ))}
    </ul>
  )
}
