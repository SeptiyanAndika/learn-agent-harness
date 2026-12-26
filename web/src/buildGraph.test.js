import test from 'node:test'
import assert from 'node:assert/strict'
import { buildGraph, casesOf, meaning } from './buildGraph.js'

const note = (n, isError) => ({ tool: 'note', input: JSON.stringify(n), isError })
const steps = [
  note({ id: 'A-1', kind: 'case', from: '', text: 'Many deposits' }),
  note({ id: 'i1', kind: 'idea', from: 'A-1', text: 'Is it a shop?' }),
  note({ id: 'i2', kind: 'idea', from: 'A-1', text: 'Did the money leave?' }),
  note({ id: 'bad', kind: 'fact', from: 'i1', text: 'Wrong number' }, true),
  note({ id: 'f1', kind: 'fact', from: 'i1', text: 'Deposits', sql: 'SELECT 14', value: 14 }),
  { tool: 'past_findings', input: '{"subject":"A-1"}', output: '["2026-12-01 cleared: a shop"]' },
]
const verdict = { subject: 'A-1', verdict: 'suspicious', reason: 'r', evidence: [{ claim: 'c', sql: 's', value: 1 }] }

test('notes become a graph that ends in the verdict', () => {
  const g = buildGraph({ title: 't', status: 'done', steps, verdicts: [verdict] })
  const kinds = g.boxes.map(b => b.kind).sort()
  assert.deepEqual(kinds, ['case', 'fact', 'idea', 'idea', 'memory', 'start', 'suspicious'])
  assert.deepEqual(g.arrows.at(-1), ['n:f1', 'vn:A-1'])
  assert.equal(new Set(g.boxes.map(b => b.x + ',' + b.y)).size, g.boxes.length) // nothing overlaps
})

test('an idea without a fact is open while the agent works', () => {
  const g = buildGraph({ title: 't', status: 'running', steps })
  assert.deepEqual(g.boxes.filter(b => b.open).map(b => b.id), ['n:i2'])
})

test('without notes, the report is drawn', () => {
  const g = buildGraph({ title: 't', status: 'done', steps: [], verdicts: [verdict] })
  assert.deepEqual(g.boxes.map(b => b.kind), ['start', 'case', 'fact', 'suspicious'])
})

test('a broken or empty session does not crash the page', () => {
  assert.equal(buildGraph({ title: 't', status: 'failed', steps: [{ tool: 'note', input: '{"id":' }] }).boxes.length, 1)
})

test('one case can be shown alone', () => {
  const session = { title: 't', status: 'done', verdicts: [verdict, { ...verdict, subject: 'A-2' }],
    steps: [...steps, note({ id: 'A-2', kind: 'case', from: '', text: 'x' }), note({ id: 'j', kind: 'idea', from: 'A-2', text: 'y' })] }
  assert.deepEqual(casesOf(session), ['A-1', 'A-2'])
  assert.deepEqual(buildGraph(session, 'A-2').boxes.map(b => b.id), ['start', 'n:A-2', 'n:j', 'vn:A-2'])
})

test('with many cases, only the cases and verdicts are drawn', () => {
  const cases = ['A', 'B', 'C', 'D']
  const session = { title: 't', status: 'done', verdicts: cases.map(subject => ({ ...verdict, subject })),
    steps: cases.flatMap(id => [note({ id, kind: 'case', from: '', text: 'x' }), note({ id: 'i' + id, kind: 'idea', from: id, text: 'y' })]) }
  const g = buildGraph(session)
  assert.equal(g.brief, true)
  assert.equal(g.boxes.length, 1 + 4 + 4)
  assert.equal(g.arrows.length, 4 + 4)
  assert.deepEqual(casesOf(session), cases)
  assert.equal(buildGraph(session, 'A').boxes.length, 4)
})

test('every arrow has a meaning', () => {
  const g = buildGraph({ title: 't', status: 'done', steps, verdicts: [verdict] })
  const kind = id => g.boxes.find(b => b.id === id).kind
  assert.deepEqual([...new Set(g.arrows.map(([a, b]) => meaning(kind(a), kind(b))))].sort(), ['found', 'leads to', 'remembers', 'supports', 'tested'])
})
