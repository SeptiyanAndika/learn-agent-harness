import { useEffect, useState } from 'react'
import { PanelLeft } from 'lucide-react'
import { api } from './api.js'
import { parse } from './route.js'
import { useLoad } from './useLoad.js'
import Menu, { MENU } from './Menu.jsx'
import AskBox from './AskBox.jsx'
import Sessions from './Sessions.jsx'
import Session from './Session.jsx'
import Dashboard from './pages/Dashboard.jsx'
import FindingsPage from './pages/Findings.jsx'
import Schedule from './pages/Schedule.jsx'
import { Llm, Skills, Tools } from './pages/Setup.jsx'
import Memory from './pages/Memory.jsx'

const NAMES = Object.fromEntries(Object.values(MENU).flat().map(([id, name]) => [id, name]))
const ABOUT = {
  dashboard: 'December 1, 2026, 10:00 to 11:00 UTC',
  ask: 'Tell the agent what to look into.',
  sessions: 'Every run of the agent, with each step it took.',
  findings: 'Every verdict, from all sessions. A person decides what happens next.',
  schedule: 'What the agent checks by itself.',
  llm: 'The model behind the agent. You change it in .env, not here.',
  skills: 'What to look for, in plain words. You change them in the skills folder.',
  tools: 'All the agent can do, and what it may do without asking.',
  memory: 'Verdicts from earlier reports. The agent reads the last five for each subject.',
}

export default function App() {
  const [route, setRoute] = useState(() => parse(location.hash))
  const [scans, setScans] = useState([])
  const [jobs, setJobs] = useState({})
  const [sessions, setSessions] = useState(null)
  const [watches, setWatches] = useState([])
  const [error, setError] = useState('')
  const [menu, setMenu] = useState(false) // on a phone, the menu is closed at first
  const [wide, setWide] = useState(true)
  const { data: setup, error: setupError } = useLoad('/setup')

  // Keep the old results if one of these calls fails. The next one may work.
  const refresh = () => {
    api('GET', '/jobs').then(setJobs, () => {})
    api('GET', '/sessions').then(s => { setSessions(s); setError('') }, err => setError(err.message))
    api('GET', '/watches').then(setWatches, () => {})
  }
  useEffect(() => {
    api('GET', '/scans').then(setScans, err => setError(err.message))
    refresh()
    const timer = setInterval(refresh, 2000)
    const move = () => setRoute(parse(location.hash))
    addEventListener('hashchange', move)
    return () => { clearInterval(timer); removeEventListener('hashchange', move) }
  }, [])

  const { page, id, tab } = route
  const list = sessions || []
  const working = list.filter(s => s.status === 'running').length
  // Verdicts change only when a session changes, so load them only then.
  const changed = list.map(s => s.id + s.status).join()
  const toggle = () => (matchMedia('(max-width: 860px)').matches ? setMenu(!menu) : setWide(!wide))
  const button = <button className="icon" onClick={toggle} aria-label="Menu" aria-controls="menu"><PanelLeft size={20} /></button>

  useEffect(() => { document.title = (NAMES[page] || '') + ' · Risk monitor' }, [page])

  return (
    <div className={'app' + (menu ? ' open' : '') + (wide ? '' : ' narrow')} onKeyDown={e => e.key === 'Escape' && setMenu(false)}>
      <Menu page={page} working={working} model={setup?.agent.model} onPick={() => setMenu(false)} />
      <div className="shade" onClick={() => setMenu(false)} />
      <main>
        {error && <p role="alert" className="alert">Error: {error}</p>}
        {page === 'sessions' && id
          ? <Session key={id} id={id} tab={tab} now={list.find(s => s.id === id)} loaded={!!sessions} model={setup?.agent.model} button={button} onAsked={refresh} />
          : (
            <>
              <header><div className="top">{button}<h1>{NAMES[page]}</h1></div><p>{ABOUT[page]}</p></header>
              <div className="body">
                {page === 'dashboard' && <Dashboard scans={scans} jobs={jobs} sessions={list} changed={changed} onStart={refresh} />}
                {page === 'ask' && <AskBox canRepeat={setup?.schedule.on} onStart={refresh} />}
                {page === 'sessions' && <Sessions sessions={list} />}
                {page === 'findings' && <FindingsPage changed={changed} />}
                {page === 'schedule' && <Schedule schedule={setup?.schedule} watches={watches} onChange={refresh} />}
                {page === 'memory' && <Memory changed={changed} />}
                {['llm', 'skills', 'tools'].includes(page) && (
                  !setup ? <p className="dim">{setupError ? 'Error: ' + setupError : 'Loading…'}</p>
                    : page === 'llm' ? <Llm agent={setup.agent} />
                      : page === 'skills' ? <Skills agent={setup.agent} /> : <Tools agent={setup.agent} />
                )}
              </div>
            </>
          )}
      </main>
    </div>
  )
}
