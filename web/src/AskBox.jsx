import { useState } from 'react'
import { api } from './api.js'

// A person types what to look into. Their words set the goal, not the agent's
// powers: the tables, the read-only tools, the window and the checks are fixed.
export default function AskBox({ watches = [], onStart }) {
  const [text, setText] = useState('')
  const [every, setEvery] = useState(0)
  const [msg, setMsg] = useState('')

  async function ask() {
    if (text.trim().length < 4) { setMsg('Type a short instruction first.'); return }
    try {
      const r = await api('POST', '/ask', { Instruction: text, EveryMin: Number(every) || 0 })
      setMsg(r.status === 'watching' ? 'Repeating. It shows under “Repeating” below.' : 'Started once. See it under Sessions below.')
      onStart()
    } catch (e) { setMsg('Error: ' + e.message) }
  }

  const stop = id => api('POST', `/watches/${id}/stop`).then(onStart, () => {})

  return (
    <section className="ask">
      <h2>Ask the agent</h2>
      <p className="dim">Tell it what to look into. Your words set the goal; the tables, the read-only tools and the checks stay fixed.</p>
      <textarea value={text} rows={2}
        onChange={e => setText(e.target.value)}
        placeholder="e.g. Look into account A-1002 and whether its payments this hour are card testing." />
      <div className="askrow">
        <label>Repeat every <input type="number" min="0" value={every} onChange={e => setEvery(e.target.value)} /> min <span className="dim">(0 = run once)</span></label>
        <button className="primary" onClick={ask}>Ask</button>
      </div>
      <p className="askmsg" aria-live="polite">{msg}</p>
      {watches.length > 0 && (
        <div className="watches">
          <h3>Repeating</h3>
          <ul>
            {watches.map(w => (
              <li key={w.id}>
                <span>{w.instruction}</span>
                <span className="dim">every {w.everyMin} min</span>
                <button onClick={() => stop(w.id)}>Cancel</button>
              </li>
            ))}
          </ul>
        </div>
      )}
    </section>
  )
}
