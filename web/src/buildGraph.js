// Turns one session into boxes and arrows. No React here, so it is easy to test.
const COLUMN = 310
const ROW = 104
const MANY = 3
const DETAIL = new Set(['idea', 'fact', 'memory'])

const read = text => { try { return JSON.parse(text) } catch { return null } }

// only: the subject of one case, or empty for all of them.
export function buildGraph(session, only = '') {
  const boxes = new Map()
  const arrows = []
  const skip = subject => only && subject && subject !== only
  const add = (id, from, box) => {
    boxes.set(id, { id, children: [], ...box })
    if (from) {
      boxes.get(from).children.push(id)
      arrows.push([from, id])
    }
  }
  add('start', null, { kind: 'start', text: session.title })
  const steps = session.steps.filter(s => !s.by) // the graph shows the main agent, not its helpers

  // The notes the harness accepted, in the order the agent made them.
  for (const step of steps) {
    if (step.tool !== 'note' || step.isError) continue
    const note = read(step.input)
    const from = note?.kind === 'case' ? 'start' : 'n:' + note?.from
    if (!note || !boxes.has(from) || skip(note.kind === 'case' && note.id)) continue
    const { kind, text, sql, value } = note
    add('n:' + note.id, from, kind === 'case' ? { kind, text: note.id, more: text } : { kind, text, sql, value })
  }

  // What the agent remembered about a case.
  for (const step of steps) {
    if (step.tool !== 'past_findings' || step.isError) continue
    const id = 'n:' + read(step.input)?.subject
    const past = read(step.output)
    if (boxes.has(id) && past?.length && !boxes.has('m' + id)) {
      add('m' + id, id, { kind: 'memory', text: past.at(-1) })
    }
  }

  for (const f of session.verdicts || []) {
    if (skip(f.subject)) continue
    const id = 'n:' + f.subject
    if (!boxes.has(id)) { // the agent drew nothing, so use the evidence in its report
      add(id, 'start', { kind: 'case', text: f.subject })
      f.evidence.forEach((e, i) => add(`${id}/${i}`, id, { kind: 'fact', text: e.claim, sql: e.sql, value: e.value }))
    }
    const facts = under(boxes, id).filter(b => b.kind === 'fact')
    const last = facts.filter(b => !b.children.length)
    boxes.set('v' + id, { id: 'v' + id, kind: f.verdict, text: f.reason, children: [], after: id })
    for (const b of last.length ? last : [boxes.get(id)]) arrows.push([b.id, 'v' + id])
  }

  // Many cases at once: show only the way from each case to its verdict.
  const cases = [...boxes.values()].filter(b => b.kind === 'case')
  if (cases.length > MANY) {
    for (const b of boxes.values()) if (DETAIL.has(b.kind)) boxes.delete(b.id)
    for (const c of cases) c.children = []
    const kept = arrows.filter(([from, to]) => boxes.has(from) && boxes.has(to))
    for (const b of boxes.values()) if (b.after && !kept.some(a => a[1] === b.id)) kept.push([b.after, b.id])
    arrows.splice(0, arrows.length, ...kept)
  }

  for (const b of boxes.values()) {
    b.open = b.kind === 'idea' && !b.children.length && session.status === 'running'
  }
  place(boxes)
  return { boxes: [...boxes.values()], arrows, brief: cases.length > MANY }
}

// What an arrow means, from the kinds of the two boxes it connects.
export function meaning(from, to) {
  if (to === 'case') return 'leads to'
  if (to === 'idea') return from === 'fact' ? 'raised' : 'tested'
  if (to === 'fact') return 'found'
  if (to === 'memory') return 'remembers'
  return from === 'case' ? 'verdict' : 'supports'
}

// The subjects of all cases, for the buttons above the graph.
export function casesOf(session) {
  return buildGraph(session).boxes.filter(b => b.kind === 'case').map(b => b.text)
}

function under(boxes, id) {
  return boxes.get(id).children.flatMap(c => [boxes.get(c), ...under(boxes, c)])
}

// Each step goes one column to the right. A parent sits in the middle of its children.
function place(boxes) {
  let row = 0
  const visit = (id, column) => {
    const b = boxes.get(id)
    b.x = column * COLUMN
    if (!b.children.length) b.y = row++ * ROW
    else {
      const ys = b.children.map(c => visit(c, column + 1))
      b.y = (ys[0] + ys.at(-1)) / 2
    }
    return b.y
  }
  visit('start', 0)
  const right = Math.max(...[...boxes.values()].map(b => b.x || 0)) + COLUMN
  for (const b of boxes.values()) {
    if (b.after) { b.x = right; b.y = boxes.get(b.after).y }
  }
}
