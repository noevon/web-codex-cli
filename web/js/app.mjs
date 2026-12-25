import { createApi, readTab, saveTab } from './api.mjs'
import { setIcon } from './icons.mjs'
import { bindInput } from './input.mjs'
import * as view from './panes.mjs'
import { bindSettings } from './settings.mjs'

const $ = id => document.getElementById(id)
const narrow = matchMedia('(max-width: 880px)')
const workspace = $('workspace')
const api = createApi(disconnect)
const settings = bindSettings(narrow.matches, refresh)
const input = bindInput({ api, notify, selectPane, refresh, scrollDown: view.scrollDown })

let panes = [], initial = true, paused = false
let timer, request, toastTimer, nextRefresh
$('endpoint').textContent = $('address').textContent = location.host

function notify(message) {
  const el = $('toast')
  el.textContent = message
  el.hidden = false
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => el.hidden = true, 2700)
}

function changeIcon(button, name, title) {
  setIcon(button.querySelector('i'), name)
  button.title = title
}

function status(code, label) {
  $('state').dataset.status = code
  $('state').querySelector('b').textContent = label
}

function empty(message, hint) {
  $('emptyTitle').textContent = message
  $('emptyMessage').textContent = hint
  $('empty').hidden = false
}

function stopRefresh() {
  clearTimeout(timer)
  request?.abort()
  request = null
}

function disconnect(message = '') {
  stopRefresh()
  input.reset()
  saveTab('pane', null)
  panes = []
  initial = true
  paused = false
  closeMenu()
  $('preferences').close()
  if (document.fullscreenElement) document.exitFullscreen()
  workspace.classList.remove('opened', 'fullscreen')
  workspace.hidden = true
  $('login').hidden = false
  $('loginError').textContent = message
  $('token').type = 'password'
  changeIcon($('reveal'), 'eye', '显示密钥')
  $('toast').hidden = true
  $('hostname').textContent = 'WezTerm'
  view.clearScreen()
  view.updateList(panes, input.selected, selectPane)
}

function start() {
  $('login').hidden = true
  workspace.hidden = false
  $('token').value = ''
  $('loginError').textContent = ''
  input.setReady(false)
  status('connecting', '连接中')
  showPaused()
  settings.apply()
  refresh()
}

$('reveal').onclick = () => {
  const hide = $('token').type === 'text'
  $('token').type = hide ? 'password' : 'text'
  changeIcon($('reveal'), hide ? 'eye' : 'hide', hide ? '显示密钥' : '隐藏密钥')
}
$('loginForm').onsubmit = async e => {
  e.preventDefault()
  $('connect').disabled = true
  try {
    await api.login($('token').value)
    start()
  } catch (e) {
    $('loginError').textContent = e.message
  } finally {
    $('connect').disabled = false
  }
}
$('logout').onclick = api.logout

function selectPane(id) {
  stopRefresh()
  input.select(id)
  initial = false
  saveTab('pane', id)
  paused = false
  showPaused()
  view.clearScreen()
  view.updateList(panes, id, selectPane)
  workspace.classList.remove('opened')
  const pane = panes.find(p => p.id === id)
  if (pane) view.describe(pane)
  refresh()
}

function displayState(data) {
  panes = data.panes
  $('hostname').textContent = data.host
  status(paused ? 'paused' : 'online', paused ? '已暂停' : '已连接')
  if (initial && panes.length) {
    const last = readTab('pane')
    const target = last != null ? panes.find(p => String(p.id) === last) :
      panes.find(p => p.id === data.preferred) ?? panes.at(-1)
    selectPane(target?.id ?? null)
    return
  }
  view.updateList(panes, input.selected, selectPane)
  const pane = panes.find(p => p.id === input.selected)
  if (pane) {
    view.render(data, pane)
    input.setReady(!paused)
  } else if (input.selected !== null) {
    // Do not silently redirect keystrokes after a pane closes.
    selectPane(null)
  } else if (data.launcher != null && !panes.length) {
    empty('新建终端', '主机上只有运行服务的窗格。新建标签页即可开始。')
    $('retry').textContent = '新建标签页'
    $('retry').onclick = () => $('newTab').click()
    input.allowNewTab(data.launcher)
  } else {
    empty(panes.length ? '请选择终端窗格' : '暂无终端窗格',
      panes.length ? '从窗格列表中选择要操作的终端。' : '在主机上打开 WezTerm 后重试。')
    $('retry').textContent = '刷新窗格'
    $('retry').onclick = refresh
    input.allowNewTab(null)
  }
}

// Coalesce refresh requests while keeping at most one state read in flight.
async function refresh() {
  clearTimeout(timer)
  if (!api.connected || document.hidden) return
  if (request) {
    nextRefresh = true
    return
  }
  const job = new AbortController()
  request = job
  nextRefresh = false
  let delay = settings.interval
  try {
    const data = await api.request('state', {
      id: input.selected, history: settings.history, version: view.version,
    }, job)
    if (request === job) displayState(data)
  } catch (e) {
    if (request !== job || !api.connected || e.name === 'AbortError') return
    status('offline', '重连中')
    input.setReady(false)
    $('retry').textContent = '刷新窗格'
    $('retry').onclick = refresh
    if (!view.version) empty('连接中断', e.message)
    else $('syncInfo').textContent = '画面已暂停 · 正在重连'
    delay = 2500
  } finally {
    if (request === job) {
      request = null
      if (api.connected && !document.hidden && (!paused || nextRefresh)) {
        timer = setTimeout(refresh, nextRefresh ? 0 : delay)
      }
    }
  }
}

function showPaused() {
  const button = $('pause')
  setIcon(button.querySelector('i'), paused ? 'play' : 'pause')
  button.querySelector('span').textContent = paused ? '恢复自动刷新' : '暂停自动刷新'
}
$('pause').onclick = () => {
  paused = !paused
  showPaused()
  clearTimeout(timer)
  if (!paused) return refresh()
  input.setReady(false)
  status('paused', '已暂停')
  notify('自动刷新和输入已暂停')
}
document.onvisibilitychange = () => {
  if (document.hidden) clearTimeout(timer)
  else if (!paused) refresh()
}

$('refresh').onclick = () => {
  refresh()
  $('refresh').querySelector('i').animate([{ transform: 'rotate(0)' }, { transform: 'rotate(360deg)' }], { duration: 400 })
}

$('toggleSidebar').onclick = () => workspace.classList.toggle(narrow.matches ? 'opened' : 'collapsed')
$('shade').onclick = () => workspace.classList.remove('opened')
function closeMenu() {
  $('menu').hidden = true
  $('more').setAttribute('aria-expanded', 'false')
}
$('more').onclick = () => {
  $('menu').hidden = !$('menu').hidden
  $('more').setAttribute('aria-expanded', String(!$('menu').hidden))
}
document.addEventListener('click', e => { if (!$('more').contains(e.target)) closeMenu() })
document.addEventListener('keydown', e => {
  if (e.key === 'Escape') {
    closeMenu()
    workspace.classList.remove('opened')
  }
})
$('copy').onclick = async () => notify(await view.copyOutput())

$('expand').onclick = async () => {
  try {
    if (document.fullscreenElement) await document.exitFullscreen()
    else if (workspace.requestFullscreen) await workspace.requestFullscreen()
    else workspace.classList.toggle('collapsed')
  } catch {
    notify('当前浏览器不支持全屏')
  }
}
document.onfullscreenchange = () => {
  const full = !!document.fullscreenElement
  changeIcon($('expand'), full ? 'shrink' : 'expand', full ? '退出全屏' : '进入全屏')
}

if (api.connected) start()
else $('login').hidden = false
