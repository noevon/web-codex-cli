import test from 'node:test'
import assert from 'node:assert/strict'
import { createApi } from '../web/js/api.mjs'

test('an expired response only disconnects the session that sent it', async t => {
  const sessions = ['old', 'current']
  const expired = () => Response.json({ error: 'expired' }, { status: 401 })
  let release
  t.mock.method(globalThis, 'fetch', async (path, { headers, credentials, redirect }) => {
    assert.equal(credentials, 'omit')
    assert.equal(redirect, 'error')
    if (path === '/api/login') return Response.json({ session: sessions.shift() })
    if (path === '/api/logout') return Response.json({})
    if (headers.Authorization === 'Bearer old') {
      return new Promise(resolve => { release = () => resolve(expired()) })
    }
    assert.equal(headers.Authorization, 'Bearer current')
    return expired()
  })

  const events = []
  const api = createApi(reason => events.push(reason))
  await api.login('key')
  const first = api.request('state')
  api.logout()
  await api.login('key')
  release()
  await assert.rejects(first, /expired/)
  assert.equal(api.connected, true)
  await assert.rejects(api.request('state'), /expired/)
  assert.equal(api.connected, false)
  assert.deepEqual(events, [undefined, 'expired'])
})
