import { useState } from 'react'
import { ThumbsDown, ThumbsUp } from 'lucide-react'
import { api } from './api.js'

// Was this message useful? The agent reads the answer next time, as a hint. It
// never turns off the check for this account.
export default function Feedback({ session, subject, given, onSaved }) {
  const [asking, setAsking] = useState(false)
  const [reason, setReason] = useState('')
  const [error, setError] = useState('')

  async function send(useful) {
    setError('')
    try {
      await api('POST', '/feedback', { Session: session, Subject: subject, Useful: useful, Reason: useful ? '' : reason })
      setAsking(false)
      onSaved()
    } catch (e) { setError(e.message) }
  }

  return (
    <div className="feedback">
      {asking ? (
        <form onSubmit={e => { e.preventDefault(); send(false) }}>
          <input type="text" autoFocus value={reason} maxLength={200} aria-label="Why was it a false alarm?"
            placeholder="Why? e.g. school fees, every month" onChange={e => setReason(e.target.value)} />
          <button className="primary">Save</button>
          <button type="button" onClick={() => setAsking(false)}>Cancel</button>
        </form>
      ) : (
        <>
          <button aria-pressed={given?.useful === true} onClick={() => send(true)}><ThumbsUp size={15} aria-hidden="true" /> Useful</button>
          <button aria-pressed={given?.useful === false} onClick={() => { setReason(given?.reason || ''); setAsking(true) }}><ThumbsDown size={15} aria-hidden="true" /> False alarm</button>
          {given?.reason && <span className="dim">“{given.reason}”</span>}
        </>
      )}
      {error && <span role="alert">Error: {error}</span>}
    </div>
  )
}
