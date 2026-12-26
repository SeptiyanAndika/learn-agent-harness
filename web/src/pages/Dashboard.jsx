import { Layers, Play } from 'lucide-react'
import { api } from '../api.js'
import { link } from '../route.js'
import { useLoad } from '../useLoad.js'
import AlertCard from '../AlertCard.jsx'
import Sessions from '../Sessions.jsx'

export default function Dashboard({ scans, jobs, sessions, changed, onStart }) {
  const all = useLoad('/findings', changed).data || []
  // An account can be checked many times. Count only its latest verdict.
  const latest = new Map()
  for (const f of all) if (!latest.has(f.subject)) latest.set(f.subject, f)
  const count = v => [...latest.values()].filter(f => f.verdict === v).length

  const start = scenario => api('POST', `/scans/${scenario}/run`).catch(() => {})
  // One agent that loads every skill in one session.
  const sweep = () => start('sweep').then(onStart)
  // Several agents at once, each loading the one skill it needs.
  const runEach = () => Promise.all(scans.map(s => start(s.scenario))).then(onStart)

  const numbers = [
    ['Suspicious', count('suspicious'), 'suspicious', 'findings'],
    ['Needs review', count('needs_review'), 'needs_review', 'findings'],
    ['Cleared', count('cleared'), 'cleared', 'findings'],
    ['Working now', sessions.filter(s => s.status === 'running').length, 'running', 'sessions'],
  ]
  return (
    <>
      <div className="numbers">
        {numbers.map(([name, n, kind, page]) => (
          <a key={name} className={'card ' + kind} href={link(page, page === 'findings' ? kind : '')}><span>{name}</span><b>{n}</b></a>
        ))}
      </div>
      <div className="bar">
        <h2>What to look for</h2>
        <button onClick={runEach}><Play size={15} aria-hidden="true" /> Run each separately</button>
        <button className="primary" onClick={sweep}><Layers size={15} aria-hidden="true" /> Run a full sweep</button>
      </div>
      <div className="checks">
        {scans.map(scan => {
          const last = sessions.find(s => s.scenario === scan.scenario)
          return <AlertCard key={scan.scenario} scan={scan} job={jobs[scan.scenario]} last={last}
            found={all.filter(f => f.session === last?.id)} onStart={onStart} />
        })}
      </div>
      <div className="bar"><h2>Latest sessions</h2><a href={link('sessions')}>See all</a></div>
      <Sessions sessions={sessions.slice(0, 5)} />
    </>
  )
}
