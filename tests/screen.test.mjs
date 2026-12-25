import test from 'node:test'
import assert from 'node:assert/strict'
import { renderScreen } from '../web/js/screen.mjs'

// Minimal DOM for the renderer. Strings stay literal, as with Element.append.
class Element {
  ownerDocument = {
    createDocumentFragment: () => new Element(),
    createElement: tag => {
      assert.equal(tag, 'span')
      return new Element()
    },
  }
  style = {}
  children = []
  append(...nodes) { this.children.push(...nodes) }
  replaceChildren(fragment) { this.children = fragment.children }
  set textContent(value) { this.children = [value] }
  get textContent() { return this.children.map(n => n.textContent ?? n).join('') }
  get spans() {
    return this.children.flatMap(n => n instanceof Element ? [n, ...n.spans] : [])
  }
}

const pane = { rows: 3, cols: 80, cursorVisible: true, cursorX: 0, cursorY: 0 }
const cursor = el => el.spans.find(span => span.className === 'cursor')

test('preserves history, trims blank rows, and keeps cursor padding out of copies', () => {
  const pre = new Element()
  const copy = renderScreen(pre, 'log\r\nPS>\r\n\r\n\r\n', { ...pane, cursorX: 4 })
  assert.equal(copy, 'log\nPS>')
  assert.equal(pre.textContent, 'log\nPS>  ')
  assert.equal(cursor(pre).textContent, ' ')
  renderScreen(pre, 'PS>\n\n\n', { ...pane, cursorY: 1 })
  assert.equal(pre.textContent, 'PS>\n ')
  renderScreen(pre, 'PS>\n\n\x1b[m\n', { ...pane, cursorVisible: false })
  assert.equal(pre.textContent, 'PS>')
  assert.equal(cursor(pre), undefined)
})

test('cursor uses terminal columns across styles, CJK and combined characters', () => {
  const pre = new Element()
  for (const [cursorX, expected] of [[1, '测'], [3, 'e\u0301'], [4, '👩‍💻'], [6, 'B']]) {
    const text = 'A\x1b[1m测e\u0301\x1b[0m👩‍💻B\n\n\n'
    renderScreen(pre, text, { ...pane, cursorX })
    assert.equal(cursor(pre).textContent, expected)
    assert.equal(pre.textContent, 'A测e\u0301👩‍💻B')
  }
})

test('supports regular, bright, indexed and true colours across rows and resets', () => {
  const pre = new Element()
  const copy = renderScreen(pre, '\x1b[1;31;104mA\nB\x1b[22;38;5;202;48;5;240mC' +
    '\x1b[38:2::9:8:7;48;2;1;2;3mD\x1b[mE\n', { ...pane, cursorVisible: false })
  assert.equal(copy, 'A\nBCDE')
  const [a, b, c, d] = pre.spans.map(n => n.style)
  assert.equal(a.fontWeight, 'bold')
  assert.match(a.color, /^#[\da-f]{6}$/)
  assert.match(a.backgroundColor, /^#[\da-f]{6}$/)
  assert.deepEqual(a, b)
  assert.equal(c.fontWeight, '')
  assert.equal(c.color, 'rgb(255, 95, 0)')
  assert.equal(c.backgroundColor, 'rgb(88, 88, 88)')
  assert.equal(d.color, 'rgb(9, 8, 7)')
  assert.equal(d.backgroundColor, 'rgb(1, 2, 3)')
  assert.equal(pre.spans.length, 4)
})

test('ignores control sequences and leaves markup as ordinary text', () => {
  const pre = new Element()
  const raw = '\x1b]52;c;secret\x07\x1b[2J\x1b[?25l\x1bPpayload\x1b\\' +
    '\x1b]8;;https://invalid.test/\x1b\\<img src=x>\x1b]8;;\x1b\\\x00\x07\n'
  assert.equal(renderScreen(pre, raw, { ...pane, cursorVisible: false }), '<img src=x>')
  assert.equal(pre.textContent, '<img src=x>')
  assert.equal(pre.spans.length, 0)
})
