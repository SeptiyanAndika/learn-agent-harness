import { useState } from 'react'
import { Play } from 'lucide-react'
import { api } from './api.js'
import { link } from './route.js'
import { ago } from './useLoad.js'
import Status from './Status.jsx'

// One thing to look for, with the result of its latest run.
export default function AlertCard({ scan, job, last, found, onStart }) {
  const [error, setError] = useState('')
  const running = job?.status === 'running' || last?.status === 'running'

  async function start() {
    setError('')
    try {
      await api('POST', `/scans/${scan.scenario}/run`)
      onStart()
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <section className="card check">
      <h3>{scan.title}</h3>
      <div aria-live="polite">
        {error && <p className="alert">Error: {error}</p>}
        {!last && <p className="dim">Not checked yet.</p>}
        {last?.status === 'failed' && <p>The last run failed. See the server log.</p>}
        {last?.status === 'done' && !found.length && <p className="dim">No cases found.</p>}
        {last?.status === 'done' && found.length > 0 && (
          <ul className="mini">{found.map(f => <li key={f.subject}><Status is={f.verdict} /> <b>{f.subject}</b></li>)}</ul>
        )}
      </div>
      <footer>
        <button onClick={start} disabled={running}><Play size={15} aria-hidden="true" /> {running ? 'Checking…' : 'Check now'}</button>
        {last && <a href={link('sessions', last.id)}>{running ? 'Watch it work' : 'Open session'} <span className="dim">{ago(last.started)}</span></a>}
      </footer>
    </section>
  )
}
