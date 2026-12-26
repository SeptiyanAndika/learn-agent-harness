import { group } from './group.js'

// What the agent did, in plain words. The input is model output, so we read it
// carefully and React shows every value as text, never as HTML.
export function label(step) {
  let input = {}
  try { input = JSON.parse(step.input || '{}') } catch {}
  switch (step.tool) {
    case 'load_skill': return ['Loaded skill', input.name]
    case 'describe_table': return ['Looked at table', input.table]
    case 'run_rule': return ['Ran a saved SQL rule', input.name]
    case 'run_sql': return ['Wrote and ran SQL', input.sql]
    case 'run_cli': return ['Ran a command', input.command]
    case 'past_findings': return ['Checked memory', input.subject]
    case 'read_notes': return ['Read what the customer wrote', input.account]
    case 'ask_helpers': return [step.isError ? 'Helpers: sent back' : step.output?.startsWith('These cases are now in the shared report') ? 'The helpers wrote their part of the report' : 'The helpers answered', '']
    case 'write_findings': return [step.isError ? 'Findings: sent back' : 'Wrote into the shared report', Array.isArray(input.findings) ? input.findings.map(f => f?.subject).join(' · ') : '']
    case 'check_later': return [step.isError ? 'Second look: refused' : `Wants to look again in ${input.minutes} minutes`, input.why]
    case 'note': return [step.isError ? 'Note: sent back' : `Noted a${input.kind === 'idea' ? 'n' : ''} ${input.kind}`, input.text]
    case 'request_hold': return ['Asked to hold an account', input.account]
    case 'ask_person': return [step.isError ? 'Questions: sent back' : 'Asked you', Array.isArray(input.questions) ? input.questions.map(q => q?.text).join(' · ') : '']
    case 'submit_plan': return ['Wrote a plan', Array.isArray(input.steps) ? input.steps.join(' · ') : '']
    case 'finish_step': return [step.isError ? 'Step: sent back' : `${input.status === 'skipped' ? 'Skipped' : 'Finished'} step ${input.step}`, input.why]
    case 'submit_review': return [step.isError ? 'Its answer: sent back' : input.agree ? 'It agrees' : 'It does not agree', input.reason]
    case 'submit_report': return [step.isError ? 'Report: sent back' : 'Report: accepted', '']
    default: return [step.tool, step.input]
  }
}

const SAID = { task: 'The task', ask: 'You asked', plan: 'You approved the plan', answer: 'The agent answered', error: 'No answer' }

function Steps({ steps, children }) {
  return (
      <ol>
        {group(steps).map((step, i) => {
          if (step.name) {
            return (
              <li key={i} className="helper">
                <details>
                  <summary><b>{step.name}</b> <span className="ms">{step.steps.length} steps</span></summary>
                  <Steps steps={step.steps.map(s => ({ ...s, by: '' }))} />
                </details>
              </li>
            )
          }
          if (step.kind === 'think') {
            return <li key={i} className="think"><b>Thinking</b><p>{step.text}</p></li>
          }
          if (step.kind === 'guard') {
            return <li key={i} className="guard"><b>Guardrail</b><p>{step.text}</p></li>
          }
          if (SAID[step.kind]) {
            return <li key={i} className="think"><b>{SAID[step.kind]}</b><p>{step.text}</p></li>
          }
          const [what, detail] = label(step)
          const bad = step.isError && step.tool !== 'submit_report'
          return (
            <li key={i} className={'exec' + (step.isError ? ' bad' : '') + (step.tool === 'submit_report' ? ' review' : '')}>
              <b>{what}</b>
              {step.millis > 0 && <span className="ms">{step.millis} ms</span>}
              {detail && <code>{detail}</code>}
              {step.output && (
                <details>
                  <summary>{bad ? 'Error' : 'Result'}</summary>
                  <pre>{step.output}</pre>
                </details>
              )}
            </li>
          )
        })}
        {children}
      </ol>
  )
}

export default function Timeline({ session }) {
  return (
    <div className="card timeline">
      <Steps steps={session.steps}>
        {session.status === 'running' && <li className="running"><b>Working…</b></li>}
      </Steps>
    </div>
  )
}
