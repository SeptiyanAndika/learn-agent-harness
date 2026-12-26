import { useEffect, useState } from 'react'
import { api } from './api.js'
import AlertCard from './AlertCard.jsx'
import Sessions from './Sessions.jsx'
import AskBox from './AskBox.jsx'

export default function App() {
  const [scans, setScans] = useState([])
  const [jobs, setJobs] = useState({})
  const [sessions, setSessions] = useState([])
  const [watches, setWatches] = useState([])
  const [error, setError] = useState('')

  // Keep the old results if one of these calls fails. The next one may work.
  const refresh = () => {
    api('GET', '/jobs').then(setJobs, () => {})
    api('GET', '/sessions').then(setSessions, () => {})
    api('GET', '/watches').then(setWatches, () => {})
  }

  useEffect(() => {
    api('GET', '/scans').then(setScans, err => setError(err.message))
    refresh()
    const timer = setInterval(refresh, 2000)
    return () => clearInterval(timer)
  }, [])

  const start = scenario => api('POST', `/scans/${scenario}/run`).catch(() => {})
  // One agent that loads every skill in one session.
  const sweep = () => { start('sweep'); setTimeout(refresh, 300) }
  // Several agents at once, each loading the one skill it needs.
  const runEach = () => { scans.forEach(s => start(s.scenario)); setTimeout(refresh, 300) }

  return (
    <main>
      <h1>Risk monitor</h1>
      <p className="dim">December 1, 2026, 10:00 to 11:00 UTC</p>
      {error && <p role="alert">Error: {error}</p>}
      <AskBox watches={watches} onStart={refresh} />
      <div className="runbar">
        <button className="primary" onClick={sweep}>Run a full sweep</button>
        <button onClick={runEach}>Run each separately</button>
      </div>
      <h2 className="group">What to look for</h2>
      <p className="dim">Each is a skill. An agent loads one, several, or all of them in a run.</p>
      {scans.map(scan => (
        <AlertCard key={scan.scenario} scan={scan} job={jobs[scan.scenario]} onStart={refresh} />
      ))}
      <h2 className="group">Sessions</h2>
      <Sessions sessions={sessions} onAsked={refresh} />
    </main>
  )
}
