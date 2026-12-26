import { useState } from 'react'
import { api } from './api.js'
import Findings from './Findings.jsx'

export default function AlertCard({ scan, job, onStart }) {
  const [error, setError] = useState('')
  const running = job?.status === 'running'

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
    <section>
      <h2>{scan.title}</h2>
      <div aria-live="polite">
        {error && <p>Error: {error}</p>}
        {!job && <p className="dim">Not checked yet.</p>}
        {job?.status === 'failed' && <p>Error: {job.error}</p>}
        {job?.status === 'done' && (
          <>
            <p className="dim">The agent checked at {new Date(job.started).toLocaleTimeString()}</p>
            <Findings findings={job.report.findings} />
          </>
        )}
      </div>
      <button onClick={start} disabled={running}>
        {running ? 'The agent is checking...' : 'Check now'}
      </button>
    </section>
  )
}
