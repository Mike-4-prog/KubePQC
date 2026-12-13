// Content and links work as one long document without JavaScript.
const $ = (selector, root = document) => root.querySelector(selector)
const all = (selector, root = document) => [...root.querySelectorAll(selector)]
function element(name, text, cls) {
  const node = document.createElement(name)
  if (text) node.textContent = text
  if (cls) node.className = cls
  return node
}
function button(label, action) {
  const node = element('button', label)
  node.type = 'button'
  node.addEventListener('click', action)
  return node
}
function preference(name, value) {
  try {
    if (value) localStorage.setItem('kubepqc-docs-' + name, value)
    return localStorage.getItem('kubepqc-docs-' + name)
  } catch { return null }
}
const root = document.documentElement
function theme(mode) {
  root.dataset.theme = mode
  $('#theme').setAttribute('aria-label', mode === 'dark' ? 'Switch to light mode' : 'Switch to dark mode')
}
theme(preference('theme') || (matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'))
$('#theme').onclick = () => {
  theme(root.dataset.theme === 'dark' ? 'light' : 'dark')
  preference('theme', root.dataset.theme)
}

const guides = all('main article')
const sidebar = $('#sidebar')
const narrow = matchMedia('(max-width: 880px)')
const menu = $('.menu')
function toggleMenu(show) {
  menu.setAttribute('aria-expanded', String(show))
  root.classList.toggle('open', show)
  sidebar.inert = narrow.matches && !show
  $('main').inert = show
  if (show) $('[aria-current]', sidebar)?.focus()
}
menu.onclick = () => toggleMenu(!root.classList.contains('open'))
$('.scrim').onclick = () => toggleMenu(false)
narrow.addEventListener('change', () => toggleMenu(false))

let current
function navigate() {
  const target = document.getElementById(location.hash.slice(1))
  const article = target?.closest('article') || guides[0]
  toggleMenu(false)
  if (article === values && (article !== current || target?.hidden)) resetValues()
  guides.forEach(g => g.hidden = g !== article)
  for (const link of all('nav a', sidebar)) {
    if (link.hash === '#' + article.id) link.setAttribute('aria-current', 'page')
    else link.removeAttribute('aria-current')
  }
  current = article
  document.title = (article === guides[0] ? '' : article.dataset.title + ' · ') + 'KubePQC documentation'
  if (target && target !== article && article.contains(target)) {
    target.scrollIntoView({block: 'start'})
  } else window.scrollTo(0, 0)
  $('main').focus({preventScroll: true})
  highlightToc()
}
function highlightToc() {
  const links = all('.toc a', current)
  const visible = links.filter(a => !document.getElementById(a.hash.slice(1)).hidden)
  const above = visible.filter(a => document.getElementById(a.hash.slice(1)).getBoundingClientRect().top <= 130)
  const last = window.innerHeight + scrollY >= root.scrollHeight - 4
  const active = last ? visible.at(-1) : above.at(-1) || visible[0]
  links.forEach(link => link.classList.toggle('active', link === active))
}
addEventListener('scroll', highlightToc, {passive: true})
addEventListener('hashchange', navigate)
document.addEventListener('click', event => {
  const link = event.target.closest('a[href^="#"]')
  if (!link) return
  if (link.classList.contains('skip')) {
    event.preventDefault()
    $('main').focus()
  } else if (link.hash === location.hash) {
    event.preventDefault()
    navigate()
  }
})

// Index rendered headings and rows locally. Queries never leave the browser.
const search = $('#search')
const field = $('input', search)
const results = $('#results')
const index = []
const plain = node => node.textContent.replace(/\s+/g, ' ').trim()
for (const guide of guides) {
  let item = {id: guide.id, title: guide.dataset.title, label: '', text: ''}
  index.push(item)
  for (const node of all('h2, h3, p, li, pre, tr', $('.reading', guide) || guide)) {
    if (node.matches('h2, h3') && node.id) {
      item = {id: node.id, label: guide.dataset.title, title: plain(node), text: ''}
      index.push(item)
    } else if (guide.id === 'helm-values' && node.matches('tbody tr')) {
      node.id = 'value-' + node.rowIndex + '-' + index.length
      index.push({id: node.id, title: plain(node.cells[0]), label: 'Helm values', text: plain(node)})
    } else item.text += ' ' + plain(node)
  }
}
function showResults() {
  const term = field.value.trim().toLowerCase()
  const tokens = term.split(/\s+/)
  const matches = term ? index.filter(i => {
    const haystack = (i.title + ' ' + i.label + i.text).toLowerCase()
    return tokens.every(word => haystack.includes(word))
  }).sort((a,b) => Number(b.title.toLowerCase().includes(term)) - Number(a.title.toLowerCase().includes(term))) :
    index.filter(i => !i.label && i.id !== 'overview')
  results.replaceChildren()
  if (!matches.length) results.append(element('p', 'No results. Try “fallback”, “namespace” or “Helm”.'))
  for (const item of matches.slice(0, 32)) {
    const link = element('a')
    link.href = '#' + item.id
    link.append(element('strong', item.title), element('span', item.label || 'Guide'))
    link.onclick = () => {
      if (item.id.startsWith('value-')) resetValues()
      search.close()
    }
    results.append(link)
  }
  results.scrollTop = 0
}
function openSearch() {
  toggleMenu(false)
  field.value = ''
  showResults()
  search.showModal()
  field.focus()
}
$('#search-open').onclick = openSearch
if (/Mac|iPhone|iPad/.test(navigator.platform)) $('kbd').textContent = '⌘ K'
field.oninput = showResults
search.onkeydown = event => {
  const items = [field, ...all('a', results)]
  const i = items.indexOf(document.activeElement)
  if (event.key === 'Enter' && i === 0) items[1]?.click()
  if (['ArrowDown', 'ArrowUp'].includes(event.key)) {
    event.preventDefault()
    items[(i + (event.key === 'ArrowDown' ? 1 : -1) + items.length) % items.length].focus()
  }
}
document.onkeydown = event => {
  if (event.key === 'Escape' && root.classList.contains('open')) {
    toggleMenu(false)
    menu.focus()
  }
  if ($('dialog[open]')) return
  if (((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') ||
      (event.key === '/' && !event.target.matches('input,textarea'))) {
    event.preventDefault()
    openSearch()
  }
}

const values = $('#helm-values')
const rows = all('tbody tr', values)
const valueFilter = element('input')
valueFilter.type = 'search'
valueFilter.placeholder = 'Filter Helm settings…'
valueFilter.setAttribute('aria-label', 'Filter Helm settings')
const count = element('span')
count.setAttribute('role','status')
const filterBar = element('div', '', 'filter')
filterBar.append(valueFilter, count)
$('h2', values).before(filterBar)
function filterValues() {
  const query = valueFilter.value.toLowerCase().trim()
  rows.forEach(row => row.hidden = !plain(row).toLowerCase().includes(query))
  for (const wrap of all('.table-scroll', values)) {
    wrap.hidden = !$('tbody tr:not([hidden])', wrap)
    if (wrap.previousElementSibling.matches('h2')) wrap.previousElementSibling.hidden = wrap.hidden
  }
  count.textContent = rows.filter(row => !row.hidden).length + ' of ' + rows.length + ' rows'
  if (current === values) highlightToc()
}
function resetValues() {
  valueFilter.value = ''
  filterValues()
}
valueFilter.oninput = filterValues
resetValues()

// Replay the tutorial's three example Services locally. Both fixed Services
// use the same demo server profile as the original strict Service.
function labPreview() {
  const table = $('#tutorial table')
  const samples = all('tbody tr', table).map(row => [...row.cells].map(plain))
  const strict = samples.find(([name]) => name === 'strict')
  if (!strict || samples.length !== 3) return
  const box = element('section', '', 'lab')
  box.setAttribute('aria-label', 'Sample scan results')
  const head = element('div', '', 'preview-head')
  const tabs = element('div', '', 'switch')
  const before = button('Before fix', () => show(false))
  const after = button('After fix', () => show(true))
  tabs.append(before, after)
  head.append(element('strong', 'Sample scan results'), tabs)
  const report = element('div')
  report.setAttribute('aria-live', 'polite')
  function show(fixed) {
    before.setAttribute('aria-pressed', String(!fixed))
    after.setAttribute('aria-pressed', String(fixed))
    const score = element('div', '', 'lab-score')
    score.append(element('strong', fixed ? '100/100' : '58/100'), element('span', 'Hybrid KEX readiness · 3 of 3 paths assessed'))
    report.replaceChildren(score)
    for (const sample of samples) {
      const [, posture, group, , classical, tls12] = fixed ? strict : sample
      const line = element('div', '', 'lab-row')
      const fallback = classical === 'Yes' || tls12 === 'Yes'
      line.append(element('strong', sample[0]), element('span', posture),
        element('span', group), element('span', fallback ? 'Fallback allowed' : 'Fallback rejected', fallback ? 'allowed' : 'rejected'))
      report.append(line)
    }
  }
  show(false)
  box.append(head, report)
  $('#tutorial h2').before(box)
}
labPreview()

let timeout
function announce(text) {
  clearTimeout(timeout)
  $('#notice').textContent = text
  timeout = setTimeout(() => { $('#notice').textContent = '' }, 2000)
}
async function copyBlock(box) {
  const code = $('pre:not([hidden]) code', box)
  try {
    await navigator.clipboard.writeText(code.textContent)
    announce('Copied to clipboard')
  } catch {
    const range = document.createRange()
    range.selectNodeContents(code)
    const selection = getSelection()
    selection.removeAllRanges()
    selection.addRange(range)
    announce('Text selected. Use Ctrl+C or ⌘C to copy.')
  }
}
const names = {bash:'Bash',powershell:'PowerShell', yaml:'YAML',json:'JSON',nginx:'NGINX',go:'Go',sh:'Shell',text:'Text'}
function selectShell(lang) {
  for (const box of all('.paired')) {
    for (const code of all('pre', box)) code.hidden = code.dataset.lang !== lang
    for (const tab of all('[data-shell]', box)) tab.setAttribute('aria-pressed', String(tab.dataset.shell === lang))
  }
}
for (const box of all('.commands')) {
  const header = element('div','','code-head')
  const blocks = all('pre', box)
  if (blocks.length === 2) {
    box.classList.add('paired')
    for (const code of blocks) {
      const language = code.dataset.lang
      const tab = button(names[language], () => {
        preference('shell', language)
        const y = box.getBoundingClientRect().top
        selectShell(language)
        scrollBy(0, box.getBoundingClientRect().top - y)
      })
      tab.dataset.shell = language
      header.append(tab)
    }
  } else header.append(element('span', names[blocks[0].dataset.lang] || blocks[0].dataset.lang))
  const copy = button('Copy', () => copyBlock(box))
  copy.className = 'copy-btn'
  copy.prepend($('#copy-icon').content.cloneNode(true))
  header.append(copy)
  box.prepend(header)
}
selectShell(preference('shell') === 'powershell' ? 'powershell' : 'bash')

const viewer = $('#viewer')
for (const link of all('.zoom')) {
  link.onclick = event => {
    event.preventDefault()
    const img = $('img', viewer)
    img.src = link.href
    img.alt = $('img', link).alt
    viewer.showModal()
  }
}
for (const dlg of [viewer, search]) {
  $('[data-close]', dlg).onclick = () => dlg.close()
  dlg.addEventListener('click', e => {
    if (e.target === dlg) dlg.close()
  })
}
for (const tab of all('[data-preview]')) {
  tab.onclick = () => {
    const finding = tab.dataset.preview === 'finding'
    const img = $(finding ? '#preview img[src$="finding.png"]' : '#preview img[src$="dashboard.png"]')
    $('.preview .zoom').href = img.src
    $('.preview img').src = img.src
    $('.preview img').alt = img.alt
    $('.preview figcaption span').textContent = finding
      ? 'Sample data · Checkout accepts hybrid TLS and still permits classical fallback.'
      : 'Sample data · 13 of 14 paths assessed. The remaining path is outside the score.'
    all('[data-preview]').forEach(b => b.setAttribute('aria-pressed', String(b === tab)))
  }
}

navigate()
