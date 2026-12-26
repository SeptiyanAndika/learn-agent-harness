// Helpers work at the same time, so their steps are mixed. Put each one in its own
// box, at the place where it started.
export function group(steps) {
  const out = []
  const boxes = new Map()
  for (const step of steps) {
    if (!step.by) { out.push(step); continue }
    if (!boxes.has(step.by)) {
      boxes.set(step.by, { name: step.by, steps: [] })
      out.push(boxes.get(step.by))
    }
    boxes.get(step.by).steps.push(step)
  }
  return out
}
