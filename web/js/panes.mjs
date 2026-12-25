import { setIcon } from './icons.mjs'
import { renderScreen } from './screen.mjs'

const $ = id => document.getElementById(id)
const screen = $('screen')
let lastList = ''
let raw = '', plain = '', cursor = ''
export let version = ''

function title(p) {
  const name = p.tabTitle || p.title
  if (/^(?:powershell|pwsh)(\.exe)?$/i.test(name)) return 'PowerShell'
  if (/^cmd(\.exe)?$/i.test(name)) return '命令提示符'
  return name || 'WezTerm'
}
function path(p) {
  return p.cwd || p.workspace || '窗口 ' + p.windowId
}

export function updateList(panes, selected, selectPane) {
  const signature = JSON.stringify([selected, panes.map(p => [p.id, p.windowId, p.tabId, title(p), path(p)])])
  if (lastList === signature) return
  lastList = signature
  $('count').textContent = panes.length
  $('panes').replaceChildren(...panes.map(p => {
    const button = document.createElement('button')
    button.className = 'pane'
    button.setAttribute('aria-current', String(p.id === selected))
    button.title = '窗口 ' + p.windowId + ' · 标签 ' + p.tabId + ' · ' + path(p)
    const icon = document.createElement('i')
    setIcon(icon, 'terminal')
    const identity = document.createElement('span')
    identity.className = 'identity'
    const name = document.createElement('strong')
    const cwd = document.createElement('small')
    name.textContent = title(p)
    cwd.textContent = path(p)
    identity.append(name, cwd)
    const id = document.createElement('span')
    id.className = 'number'
    id.textContent = '#' + p.id
    button.append(icon, identity, id)
    button.onclick = () => selectPane(p.id)
    return button
  }))
  $('panes').querySelector('[aria-current=true]')?.scrollIntoView({block: 'nearest'})
}

export function describe(pane) {
  $('paneId').textContent = '#' + pane.id
  $('paneTitle').textContent = title(pane)
  $('cwd').title = $('cwd').textContent = path(pane)
  $('dimensions').textContent = pane.cols + ' × ' + pane.rows
  $('menu').querySelector('[data-action=zoom] span').textContent = pane.zoomed ? '还原主机窗格' : '在主机放大窗格'
}

export function atBottom() {
  return screen.scrollHeight - screen.scrollTop - screen.clientHeight < 26
}

export function scrollDown() {
  screen.scrollTop = screen.scrollHeight
  $('follow').hidden = true
}
screen.onscroll = () => { $('follow').hidden = atBottom() }
$('follow').onclick = scrollDown

export function render(data, pane) {
  describe(pane)
  const pos = [pane.cursorX, pane.cursorY, pane.cursorVisible, pane.rows, pane.cols].join(',')
  if ('text' in data || pos !== cursor) {
    const follow = !version || atBottom()
    cursor = pos
    raw = data.text ?? raw
    version = data.version
    plain = renderScreen($('output'), raw, pane)
    $('copy').disabled = !plain
    if (follow) scrollDown()
  }
  $('empty').hidden = true
  $('syncInfo').textContent = '窗口 ' + pane.windowId + '  /  标签 ' + pane.tabId + '  ·  ' + new Date().toTimeString().slice(0, 8)
}

export function clearScreen() {
  raw = plain = cursor = version = ''
  $('output').replaceChildren()
  $('paneTitle').textContent = 'WezTerm'
  $('paneId').textContent = $('dimensions').textContent = $('syncInfo').textContent = ''
  $('cwd').textContent = $('cwd').title = ''
  $('empty').hidden = $('follow').hidden = true
  $('copy').disabled = true
  $('retry').textContent = '刷新窗格'
  screen.scrollTo(0, 0)
}

export async function copyOutput() {
  try {
    await navigator.clipboard.writeText(plain)
    return '已复制终端输出'
  } catch {
    getSelection().selectAllChildren($('output'))
    return '已选中输出，请手动复制'
  }
}
