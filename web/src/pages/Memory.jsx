import { useLoad } from '../useLoad.js'
import Status from '../Status.jsx'

export default function Memory({ changed }) {
  const { data, error } = useLoad('/memory', changed)
  if (!data) return <p className="dim">{error ? 'Error: ' + error : 'Loading…'}</p>
  if (!data.length) return <p className="card dim">The agent remembers nothing yet. Its first report goes here.</p>
  const subjects = Map.groupBy(data, r => r.subject)
  return [...subjects].map(([subject, list]) => (
    <details className="card" key={subject}>
      <summary><b>{subject}</b><Status is={list[0].verdict} /><span className="dim">{list.length === 1 ? '1 verdict' : list.length + ' verdicts'}</span></summary>
      <ul className="past">
        {list.map((r, i) => <li key={i}><time className="dim">{new Date(r.time).toLocaleString()}</time> <Status is={r.verdict} /><p>{r.reason}</p></li>)}
      </ul>
    </details>
  ))
}
