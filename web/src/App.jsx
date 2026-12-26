import { useEffect, useState } from 'react'
import { api } from './api.js'
import AlertCard from './AlertCard.jsx'

export default function App() {
  const [alerts, setAlerts] = useState(null)
  const [error, setError] = useState('')

  useEffect(() => {
    api('GET', '/alerts').then(setAlerts, err => setError(err.message))
  }, [])

  return (
    <main>
      <h1>Risk monitor</h1>
      <p className="dim">December 1, 2026, 10:00 to 11:00 UTC</p>
      {error && <p role="alert">Error: {error}</p>}
      {!alerts && !error && <p>Loading alerts...</p>}
      {alerts?.length === 0 && <p>No alerts.</p>}
      {alerts?.map(alert => <AlertCard key={alert.scenario} alert={alert} />)}
    </main>
  )
}
