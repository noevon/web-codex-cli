const $ = id => document.getElementById(id)

const shortcuts = {
  interrupt: '\x03', clear: '\x0c', esc: '\x1b', tab: '\t', backspace: '\x7f', enter: '\r',
  up: '\x1b[A', down: '\x1b[B', right: '\x1b[C', left: '\x1b[D',
}
const special = {
  Enter: shortcuts.enter, Tab: shortcuts.tab, Escape: shortcuts.esc, Backspace: shortcuts.backspace,
  ArrowUp: shortcuts.up, ArrowDown: shortcuts.down, ArrowLeft: shortcuts.left, ArrowRight: shortcuts.right,
  Delete: '\x1b[3~', Home: '\x1b[H', End: '\x1b[F', PageUp: '\x1b[5~', PageDown: '\x1b[6~',
}

export function bindInput({ api, notify, selectPane, refresh, scrollDown }) {
  const screen = $('screen')
  const command = $('command')
  const actions = document.querySelectorAll('[data-action]')
  const keys = document.querySelectorAll('[data-key]')
  const drafts = new Map()
  let selected = null, launcher = null
  let ready = false, generation = 0
  let batch, batchTimer
  let queue = Promise.resolve()

  function setReady(enabled) {
    if (ready && !enabled) generation++
    ready = enabled
    launcher = null
    for (const button of [...actions, ...keys, $('paste'), $('send')]) button.disabled = !enabled
    command.disabled = !enabled
    screen.tabIndex = enabled ? 0 : -1
    if (!enabled) screen.blur()
  }

  // With only the service pane open we can create a tab, but never send it text.
  function allowNewTab(id) {
    launcher = id
    $('newTab').disabled = id == null
  }

  function select(id) {
    if (selected !== null) drafts.set(selected, command.value)
    generation++
    setReady(false)
    selected = id
    command.value = drafts.get(id) || ''
    resizeInput()
  }

  function reset() {
    select(null)
    drafts.clear()
  }

  // Check the generation again when a queued write starts. Switching panes,
  // disconnecting or failing a write invalidates any input still in the queue.
  function write(route, data) {
    const newTab = route === 'action' && data.action === 'tab' && launcher != null
    const id = newTab ? launcher : selected
    const current = generation
    const pending = queue.then(async () => {
      if ((!ready && !newTab) || id == null || current !== generation) return
      try {
        const result = await api.request(route, { id, ...data })
        if (generation !== current) return true
        if (route === 'action' && result.id !== id) selectPane(result.id)
        else refresh()
        return true
      } catch (e) {
        if (generation === current && api.connected) {
          generation++
          notify(e.message + '，未自动重试')
          refresh()
        }
      }
    })
    queue = pending.catch(() => {})
    return pending
  }

  function resizeInput() {
    command.style.height = 'auto'
    command.style.height = command.scrollHeight + 'px'
  }
  command.oninput = resizeInput
  async function submit(mode) {
    if (!ready) return
    const value = command.value
    if (mode === 'paste' && !value) return notify('请先输入要发送的文本')
    if (value.includes('\n') && !confirm('将多行文本发送到窗格 #' + selected + '，其中的命令可能立即执行。确定发送？')) return
    const id = selected
    command.value = ''
    resizeInput()
    scrollDown()
    command.focus({ preventScroll: true })
    const ok = await write('input', value ? { mode, text: value } : { mode: 'raw', text: '\r' })
    if (!ok && selected === id && !command.value) {
      command.value = value
      resizeInput()
    }
  }
  $('compose').onsubmit = e => { e.preventDefault(); submit('run') }
  $('paste').onclick = () => submit('paste')
  command.onkeydown = e => {
    if (e.isComposing || e.keyCode === 229) return
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      if (!e.repeat) submit(e.altKey ? 'paste' : 'run')
    }
  }

  for (const key of keys) key.onclick = () => write('input', { mode: 'raw', text: shortcuts[key.dataset.key] })
  for (const btn of actions) btn.onclick = () => write('action', { action: btn.dataset.action })

  // Batch adjacent desktop keystrokes so typing does not spawn a CLI per letter.
  function flush() {
    clearTimeout(batchTimer)
    if (batch && generation === batch.generation && ready) write('input', { mode: 'raw', text: batch.text })
    batch = null
  }
  screen.onkeydown = e => {
    if (!ready || e.isComposing || e.metaKey || e.altKey) return
    if (e.key === 'Tab' && e.shiftKey) {
      e.preventDefault()
      command.focus()
      return
    }
    let text = special[e.key]
    if (e.ctrlKey) {
      if (e.shiftKey || e.key === 'v' || (e.key === 'c' && !getSelection().isCollapsed)) return
      if (!/^[a-z]$/i.test(e.key)) return
      text = String.fromCharCode(e.key.toUpperCase().charCodeAt(0) - 64)
    } else if (!text && e.key.length === 1) text = e.key
    if (!text) return
    e.preventDefault()
    if (!batch || batch.generation !== generation) {
      batch = { text: '', generation }
      batchTimer = setTimeout(flush, 50)
    }
    batch.text += text
    if (text === '\r') flush()
  }
  screen.onfocus = () => { $('directHint').hidden = !ready }
  screen.onblur = () => { flush(); $('directHint').hidden = true }
  screen.onpaste = e => {
    e.preventDefault()
    if (!ready) return
    command.setRangeText(e.clipboardData.getData('text/plain'), command.selectionStart, command.selectionEnd, 'end')
    resizeInput()
    command.focus()
    notify('已粘贴到输入框，请确认后发送')
  }

  return {
    get selected() { return selected },
    setReady,
    allowNewTab,
    select,
    reset,
  }
}
