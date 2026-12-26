// React shows these values as plain text, never as HTML. That matters here,
// because the text comes from a model.
export default function Findings({ findings }) {
  if (!findings?.length) return <p>No cases found.</p>
  return findings.map(f => (
    <div key={f.subject} className={`finding ${f.verdict}`}>
      <b>{f.subject}: {f.verdict.replace('_', ' ')}</b>
      <div>{f.reason}</div>
      {f.by && <small className="by">Written by {f.by}, accepted by the main agent</small>}
      {f.review && <div className={'reviewed ' + (f.review.agree ? 'yes' : 'no')}><b>{f.review.agree ? 'A reviewer agrees:' : 'A reviewer does not agree:'}</b> {f.review.reason}</div>}
      <details>
        <summary>Checked numbers ({f.evidence.length})</summary>
        {f.evidence.map((e, i) => (
          <div key={i}>
            {e.claim}: {e.value}
            <br />
            <code>{e.sql}</code>
          </div>
        ))}
      </details>
    </div>
  ))
}
