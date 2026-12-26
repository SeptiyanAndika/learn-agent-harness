const NAMES = { running: 'Working', done: 'Done', failed: 'Failed', waiting: 'Waiting for you', suspicious: 'Suspicious', cleared: 'Cleared', needs_review: 'Needs review' }

// One small coloured label, for a run or for a verdict.
export default function Status({ is, children }) {
  return <span className={'status ' + is}>{NAMES[is] || is}{children}</span>
}
