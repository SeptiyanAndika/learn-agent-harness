// X-App makes the browser refuse this call when another website tries it.
export async function api(method, path, body) {
  const res = await fetch('/api' + path, {
    method,
    headers: { 'X-App': '1', ...(body && { 'Content-Type': 'application/json' }) },
    body: body && JSON.stringify(body),
  })
  if (!res.ok) throw new Error((await res.text()).trim())
  return res.json()
}
