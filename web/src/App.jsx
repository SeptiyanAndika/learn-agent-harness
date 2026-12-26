import { useEffect, useState } from 'react'
import { api } from './api.js'
import AlertCard from './AlertCard.jsx'

export default function App() {
  const [scans, setScans] = useState([])
  const [jobs, setJobs] = useState({})
  const [error, setError] = useState('')

  // Keep the old results if one of these calls fails. The next one may work.
  const loadJobs = () => api('GET', '/jobs').then(setJobs, () => {})

  useEffect(() => {
    api('GET', '/scans').then(setScans, err => setError(err.message))
    loadJobs()
    const timer = setInterval(loadJobs, 2000)
    return () => clearInterval(timer)
  }, [])

  return (
    <main>
      <h1>Risk monitor</h1>
      <p className="dim">December 1, 2026, 10:00 to 11:00 UTC</p>
      {error && <p role="alert">Error: {error}</p>}
      {scans.map(scan => (
        <AlertCard key={scan.scenario} scan={scan} job={jobs[scan.scenario]} onStart={loadJobs} />
      ))}
    </main>
  )
}
