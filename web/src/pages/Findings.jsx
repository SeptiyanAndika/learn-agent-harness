import { useState } from 'react'
import { link, parse } from '../route.js'
import { ago, useLoad } from '../useLoad.js'
import Findings from '../Findings.jsx'
import Feedback from '../Feedback.jsx'

const KINDS = { all: 'All', suspicious: 'Suspicious', needs_review: 'Needs review', cleared: 'Cleared' }

export default function FindingsPage({ changed }) {
  const { data, error } = useLoad('/findings', changed)
  const [saved, setSaved] = useState(0)
  const { data: said } = useLoad('/feedback', saved)
  const useful = (said || []).filter(s => s.useful).length
  const { id } = parse(location.hash)
  const kind = Object.hasOwn(KINDS, id) ? id : 'all'
  if (!data) return <p className="dim">{error ? 'Error: ' + error : 'Loading…'}</p>
  const of = k => data.filter(f => k === 'all' || f.verdict === k)
  return (
    <>
      <nav className="tabs" aria-label="Verdict">
        {Object.entries(KINDS).map(([k, name]) => (
          <a key={k} href={link('findings', k === 'all' ? '' : k)} aria-current={kind === k ? 'page' : undefined}>{name} <small>{of(k).length}</small></a>
        ))}
      </nav>
      {said?.length > 0 && <p className="dim answers">Your answers: {useful} useful, {said.length - useful} false alarm{said.length - useful === 1 ? '' : 's'}.</p>}
      {!of(kind).length && <p className="card dim">Nothing here yet.</p>}
      {of(kind).map(f => (
        <div className="card" key={f.session + f.subject}>
          <Findings findings={[f]} />
          {f.verdict !== 'cleared' && <Feedback session={f.session} subject={f.subject} given={said?.find(s => s.session === f.session && s.subject === f.subject)} onSaved={() => setSaved(saved + 1)} />}
          <p className="from dim">{ago(f.started)}, in <a href={link('sessions', f.session)}>{f.title}</a></p>
        </div>
      ))}
    </>
  )
}
