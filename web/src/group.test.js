import test from 'node:test'
import assert from 'node:assert/strict'
import { group } from './group.js'
import { buildGraph } from './buildGraph.js'

const steps = [
  { tool: 'load_skill' },
  { by: 'Helper 1', kind: 'task' }, { by: 'Helper 2', kind: 'task' },
  { by: 'Helper 1', tool: 'run_sql' }, { by: 'Helper 2', tool: 'run_sql' }, { by: 'Helper 1', tool: 'load_skill' },
  { tool: 'ask_helpers' },
]

test('mixed steps become one box for each helper', () => {
  const g = group(steps)
  assert.deepEqual(g.map(s => s.name || s.tool), ['load_skill', 'Helper 1', 'Helper 2', 'ask_helpers'])
  assert.deepEqual(g[1].steps.map(s => s.tool || s.kind), ['task', 'run_sql', 'load_skill'])
})

test('the graph does not draw what a helper did', () => {
  const note = { by: 'Helper 1', tool: 'note', input: '{"id":"A-1","kind":"case","from":"","text":"x"}' }
  assert.equal(buildGraph({ title: 't', status: 'done', steps: [note] }).boxes.length, 1)
})
