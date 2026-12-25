// Keep credentials scoped to this tab. With storage blocked they live only in memory.
export function readTab(key) {
  try { return sessionStorage.getItem(key) } catch { return null }
}

export function saveTab(key, value) {
  try {
    if (value == null) sessionStorage.removeItem(key)
    else sessionStorage.setItem(key, value)
  } catch {}
}

export function createApi(onDisconnect) {
  let session = readTab('session')

  function disconnect(message) {
    session = null
    saveTab('session', null)
    onDisconnect(message)
  }

  async function request(path, data = {}, controller = new AbortController()) {
    const headers = { 'Content-Type': 'application/json' }
    const auth = session
    if (auth) headers.Authorization = 'Bearer ' + auth
    const timeout = setTimeout(() => controller.abort('timeout'), 13000)
    let res, body
    try {
      res = await fetch('/api/' + path, {
        method: 'POST',
        headers,
        body: JSON.stringify(data),
        signal: controller.signal,
        credentials: 'omit',
        redirect: 'error',
      })
      body = await res.json()
    } catch (e) {
      if (controller.signal.reason === 'timeout') throw Error('主机响应超时')
      if (e.name === 'AbortError') throw e
      throw Error('无法连接主机，请检查网络和服务')
    } finally {
      clearTimeout(timeout)
    }
    if (!res.ok) {
      // A delayed response from an earlier login cannot end the new session.
      if (res.status === 401 && auth && auth === session) disconnect(body.error)
      throw Error(body.error || '请求失败')
    }
    return body
  }

  return {
    get connected() { return Boolean(session) },
    request,
    async login(token) {
      const result = await request('login', { token })
      session = result.session
      saveTab('session', session)
    },
    logout() {
      request('logout').catch(() => {})
      disconnect()
    },
  }
}
