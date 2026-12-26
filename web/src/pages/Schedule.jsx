import { api } from '../api.js'
import { link } from '../route.js'

const every = min => (min % 60 ? `${min} min` : min === 60 ? 'hour' : `${min / 60} hours`)

export default function Schedule({ schedule, watches, onChange }) {
  if (!schedule) return <p className="dim">Loading…</p>
  const stop = id => api('POST', `/watches/${id}/stop`).then(onChange, () => {})
  return (
    <>
      <div className="card">
        <h2>The four checks</h2>
        {schedule.on
          ? <dl><dt>Wakes up</dt><dd>every {every(schedule.everyMin)}, if there is new data</dd>
            <dt>Daily limit</dt><dd>{schedule.maxPerDay} checks, and {schedule.maxPerDay} repeated questions</dd></dl>
          : <p>Off. The agent works only when somebody starts it. To wake it by itself, run <code>go run ./cmd/risk-monitor auto</code></p>}
      </div>
      <div className="card">
        <h2>Events</h2>
        {schedule.events
          ? <dl><dt>Wakes up</dt><dd>when an account gets 10 or more deposits or payments in 10 minutes</dd>
            <dt>Limits</dt><dd>one check per account every {every(schedule.events.waitMin)}, and {schedule.events.maxPerDay} checks a day</dd></dl>
          : <p>Off. Events work only with <code>go run ./cmd/risk-monitor auto</code></p>}
      </div>
      <div className="card">
        <h2>Repeated questions</h2>
        {!watches.length && <p className="dim">None. {schedule.on && <a href={link('ask')}>Ask the agent, and let it repeat</a>}</p>}
        <ul className="plain">
          {watches.map(w => (
            <li key={w.id}><span className="grow">{w.instruction}</span><span className="dim">every {every(w.everyMin)}</span>
              <button onClick={() => stop(w.id)}>Cancel</button></li>
          ))}
        </ul>
      </div>
    </>
  )
}
