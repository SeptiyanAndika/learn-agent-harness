import { useState } from 'react'
import { Check, Circle, Plus, SkipForward, X } from 'lucide-react'

const ICON = { done: Check, skipped: SkipForward, todo: Circle }
const NAME = { done: 'Done', skipped: 'Skipped', todo: 'Not done yet' }

// The plan of one session. While it waits, a person can edit it. What they see
// here is what they approve: the page sends these exact steps to the server.
export default function Plan({ plan, waiting, busy, onAnswer }) {
  const [steps, setSteps] = useState(() => plan.steps.map(s => s.text))
  const [change, setChange] = useState('')
  const filled = steps.filter(s => s.trim())

  if (!waiting) {
    return (
      <section className="card plan">
        <h2>{plan.approved ? 'The plan you approved' : 'The agent is changing the plan…'}</h2>
        <ol>
          {plan.steps.map((s, i) => {
            const Icon = ICON[s.status] || Circle
            return (
              <li key={i} className={s.status}>
                <Icon size={18} role="img" aria-label={NAME[s.status]} />
                <span>{s.text}{s.why && <small>Skipped: {s.why}</small>}</span>
              </li>
            )
          })}
        </ol>
      </section>
    )
  }
  return (
    <section className="card plan">
      <h2>Do you agree with this plan?</h2>
      <p className="dim">The agent has not read any of your data yet. Edit the steps, or tell it what to change.</p>
      <ol>
        {steps.map((s, i) => (
          <li key={i}>
            <input value={s} maxLength={200} aria-label={'Step ' + (i + 1)}
              onChange={e => setSteps(steps.map((old, j) => (j === i ? e.target.value : old)))} />
            <button type="button" className="icon" aria-label={'Remove step ' + (i + 1)} onClick={() => setSteps(steps.filter((_, j) => j !== i))}><X size={17} /></button>
          </li>
        ))}
      </ol>
      <div className="planrow">
        <button type="button" disabled={steps.length >= 8} onClick={() => setSteps([...steps, ''])}><Plus size={16} aria-hidden="true" /> Add a step</button>
        <button type="button" className="primary" disabled={busy || !filled.length} onClick={() => onAnswer({ Steps: filled, Approve: true })}><Check size={16} aria-hidden="true" /> Approve and start</button>
      </div>
      <form onSubmit={e => { e.preventDefault(); if (change.trim() && filled.length) onAnswer({ Steps: filled, Change: change }) }}>
        <input value={change} maxLength={1000} onChange={e => setChange(e.target.value)} aria-label="What to change" placeholder="Or tell the agent, e.g. Also check who shares the device" />
        <button disabled={busy || !change.trim() || !filled.length}>Ask for a change</button>
      </form>
    </section>
  )
}
