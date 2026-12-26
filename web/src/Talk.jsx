import { useState } from 'react'
import { api } from './api.js'

const DRAW = 'Draw the graph of this investigation.'

// Continue a session: ask more, or ask for the graph. The agent still has the
// whole investigation, with the same read-only tools and the same checks.
export default function Talk({ session, onAsked, onDraw }) {
  const [text, setText] = useState('')
  const [error, setError] = useState('')
  const lines = session.steps.filter(s => ['ask', 'answer', 'error'].includes(s.kind))
  const [sent, setSent] = useState(0) // steps when the question was sent, so the box locks at once
  const working = session.status === 'running' || sent === session.steps.length
  const drawn = session.steps.some(s => s.tool === 'note' && !s.isError)

  async function send(question) {
    setError('')
    try {
      await api('POST', `/sessions/${session.id}/ask`, { Question: question })
      setText('')
      setSent(session.steps.length)
      if (question === DRAW) onDraw()
      onAsked()
    } catch (e) { setError(e.message) }
  }

  if (session.status === 'failed' || (working && !lines.length)) return null
  return (
    <div className="talk">
      <h3>Continue with the agent</h3>
      <div aria-live="polite">
        {lines.map((l, i) => (
          <div key={i} className={'line ' + l.kind}>
            <b>{l.kind === 'ask' ? 'You' : 'Agent'}</b>
            <p>{l.text}</p>
          </div>
        ))}
        {working && <p className="dim">The agent is working…</p>}
      </div>
      <form onSubmit={e => { e.preventDefault(); if (text.trim().length > 1) send(text) }}>
        <input value={text} onChange={e => setText(e.target.value)} maxLength={1000} disabled={working}
          aria-label="Your question" placeholder="Ask about this session, e.g. Why did you clear it?" />
        <button disabled={working || text.trim().length < 2}>Ask</button>
        {!drawn && <button type="button" className="plain" disabled={working} onClick={() => send(DRAW)}>Draw the graph</button>}
      </form>
      {error && <p role="alert">Error: {error}</p>}
    </div>
  )
}
