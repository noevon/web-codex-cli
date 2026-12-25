import test from 'node:test'
import assert from 'node:assert/strict'
import { bindInput } from '../web/js/input.mjs'

function setup(t, request) {
  const enter = { dataset: { key: 'enter' } }
  const newTab = { dataset: { action: 'tab' } }
  const elements = { command: { style: {} }, screen: { blur() {} }, newTab }
  globalThis.document = {
    getElementById: id => elements[id] ??= {},
    querySelectorAll: selector => selector === '[data-key]' ? [enter] : [newTab],
  }
  t.after(() => { delete globalThis.document })
  const input = bindInput({
    api: { connected: true, request },
    notify() {}, refresh() {}, selectPane: id => input.select(id),
  })
  return { input, enter, ...elements }
}

test('switching panes drops queued writes, keeps drafts and accepts pane zero', async t => {
  const calls = []
  let finish
  const delay = new Promise(resolve => { finish = resolve })
  const { input, command, enter } = setup(t, async (route, args) => {
    calls.push({ route, ...args })
    await delay
  })
  input.select(0)
  input.setReady(true)
  command.value = 'draft'
  const first = enter.onclick()
  await Promise.resolve()
  const queued = enter.onclick()
  input.select(1)
  input.setReady(true)
  assert.equal(command.value, '')
  finish()
  await Promise.all([first, queued])
  assert.deepEqual(calls, [{ route: 'input', id: 0, mode: 'raw', text: '\r' }])
  input.select(0)
  assert.equal(command.value, 'draft')
  input.reset()
  input.select(0)
  assert.equal(command.value, '')
})

test('a failed write discards later queued keys without retry', async t => {
  let count = 0
  const { input, enter } = setup(t, async () => {
    count++
    throw Error('connection failed')
  })
  input.select(1)
  input.setReady(true)
  await Promise.all([enter.onclick(), enter.onclick()])
  assert.equal(count, 1)
})

test('a launcher alone permits a new tab but no direct input', async t => {
  const calls = []
  const { input, newTab, enter } = setup(t, async (route, args) => {
    calls.push({ route, ...args })
    return { id: 2 }
  })
  input.setReady(false)
  input.allowNewTab(0)
  await enter.onclick()
  await newTab.onclick()
  assert.deepEqual(calls, [{ route: 'action', id: 0, action: 'tab' }])
  assert.equal(input.selected, 2)
})
