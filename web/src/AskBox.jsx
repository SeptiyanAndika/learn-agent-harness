import { useState } from 'react'
import { api } from './api.js'
import { go } from './route.js'

// A person types what to look into. Their words set the goal, not the agent's
// powers: the tables, the read-only tools, the window and the checks are fixed.
export default function AskBox({ canRepeat, onStart }) {
  const [text, setText] = useState('')
  const [every, setEvery] = useState(0)
  const [plan, setPlan] = useState(false)
  const [msg, setMsg] = useState('')

  async function ask() {
    if (text.trim().length < 4) { setMsg('Type a short instruction first.'); return }
    try {
      const r = await api('POST', '/ask', { Instruction: text, EveryMin: Number(every) || 0, Plan: plan })
      if (r.session) { onStart(); go('sessions', r.session); return }
      setMsg(r.status === 'watching' ? 'Repeating. You can cancel it under Schedule.' : 'Started. Watch it under Sessions.')
      onStart()
    } catch (e) { setMsg('Error: ' + e.message) }
  }

  return (
    <section className="card ask">
      <p className="dim">Tell it what to look into. Your words set the goal; the tables, the read-only tools and the checks stay fixed.</p>
      <textarea value={text} rows={4} aria-label="What to look into"
        onChange={e => setText(e.target.value)}
        placeholder="e.g. Look into account A-1002 and whether its payments this hour are card testing." />
      <label className="check1"><input type="checkbox" checked={plan} disabled={Number(every) > 0} onChange={e => setPlan(e.target.checked)} />
        <span><b>Plan first</b> <span className="dim">Agree on the steps before the agent reads your data.</span></span></label>
      <div className="askrow">
        <label>Repeat every <input type="number" min="0" disabled={!canRepeat || plan} value={every} onChange={e => setEvery(e.target.value)} /> min <span className="dim">{canRepeat ? '(0 = run once)' : '(start the app with “auto” to repeat)'}</span></label>
        <button className="primary" onClick={ask}>{plan ? 'Make a plan' : 'Ask'}</button>
      </div>
      <p className="askmsg" aria-live="polite">{msg}</p>
    </section>
  )
}
