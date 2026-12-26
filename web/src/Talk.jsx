import { useState } from 'react'
import { Bot, PenLine, Send, User } from 'lucide-react'
import { link } from './route.js'
import Status from './Status.jsx'
import { label } from './Timeline.jsx'

const Line = ({ kind, children }) => (
  <div className={'line ' + kind}>
    <i>{kind === 'ask' ? <User size={17} /> : <Bot size={17} />}</i>
    <div><b>{kind === 'ask' ? 'You' : 'Agent'}</b>{children}</div>
  </div>
)

// Continue a session: ask more, or ask for the graph. The agent still has the
// whole investigation, with the same read-only tools and the same checks.
export default function Talk({ session, working, onAsk, onDraw }) {
  const [text, setText] = useState('')
  // Comments on the plan belong above the work, so hide them once it is approved.
  const lines = session.steps.slice(session.steps.findLastIndex(s => s.kind === 'plan') + 1).filter(s => ['ask', 'answer', 'error'].includes(s.kind))
  const last = session.steps.findLast(s => s.kind === 'exec')
  const failed = session.status === 'failed'
  const waiting = session.status === 'waiting'
  if (waiting && !lines.length) return null

  async function submit(e) {
    e.preventDefault()
    if (text.trim().length > 1 && await onAsk(text)) setText('')
  }

  return (
    <div className="card talk">
      <div aria-live="polite">
        {session.verdicts && (
          <Line kind="answer">
            <p>{session.verdicts.length ? 'I finished the check. My verdicts:' : 'I finished the check and found no cases.'}</p>
            <ul className="mini">
              {session.verdicts.map(v => <li key={v.subject}><Status is={v.verdict} /> <b>{v.subject}</b></li>)}
            </ul>
            <a href={link('sessions', session.id, 'report')}>Read the reasons and the numbers</a>
          </Line>
        )}
        {failed && <Line kind="error"><p>This run failed, so there is nothing to continue. Start a new one.</p></Line>}
        {lines.map((l, i) => <Line key={i} kind={l.kind}><p>{l.text}</p></Line>)}
        {working && <p className="busy">Working{last ? ': ' + label(last)[0].toLowerCase() : ''}…</p>}
      </div>
      {!failed && !waiting && (
        <form onSubmit={submit}>
          <input value={text} onChange={e => setText(e.target.value)} maxLength={1000} disabled={working}
            aria-label="Your question" placeholder={working ? 'Wait until the agent is done' : 'Ask about this session, e.g. Why did you clear it?'} />
          <button className="primary" disabled={working || text.trim().length < 2}><Send size={16} aria-hidden="true" /> Ask</button>
          {onDraw && <button type="button" disabled={working} onClick={onDraw}><PenLine size={16} aria-hidden="true" /> Draw the graph</button>}
        </form>
      )}
    </div>
  )
}
