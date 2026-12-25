const paths = {
  monitor: 'M4 4h16q2 0 2 2v10q0 2-2 2H4q-2 0-2-2V6q0-2 2-2zM8 21h8m-4-3v3',
  terminal: 'M4 4h16q2 0 2 2v12q0 2-2 2H4q-2 0-2-2V6q0-2 2-2zM7 9l3 3-3 3m6 0h4',
  prompt: 'M6 5l7 7-7 7m8 0h5',
  key: 'M21 8a5.5 5.5 0 1 1-11 0 5.5 5.5 0 1 1 11 0zM11 11l-8 8v3h4l2-2v-2h2l4-4m2-7h.05',
  eye: 'M2 12q4-7 10-7t10 7q-4 7-10 7T2 12zM15 12a3 3 0 1 1-6 0 3 3 0 0 1 6 0z',
  hide: 'M3 3l18 18M10 5q7-1 12 7l-3 4M5 8l-3 4q5 8 14 6M10 10a3 3 0 0 0 4 4',
  help: 'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0zM9.3 9a2.8 2.8 0 1 1 4.3 2.3Q12 12 12 13.5m0 3h.01',
  plus:'M5 12h14M12 5v14',minus:'M5 12h14',x:'M6 6l12 12M6 18 18 6',
  logout:'M10 4H5q-2 0-2 2v12q0 2 2 2h5m-1-8h12m-5-5 5 5-5 5',
  sidebar:'M5 4h14q2 0 2 2v12q0 2-2 2H5q-2 0-2-2V6q0-2 2-2zM9 4v16',
  settings:'M5 5h5m4 0h5M5 12h2m4 0h8M5 19h7m4 0h3M14 5a2 2 0 1 0-4 0 2 2 0 0 0 4 0M11 12a2 2 0 1 0-4 0 2 2 0 0 0 4 0M16 19a2 2 0 1 0-4 0 2 2 0 0 0 4 0',
  folder:'M2 7q0-2 2-2h5l2 2h9q2 0 2 2v9q0 2-2 2H4q-2 0-2-2zM2 10h20',
  splitX:'M5 3h14q2 0 2 2v14q0 2-2 2H5q-2 0-2-2V5q0-2 2-2zM12 3v18',
  splitY:'M5 3h14q2 0 2 2v14q0 2-2 2H5q-2 0-2-2V5q0-2 2-2zM3 12h18',
  refresh:'M20 10a8.5 8.5 0 0 0-15-4l-2 3m0-5v5h5m-4 5a8.5 8.5 0 0 0 15 4l2-3m0 5v-5h-5',
  copy:'M11 9h8q2 0 2 2v8q0 2-2 2h-8q-2 0-2-2v-8q0-2 2-2zM5 15q-2 0-2-2V5q0-2 2-2h8q2 0 2 2',
  expand:'M4 9V4h5m6 0h5v5m0 6v5h-5m-6 0H4v-5',
  shrink:'M4 9h5V4m6 0v5h5m0 6h-5v5m-6 0v-5H4',
  more:'M5 12h.1m6.9 0h.1m6.9 0h.1',
  focus:'M3 8V5q0-2 2-2h3m8 0h3q2 0 2 2v3m0 8v3q0 2-2 2h-3m-8 0H5q-2 0-2-2v-3m13-4a4 4 0 1 1-8 0 4 4 0 0 1 8 0',
  zoom:'M15 15l6 6M17 10A7 7 0 1 1 3 10a7 7 0 1 1 14 0zM7 10h6m-3-3v6',
  pause:'M8 5v14m8 0V5',play:'M6 4l13 8-13 8z',
  arrowRight:'M4 12h16m-7-7 7 7-7 7',arrowLeft:'M20 12H4m7-7-7 7 7 7',
  arrowUp:'M12 20V4m-7 7 7-7 7 7',arrowDown:'M12 4v16m-7-7 7 7 7-7',
  enter:'M20 5v9H4m5-5-5 5 5 5',
  keyboard:'M4 5h16a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2zM6 9h.1m3.9 0h.1m3.9 0h.1m3.9 0h.1M6 12h.1m3.9 0h.1m3.9 0h.1m3.9 0h.1M9 15.5h6',
  backspace:'M3 12l6-7h11q2 0 2 2v10q0 2-2 2H9zM11 9l6 6m0-6-6 6',
  send:'M21 3 3 10l7.5 3.5L14 21zM10.5 13.5 21 3',
}
export function setIcon(el, name) {
  const ns = 'http://www.w3.org/2000/svg'
  const svg = document.createElementNS(ns, 'svg')
  svg.setAttribute('viewBox', '0 0 24 24')
  svg.setAttribute('aria-hidden', 'true')
  const path = document.createElementNS(ns, 'path')
  path.setAttribute('d', paths[name])
  if (name === 'more') path.setAttribute('stroke-width', '3.5')
  svg.append(path)
  el.replaceChildren(svg)
}

for (const el of document.querySelectorAll('[data-icon]')) setIcon(el, el.dataset.icon)
