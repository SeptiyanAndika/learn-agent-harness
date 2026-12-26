// X-App makes the browser refuse this call when another website tries it.
export async function api(method, path) {
  const res = await fetch('/api' + path, { method, headers: { 'X-App': '1' } })
  if (!res.ok) throw new Error((await res.text()).trim())
  return res.json()
}
