import { useEffect, useState } from 'react'
import { api } from './api.js'

// Loads one path, and again when "when" changes. It keeps the old data meanwhile.
export function useLoad(path, when) {
  const [state, setState] = useState({ data: null, error: '' })
  useEffect(() => {
    let stale = false
    api('GET', path).then(
      data => { if (!stale) setState({ data, error: '' }) },
      err => { if (!stale) setState(old => ({ ...old, error: err.message })) },
    )
    return () => { stale = true }
  }, [path, when])
  return state
}

export function ago(iso) {
  const s = Math.max(0, Math.round((Date.now() - new Date(iso)) / 1000))
  if (s < 60) return s + 's ago'
  if (s < 3600) return Math.round(s / 60) + 'm ago'
  if (s < 86400) return Math.round(s / 3600) + 'h ago'
  return Math.round(s / 86400) + 'd ago'
}
