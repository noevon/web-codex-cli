// WezTerm sends snapshots. Only interpret SGR attributes, never terminal
// commands, links, clipboard sequences or markup embedded in the output.
const controls = /(?:\x1b[\]PX^_]|[\x90\x98\x9d-\x9f])[\s\S]*?(?:\x07|\x1b\\|\x9c|$)|(?:\x1b\[|\x9b)([\d;:]*m)|(?:\x1b\[|\x9b)[0-?]*[ -/]*[@-~]|\x1b[ -/]*[0-~]|[\x00-\x08\x0b-\x1f\x7f-\x9f]/g
const sgr = /\x1b\[([\d;:]*)m/g
const palette = [
  '#252531', '#ef7384', '#71d6a1', '#e9c46e', '#7fa6fa', '#bf94ee', '#68ced6', '#d3d2e1',
  '#8e8da3', '#ff94a0', '#93e9b4', '#ffda89', '#a3c4ff', '#dbb1ff', '#8ae4ee', '#fafaff',
]

function indexed(n) {
  if (n < 16) return palette[n]
  if (n < 232) {
    const levels = [0, 95, 135, 175, 215, 255]
    return [36, 6, 1].map(step => levels[Math.floor((n - 16) / step) % 6])
  }
  if (n <= 255) return Array(3).fill(8 + (n - 232) * 10)
}

function attributes(state, params) {
  const fields = params.split(';')
  for (let i = 0; i < fields.length; i++) {
    const [code, ...values] = fields[i].split(':').map(Number)
    if (code === 0) state = {}
    else if (code === 1 || code === 22) state.fontWeight = code === 1 ? 'bold' : ''
    else if (code === 3 || code === 23) state.fontStyle = code === 3 ? 'italic' : ''
    else if (code === 4 || code === 24) state.underline = code === 4
    else if (code === 7 || code === 27) state.reverse = code === 7
    else if (code === 8 || code === 28) state.hidden = code === 8
    else if (code === 9 || code === 29) state.strike = code === 9
    else if (code === 39) state.color = ''
    else if (code === 49) state.backgroundColor = ''
    else if (code >= 30 && code <= 37) state.color = palette[code - 30]
    else if (code >= 40 && code <= 47) state.backgroundColor = palette[code - 40]
    else if (code >= 90 && code <= 97) state.color = palette[code - 90 + 8]
    else if (code >= 100 && code <= 107) state.backgroundColor = palette[code - 100 + 8]
    else if (code === 38 || code === 48 || code === 58) {
      // Both 38;2;r;g;b and 38:2::r:g:b are used by terminal applications.
      const next = values.length ? () => values.shift() : () => Number(fields[++i])
      const mode = next()
      if (mode === 2 && values.length === 4) next() // optional colour space ID
      let color = mode === 5 ? indexed(next()) : mode === 2 ? [next(), next(), next()] : null
      if (Array.isArray(color)) {
        if (!color.every(v => v >= 0 && v <= 255)) continue
        color = 'rgb(' + color.join(', ') + ')'
      }
      if (color) state[code === 38 ? 'color' : code === 48 ? 'backgroundColor' : 'textDecorationColor'] = color
    } else if (code === 59) state.textDecorationColor = ''
    if (code === 2 || code === 22) state.opacity = code === 2 ? '0.65' : ''
  }
  return state
}

function styled(parent, state) {
  if (!Object.keys(state).length) return parent
  const span = parent.ownerDocument.createElement('span')
  const { reverse, hidden, strike, underline, ...styles } = state
  if (reverse) {
    styles.color = state.backgroundColor || '#101016'
    styles.backgroundColor = state.color || '#dedee9'
  }
  if (hidden) styles.color = 'transparent'
  styles.textDecorationLine = [underline && 'underline', strike && 'line-through'].filter(Boolean).join(' ')
  Object.assign(span.style, styles)
  parent.append(span)
  return span
}

const segmenter = typeof Intl.Segmenter === 'function' && new Intl.Segmenter(undefined, { granularity: 'grapheme' })
const wide = /[\u1100-\u115f\u2329\u232a\u2e80-\ua4cf\uac00-\ud7a3\uf900-\ufaff\ufe10-\ufe19\ufe30-\ufe6f\uff01-\uff60\uffe0-\uffe6\ufe0f\u{20000}-\u{3fffd}]|\p{Emoji_Presentation}/u

function width(glyph, col) {
  if (glyph === '\t') return 8 - col % 8
  if (/^[\p{Mark}\p{Cf}]+$/u.test(glyph)) return 0
  return wide.test(glyph) ? 2 : 1
}

export function renderScreen(pre, text, pane) {
  const clean = text.replace(controls, (_, style) => style ? '\x1b[' + style : '')
  const lines = clean.replace(/\n$/, '').split('\n')
  const plain = lines.map(line => line.replace(sgr, ''))
  const x = pane.cursorX
  const y = pane.cursorVisible && x >= 0 && x < pane.cols && pane.cursorY >= 0 && pane.cursorY < pane.rows
    ? Math.max(0, lines.length - pane.rows) + pane.cursorY : -1
  while (plain.length > y + 1 && !plain.at(-1).trim()) plain.pop()

  const doc = pre.ownerDocument
  const result = doc.createDocumentFragment()
  function cursor(glyph) {
    const span = doc.createElement('span')
    span.className = 'cursor'
    span.textContent = glyph
    return span
  }

  let state = {}
  for (let row = 0; row < plain.length; row++) {
    if (row) result.append('\n')
    const runs = lines[row].split(sgr)
    let col = 0
    for (let i = 0; i < runs.length; i += 2) {
      if (i) state = attributes(state, runs[i - 1])
      const run = runs[i]
      if (!run) continue
      const parent = styled(result, state)
      let start = 0
      if (row === y && col <= x) {
        let offset = 0
        for (const part of segmenter ? segmenter.segment(run) : run) {
          const glyph = part.segment ?? part
          col += width(glyph, col)
          if (col > x) {
            parent.append(run.slice(0, offset), cursor(glyph))
            start = offset + glyph.length
            break
          }
          offset += glyph.length
        }
      }
      parent.append(run.slice(start))
    }
    if (row === y && col <= x) result.append(' '.repeat(x - col), cursor(' '))
  }
  pre.replaceChildren(result)
  return plain.join('\n')
}
