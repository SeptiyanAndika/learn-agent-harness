import { lazy, Suspense, useEffect, useState } from 'react'
import { ArrowLeft, Brain } from 'lucide-react'
import { api } from './api.js'
import { go, link } from './route.js'
import Findings from './Findings.jsx'
import Plan from './Plan.jsx'
import Questions from './Questions.jsx'
import Status from './Status.jsx'
import Talk from './Talk.jsx'
import Timeline from './Timeline.jsx'

// Loaded only when someone opens a graph, so the page stays small.
const Graph = lazy(() => import('./Graph.jsx'))
const TABS = { chat: 'Chat', steps: 'Steps', graph: 'Graph', report: 'Report' }
const DRAW = 'Draw the graph of this investigation.'

// One session. "now" is its short version from the list, which is always fresh.
export default function Session({ id, tab, now, loaded, model, button, onAsked }) {
  const [full, setFull] = useState(null)
  const [error, setError] = useState('')
  const [sent, setSent] = useState(0) // steps when the question was sent, so the box locks at once
  const view = Object.hasOwn(TABS, tab) ? tab : 'chat'

  // Load all steps only when the session changed.
  const fresh = full != null && full.status === now?.status && full.count === now?.count
  useEffect(() => {
    if (!now || fresh) return
    let stale = false
    api('GET', '/sessions/' + id).then(s => { if (!stale) setFull(s) }, () => {})
    return () => { stale = true }
  }, [id, fresh, now?.status, now?.count])

  if (!now || !full) {
    return (
      <>
        <header><div className="top">{button}<h1>Session</h1></div></header>
        <div className="body"><p className="dim">{loaded && !now ? <>This session is gone. <a href={link('sessions')}>See all sessions</a></> : 'Loading the session…'}</p></div>
      </>
    )
  }
  const working = full.status === 'running' || sent === full.steps.length
  const drawn = full.steps.some(s => s.tool === 'note' && !s.isError)

  async function ask(question) {
    setError('')
    try {
      await api('POST', `/sessions/${id}/ask`, { Question: question })
      setSent(full.steps.length)
      onAsked()
      return true
    } catch (e) { setError(e.message); return false }
  }
  // Send what the person decided: answers to questions, or a word about the plan.
  async function decide(what, body) {
    setError('')
    try {
      await api('POST', `/sessions/${id}/${what}`, body)
      setSent(full.steps.length)
      onAsked()
    } catch (e) { setError(e.message) }
  }
  const waiting = full.status === 'waiting'
  const canDraw = !drawn && !waiting && full.status !== 'failed'
  const draw = async () => { if (await ask(DRAW)) go('sessions', id, 'graph') }

  return (
    <>
      <header>
        <div className="top">
          {button}
          <a className="icon" href={link('sessions')} aria-label="All sessions"><ArrowLeft size={20} /></a>
          <h1>{full.title}</h1>
          <code>{id}</code>
          {model && <span className="pill"><Brain size={16} aria-hidden="true" /> {model}</span>}
          <Status is={working ? 'running' : full.status} />
        </div>
        <nav className="tabs" aria-label="Session">
          {Object.entries(TABS).map(([t, name]) => (
            <a key={t} href={link('sessions', id, t)} aria-current={view === t ? 'page' : undefined}>{name}</a>
          ))}
        </nav>
      </header>
      <div className="body">
        {error && <p role="alert" className="alert">Error: {error}</p>}
        <div hidden={view !== 'chat'}>{/* hidden, not removed, so a half-typed question stays */}
          {full.plan && <Plan key={waiting + full.plan.steps.map(s => s.text).join()} plan={full.plan} waiting={waiting} busy={working} onAnswer={body => decide('plan', body)} />}
          {waiting && !full.plan && full.questions && <Questions questions={full.questions} busy={working} onAnswer={a => decide('answers', { Answers: a })} />}
          <Talk session={full} working={working} onAsk={ask} onDraw={canDraw ? draw : null} />
        </div>
        {view === 'steps' && <Timeline session={full} />}
        {view === 'graph' && (
          <Suspense fallback={<p className="dim">Loading the graph…</p>}>
            <Graph session={full} working={working} onDraw={canDraw ? draw : null} />
          </Suspense>
        )}
        {view === 'report' && (
          <div className="card">
            {full.verdicts ? <Findings findings={full.verdicts} />
              : <p className="dim">{working ? 'The report comes when the agent is done.' : waiting ? 'The agent is waiting for you in the Chat tab.' : full.status === 'failed' ? 'This run failed, so there is no report.' : 'No cases found.'}</p>}
          </div>
        )}
      </div>
    </>
  )
}
