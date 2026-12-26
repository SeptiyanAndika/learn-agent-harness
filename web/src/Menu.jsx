import { Bot, BookOpen, Brain, CalendarClock, LayoutDashboard, ListChecks, MessageSquare, ShieldCheck, Sparkles, Workflow, Wrench } from 'lucide-react'
import { link } from './route.js'

export const MENU = {
  Work: [
    ['dashboard', 'Dashboard', LayoutDashboard],
    ['ask', 'Ask', MessageSquare],
    ['sessions', 'Sessions', Workflow],
    ['findings', 'Findings', ListChecks],
    ['schedule', 'Schedule', CalendarClock],
  ],
  Agent: [
    ['llm', 'LLM', Brain],
    ['skills', 'Skills', Sparkles],
    ['tools', 'Tools', Wrench],
    ['memory', 'Memory', BookOpen],
  ],
}

export default function Menu({ page, working, model, onPick }) {
  return (
    <nav className="menu" id="menu" aria-label="Main">
      <a className="brand" href={link('dashboard')} onClick={onPick}><i><ShieldCheck size={20} /></i> Risk monitor</a>
      {Object.entries(MENU).map(([group, items]) => (
        <div key={group}>
          <h2>{group}</h2>
          {items.map(([id, name, Icon]) => (
            <a key={id} href={link(id)} onClick={onPick} aria-current={page === id ? 'page' : undefined}>
              <Icon size={19} aria-hidden="true" /> {name}
              {id === 'sessions' && working > 0 && <em aria-label={working + ' working'}>{working}</em>}
            </a>
          ))}
        </div>
      ))}
      <a className="foot" href={link('llm')} onClick={onPick}>
        <i><Bot size={20} /></i><span><b>Agent</b><small>{model || 'no model name'}</small></span>
      </a>
    </nav>
  )
}
