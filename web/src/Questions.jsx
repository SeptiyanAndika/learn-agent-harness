import { useState } from 'react'
import { Send } from 'lucide-react'

const OTHER = -1

// What the agent wants to know before it plans. An answer only helps the plan:
// the data stays locked until a person approves that plan.
export default function Questions({ questions, busy, onAnswer }) {
  const [picked, setPicked] = useState({}) // question → option, or OTHER
  const [typed, setTyped] = useState({})
  const answers = questions.map((q, i) => (picked[i] === OTHER ? (typed[i] || '').trim() : q.options[picked[i]] || ''))
  const pick = (i, o) => setPicked({ ...picked, [i]: o })

  return (
    <form className="card plan questions" onSubmit={e => { e.preventDefault(); onAnswer(answers) }}>
      <h2>{questions.length > 1 ? `The agent has ${questions.length} questions` : 'The agent has a question'}</h2>
      <p className="dim">Your answers help it plan. It still cannot read your data. Leave a question open, and the agent decides.</p>
      {questions.map((q, i) => (
        <fieldset key={i}>
          <legend>{q.text}</legend>
          {q.options.map((o, j) => (
            <label key={j}><input type="radio" name={'q' + i} checked={picked[i] === j} onChange={() => pick(i, j)} /> {o}</label>
          ))}
          <label><input type="radio" name={'q' + i} checked={picked[i] === OTHER} onChange={() => pick(i, OTHER)} /> Something else
            <input type="text" value={typed[i] || ''} maxLength={300} placeholder="e.g. only account A-1001" aria-label={'Your own answer: ' + q.text}
              onFocus={() => pick(i, OTHER)} onChange={e => setTyped({ ...typed, [i]: e.target.value })} /></label>
        </fieldset>
      ))}
      <div className="planrow">
        <button type="button" disabled={busy} onClick={() => onAnswer(questions.map(() => ''))}>Skip, you decide</button>
        <button className="primary" disabled={busy || !answers.some(Boolean)}><Send size={16} aria-hidden="true" /> Send answers</button>
      </div>
    </form>
  )
}
