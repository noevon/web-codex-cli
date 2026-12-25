import { atBottom, scrollDown } from './panes.mjs'

const $ = id => document.getElementById(id)

export function bindSettings(narrow, refresh) {
  const defaults = {
    size: narrow ? 13 : 15,
    interval: 1000,
    history: 100,
    wrap: narrow,
  }
  const settings = { ...defaults }
  try {
    Object.assign(settings, JSON.parse(localStorage.getItem('display')))
  } catch { /* Use defaults when storage is unavailable. */ }

  function apply() {
    $('output').style.setProperty('--size', settings.size + 'px')
    $('fontSize').textContent = settings.size + ' px'
    $('smaller').disabled = settings.size <= 10
    $('larger').disabled = settings.size >= 26
    $('output').classList.toggle('wrap', settings.wrap)
    $('interval').value = settings.interval
    $('history').value = settings.history
    $('wrap').checked = settings.wrap
    try { localStorage.setItem('display', JSON.stringify(settings)) } catch {}
  }

  function configure(patch) {
    const bottom = atBottom()
    Object.assign(settings, patch)
    apply()
    if (bottom) scrollDown()
    refresh()
  }

  $('settings').onclick = () => $('preferences').showModal()
  $('closeSettings').onclick = () => $('preferences').close()
  $('smaller').onclick = () => configure({ size: settings.size - 1 })
  $('larger').onclick = () => configure({ size: settings.size + 1 })
  $('interval').onchange = e => configure({ interval: Number(e.target.value) })
  $('history').onchange = e => configure({ history: Number(e.target.value) })
  $('wrap').onchange = e => configure({ wrap: e.target.checked })
  $('reset').onclick = () => configure(defaults)
  return {
    apply,
    get interval() { return settings.interval },
    get history() { return settings.history },
  }
}
