import test from 'node:test'
import assert from 'node:assert/strict'
import { link, parse } from './route.js'

test('a link and the address match', () => {
  assert.equal(link('sessions', 'abc', 'graph'), '#/sessions/abc/graph')
  assert.deepEqual(parse('#/sessions/abc/graph'), { page: 'sessions', id: 'abc', tab: 'graph' })
  assert.deepEqual(parse(link('findings')), { page: 'findings', id: '', tab: '' })
})

test('an empty or unknown address opens the dashboard', () => {
  for (const hash of ['', '#', '#/', '#/nope/1', '#/constructor']) assert.equal(parse(hash).page, 'dashboard')
})
