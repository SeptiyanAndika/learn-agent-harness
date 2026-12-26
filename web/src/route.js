// The page lives in the address: #/sessions/abc/graph. So Back, reload and
// links work, and the app needs no router package.
export const PAGES = ['dashboard', 'ask', 'sessions', 'findings', 'schedule', 'llm', 'skills', 'tools', 'memory']

export function parse(hash) {
  const [page, id = '', tab = ''] = hash.replace(/^#\/?/, '').split('/')
  return PAGES.includes(page) ? { page, id, tab } : { page: 'dashboard', id: '', tab: '' }
}

export const link = (...parts) => '#/' + parts.filter(Boolean).join('/')
export const go = (...parts) => { location.hash = link(...parts) }
