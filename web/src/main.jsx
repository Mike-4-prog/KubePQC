import { useState, useEffect, useMemo, useRef } from 'react'
import { createRoot } from 'react-dom/client'
import {
  ArrowDownToLine, BookOpen, Boxes, ChevronDown, ChevronLeft, ChevronRight,
  CircleAlert, CircleCheck, CircleDashed, CircleHelp, FileKey, Fingerprint,
  Globe, History, Info, Layers, LayoutGrid, ListFilter, LockKeyhole, Menu, Moon,
  Network, RefreshCw, Search, Server, ShieldQuestion, Sun, TriangleAlert, X
} from 'lucide-react'
import { count, evidenceSummary, families, inView, kindName, labels, matches, namespaceCounts, normalize, plural, primaryCheck, secretCoverage, timestamp } from './inventory.js'
import { EvidencePanel, Guide, ScanPanel } from './panels.jsx'
import './styles.css'

const views = [
  ['all', 'Cluster overview', LayoutGrid], ['actions', 'Needs action', CircleAlert],
  ['tls', 'TLS endpoints', Network], ['edge', 'Edge & ingress', Globe],
  ['internal', 'In-cluster TLS', Server], ['certs', 'Certificates', FileKey],
  ['discovery', 'Other inventory', Boxes]
]
const defaults = { kind: '', family: '', query: '', status: '', posture: '' }
const pageSize = 25

function IconButton({ label, icon: Icon, ...attrs }) {
  return <button type="button" className="icon-btn" title={label} aria-label={label} {...attrs}><Icon /></button>
}

function useReport(scanId) {
  const [stamp, reload] = useState(0)
  const [loaded, setLoaded] = useState(null)
  const [history, setHistory] = useState()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  useEffect(() => {
    const controller = new AbortController()
    const {signal} = controller
    let timer
    async function read(url) {
      const response = await fetch(url, { signal: AbortSignal.any([signal, AbortSignal.timeout(20000)]), cache: 'no-store' })
      if (response.status === 503 && url === '/api/report') throw new Error('pending')
      if (!response.ok) throw new Error('Report unavailable')
      return response.json()
    }
    const refresh = async () => {
      setBusy(true)
      const recent = read('/api/history').catch(() => ({ healthy: false }))
      try {
        const report = await read(scanId ? '/api/history/' + scanId : '/api/report')
        if (!report.generatedAt) throw new Error('pending')
        if (!signal.aborted) {
          setLoaded(prev => prev?.scanId === scanId && prev.report.generatedAt === report.generatedAt ? prev : { scanId, report })
          setError('')
        }
      } catch (e) {
        if (!signal.aborted) setError(scanId ? 'Could not load this saved scan. It may have expired.'
          : e.message === 'pending' ? 'Waiting for the first scan to finish.' : 'Could not reach the scanner.')
      }
      const history = await recent
      if (signal.aborted) return
      setHistory(history)
      setBusy(false)
      if (!scanId) timer = setTimeout(refresh, 15000)
    }
    refresh()
    return () => { controller.abort(); clearTimeout(timer) }
  }, [scanId, stamp])
  return { report: loaded?.scanId === scanId ? loaded.report : null, history, error, busy, reload: () => reload(n => n + 1) }
}

function Sidebar({ rows, scoped, names, view, setView, namespace, setNamespace, showGuide, close, standalone }) {
  const [search, setSearch] = useState('')
  return <aside>
    <div className="brand"><img src="/kubepqc.png" alt="" />KubePQC<IconButton label="Close menu" icon={X} onClick={close} /></div>
    <nav aria-label="Inventory views">
      <h3>Inventory</h3>
      {views.map(([key,label,Icon]) => <button key={key} aria-current={key === view ? 'page' : undefined}
        onClick={() => setView(key)} className={['internal','edge'].includes(key) ? 'sub' : ''}>
        <Icon />{standalone && key === 'all' ? 'Endpoint overview' : label}{key === 'actions' && <span className="number">{count(scoped.filter(row => row.actions.length).length)}</span>}
      </button>)}
    </nav>
    {!standalone && <nav aria-label="Namespace filter" className="namespaces">
      <h3>Namespaces <span>{names.filter(([ns]) => ns).length}</span></h3>
      {names.length > 10 && <label className="search"><Search /><input type="search" placeholder="Find namespace" aria-label="Find namespace" value={search} onChange={e => setSearch(e.target.value)} /></label>}
      <button aria-pressed={namespace === null} onClick={() => setNamespace(null)}><Layers />All namespaces<span className="number">{count(rows.length)}</span></button>
      <div className="name-list">{names.filter(([name]) => name.includes(search.toLowerCase())).map(([name,n]) =>
        <button key={name} title={name || 'Unscoped'} aria-pressed={namespace === name} onClick={() => setNamespace(name)}>
          <span className="ns-mark">#</span><span className="truncate">{name || 'Unscoped'}</span><span className="number">{count(n)}</span>
        </button>)}</div>
    </nav>}
    <footer><button onClick={showGuide}><BookOpen />Evidence guide</button></footer>
  </aside>
}

const series = ['validated','discovered','invalid']
function Overview({ rows, report, namespace, family, selectFamily, showGuide, showScan }) {
  const bars = useMemo(() => evidenceSummary(rows), [rows])
  const max = Math.max(1, ...bars.map(b => b.total))
  const scorecard = namespace === null ? report : report.namespaceReadiness?.[namespace || '_unscoped']
  const readiness = scorecard?.readiness
  return <div className="overview">
    <section className="panel chart">
      <div className="section-title"><h2>Algorithm evidence</h2><IconButton label="How evidence is counted" icon={Info} onClick={showGuide} />
        <div className="legend">{series.map(key => <span key={key}><i className={key} />{labels[key]}</span>)}</div>
      </div>
      {bars.map(bar => {
        const summary = series.map(k => count(bar[k]) + ' ' + labels[k].toLowerCase()).join(', ')
        let offset = 0
        return <button className="chart-row" key={bar.family} aria-pressed={bar.family === family}
          onClick={() => selectFamily(bar.family === family ? '' : bar.family)}
          title={summary} aria-label={'Filter ' + bar.family.toUpperCase() + ' findings, ' + summary}>
          <span>{bar.family.toUpperCase()}</span>
          <svg width="100%" height="20" aria-hidden="true">
            <rect width="100%" height="20" className="track"/>
            {series.map(status => {
              const x = offset
              offset += bar[status]
              return <rect key={status} x={100 * x / max + '%'} width={100 * bar[status] / max + '%'} height="20" className={status} />
            })}
            <defs><pattern id={bar.family} width="9" height="20" patternUnits="userSpaceOnUse"><rect width="2" height="20" className="gap"/></pattern></defs>
            <rect width="100%" height="20" fill={'url(#' + bar.family + ')'} />
          </svg>
          <b>{count(bar.total)}</b><ChevronRight />
        </button>
      })}
    </section>
    <section className="panel score">
      <div className="section-title"><h2>Hybrid KEX readiness</h2><IconButton label="Readiness and scan details" icon={Info} onClick={showScan} /></div>
      <div className="rating"><strong>{scorecard?.score ?? '—'}</strong><span>/100</span>
        <div>{readiness ? readiness.assessedPaths + ' of ' + readiness.eligiblePaths + ' paths assessed' : 'No path data'}<br/><span>{namespace === null ? 'Entire scan' : 'Selected namespace'}</span></div>
      </div>
      <div className="metrics"><span>Hybrid required<b>{readiness?.hybridRequiredPaths ?? '—'}</b></span><span>Unassessed<b>{readiness?.unassessedPaths ?? '—'}</b></span></div>
    </section>
  </div>
}

function Filter({ label, value, change, options, icon: Icon }) {
  return <label className={'filter' + (value ? ' selected' : '')}>
    {Icon && <Icon />}<span className="truncate">{value ? options.find(([key]) => value === key)?.[1] : label}</span><ChevronDown />
    <select aria-label={label} value={value} onChange={e => change(e.target.value)}>
      <option value="">{label}</option>
      {options.map(([key,text]) => <option key={key} value={key}>{text}</option>)}
    </select>
  </label>
}

function FindingRow({ row, family, open }) {
  const {name, namespace, kind, actions, finding} = row
  const check = primaryCheck(row, family)
  const status = family && check ? check.status : row.status
  const Icon = ({ingress: Globe, gateway: Globe, service: Network, secret: LockKeyhole, certificate: FileKey, pod: Boxes})[kind] || Server
  const StatusIcon = ({validated:CircleCheck, discovered:Fingerprint, invalid:CircleAlert, unknown:CircleHelp})[status] || CircleDashed
  const extra = !family && new Set(row.checks.map(c => c.family)).size > 1
  const detail = check?.algorithm || finding.negotiatedGroup || finding.certificateSignatureAlgorithm || finding.tlsVersion || finding.errorCategory
    || (finding.openPorts?.length && 'TCP ' + finding.openPorts.join(', ')) || (finding.managedReady && 'Ready ' + finding.managedReady)
    || (row.area === 'discovery' && (finding.source === 'service-mesh' ? 'Mesh proxy' : 'No TLS probe'))
  return <tr onClick={open}>
    <td><div className="resource"><Icon /><div><button onClick={e => { e.stopPropagation(); open() }} className="truncate" title={finding.target}>{name}</button><small title={finding.target} className="truncate">{kindName(kind)}{['edge','internal'].includes(row.area) && finding.target !== name ? ' · ' + finding.target : ''}</small></div></div></td>
    <td className="namespace truncate" title={namespace}>{namespace || '—'}</td>
    <td><span className="algorithm">{check?.family?.toUpperCase() || '—'}{extra ? ' + more' : ''}</span>{detail && <small className="truncate" title={detail}>{detail}</small>}</td>
    <td><span className={'badge ' + status} title={check?.method}><StatusIcon />{labels[status] || 'Unknown'}</span></td>
    <td>{actions.length ? <span className="action" title={actions.join('\n')}><TriangleAlert />{count(actions.length)} {actions.length === 1 ? 'action' : 'actions'}</span> : <span className="muted">—</span>}</td>
    <td><ChevronRight /></td>
  </tr>
}

function Findings({ rows, filters, update, reset, view, open, page, setPage }) {
  const matched = useMemo(() => rows.filter(row => matches(row, {...filters, view})), [rows, filters, view])
  const kinds = [...new Set([...rows.map(r => r.kind), filters.kind].filter(Boolean))].sort().map(k => [k, kindName(k)])
  const postures = [...new Set([...rows.map(r => r.finding.classification), filters.posture].filter(Boolean))].sort().map(k => [k,k])
  const last = Math.max(0, Math.ceil(matched.length / pageSize) - 1)
  const active = Math.min(page, last)
  const offset = active * pageSize
  const hasFilters = Object.values(filters).some(Boolean)
  const search = useRef(null)
  useEffect(() => {
    const listen = e => {
      if (e.key === '/' && !e.ctrlKey && !e.metaKey && !e.altKey && !e.target.matches('input,select') && !document.querySelector('dialog[open]')) {
        e.preventDefault()
        search.current?.focus()
      }
    }
    window.addEventListener('keydown', listen)
    return () => window.removeEventListener('keydown', listen)
  }, [])
  return <section className="panel findings">
    <div className="section-title"><h2>Findings</h2><span className="muted">{count(matched.length)}</span>
      {hasFilters && <button className="clear" onClick={reset}>Clear filters</button>}
    </div>
    <div className="filters">
      <label className="search"><Search /><input ref={search} type="search" aria-label="Search resources and evidence" placeholder="Search resources and evidence" value={filters.query} onChange={e => update('query',e.target.value)} /><kbd>/</kbd></label>
      <Filter label="All kinds" options={kinds} value={filters.kind} change={v => update('kind', v)} />
      <Filter label="All algorithms" options={families.map(f => [f,f.toUpperCase()])} value={filters.family} change={v => update('family',v)} />
      <Filter label="All statuses" options={Object.entries(labels)} value={filters.status} change={v => update('status',v)} />
      <Filter label="TLS posture" options={postures} value={filters.posture} change={v => update('posture',v)} icon={ListFilter}/>
    </div>
    <div className="table-scroll">
      <table>
        <thead><tr><th>Resource</th><th>Namespace</th><th>Algorithm</th><th>PQC evidence</th><th>Follow-up</th><th aria-label="Details"></th></tr></thead>
        <tbody>{matched.slice(offset,offset+pageSize).map((row, i) => <FindingRow key={offset+i} row={row} family={filters.family} open={() => open(row)} />)}</tbody>
      </table>
    </div>
    {matched.length === 0 && <div className="empty">
      <ShieldQuestion /><h2>{rows.length ? 'No matching findings' : 'No findings in this scope'}</h2>
      {hasFilters && <button className="clear" onClick={reset}>Clear filters</button>}
    </div>}
    {last > 0 && <div className="pagination">
      <span>{count(offset+1)}–{count(Math.min(offset+pageSize, matched.length))} of {count(matched.length)}</span>
      <IconButton label="Previous page" icon={ChevronLeft} disabled={!active} onClick={() => setPage(active-1)} />
      <IconButton label="Next page" icon={ChevronRight} disabled={active === last} onClick={() => setPage(active+1)} />
    </div>}
  </section>
}

function download(report) {
  const link = document.createElement('a')
  link.download = 'kubepqc-' + report.generatedAt.replace(/[^\dT]/g,'').slice(0,15) + '.json'
  link.href = URL.createObjectURL(new Blob([JSON.stringify(report, null, 2)], {type:'application/json'}))
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 5000)
}

function initialTheme() {
  try { return localStorage.getItem('theme') === 'dark' } catch { return false }
}

function ScopePicker({ standalone, names, namespace, choose, scope }) {
  if (standalone) return <div className="breadcrumb"><Server />Explicit endpoints</div>
  const all = scope?.namespace || 'All namespaces'
  return <div className="breadcrumb"><Boxes />Kubernetes<ChevronRight />
    <label className="ns-picker"><span className="truncate">{namespace === null ? all : namespace || 'Unscoped'}</span><ChevronDown />
      <select aria-label="Namespace" value={namespace ?? '*'} onChange={e => choose(e.target.value === '*' ? null : e.target.value)}>
        <option value="*">{all}</option>
        {names.map(([ns]) => <option key={ns} value={ns}>{ns || 'Unscoped'}</option>)}
      </select>
    </label>
  </div>
}

function App() {
  const [dark,setDark] = useState(initialTheme)
  const [view,setView] = useState('all')
  const [scanId,setScanId] = useState('')
  const { report, error, history, busy, reload } = useReport(scanId)
  const [namespace,setNamespace] = useState(null)
  const [filters,setFilters] = useState(defaults)
  const [page,setPage] = useState(0)
  const [panel,setPanel] = useState(null)
  const [menu,setMenu] = useState(false)
  const rows = useMemo(() => (report?.findings || []).map(normalize), [report])
  const scoped = useMemo(() => namespace === null ? rows : rows.filter(r => r.namespace === namespace), [rows, namespace])
  const names = useMemo(() => namespaceCounts(rows), [rows])
  const visible = useMemo(() => scoped.filter(row => inView(row,view)), [scoped,view])
  const resources = useMemo(() => new Set(visible.map(r => [r.kind,r.namespace,r.name].join('/'))).size, [visible])
  const standalone = report?.scope?.kubernetes === false
  const reset = () => { setFilters(defaults); setPage(0) }
  const update = (key,value) => { setFilters(prev => ({...prev,[key]:value})); setPage(0) }
  const close = () => setPanel(null)
  const chooseNamespace = ns => { setNamespace(ns); setPage(0); setMenu(false) }
  const coverage = secretCoverage(report?.scope, namespace)
  const scanIncomplete = report?.scan?.issues?.length || report?.scan?.canceled
  const showGuide = () => { setMenu(false); setPanel('guide') }
  const showScan = () => setPanel('scan')
  const themeSwitch = () => {
    setDark(!dark)
    try { localStorage.setItem('theme', !dark ? 'dark' : 'light') } catch {}
  }
  return <div className={'shell' + (menu ? ' open' : '')} data-theme={dark ? 'dark' : 'light'} onKeyDown={e => { if (e.key === 'Escape') setMenu(false) }}>
    <Sidebar rows={rows} scoped={scoped} names={names} standalone={standalone} view={view} setView={v => { setView(v); reset(); setMenu(false) }} namespace={namespace}
      setNamespace={chooseNamespace} showGuide={showGuide} close={() => setMenu(false)}/>
    {menu && <button className="scrim" aria-label="Dismiss navigation" onClick={() => setMenu(false)} />}
    <main>
      <header>
        <div className="menu-btn"><IconButton label="Open menu" icon={Menu} onClick={() => setMenu(true)}/></div>
        <ScopePicker scope={report?.scope} standalone={standalone} names={names} namespace={namespace} choose={chooseNamespace} />
        <div className="tools">
          <label className="history" title={history?.enabled ? 'Choose a saved scan' : 'Scan history disabled'}>
            <History /><span>{scanId ? 'Saved scan' : 'Latest scan'}</span>{report && <time dateTime={report.generatedAt}>{timestamp(report.generatedAt)}</time>}
            {history?.enabled && <ChevronDown />}
            {(history?.enabled || scanId) && <select aria-label="Scan history" value={scanId} onChange={e => {setScanId(e.target.value); setNamespace(null); reset()}}>
              <option value="">Latest scan</option>
              {history?.entries?.map(entry => <option key={entry.id} value={entry.id}>{timestamp(entry.generatedAt)} · {entry.findings} findings</option>)}
            </select>}
          </label>
          <IconButton label="Refresh report" icon={RefreshCw} disabled={busy} onClick={reload}/>
          <IconButton label={'Switch to ' + (dark ? 'light' : 'dark') + ' theme'} icon={dark ? Sun : Moon} onClick={themeSwitch}/>
        </div>
      </header>
      <div className="content">
        <div className="heading">
          <div><h1>{standalone && view === 'all' ? 'Endpoint overview' : views.find(([key]) => key === view)[1]}</h1>
            {report && <p>{plural(resources,'resource')} <span>·</span> {plural(visible.length,'finding')} {coverage && <><span>·</span> {coverage} </>}<span>·</span> <button className="text-link" onClick={showScan}>Scan details</button></p>}
          </div>
          <button className="primary" onClick={() => download(report)} disabled={!report} title="Download complete scan, including filtered-out findings"><ArrowDownToLine />Export JSON</button>
        </div>
        {error && <div className="warning" role="alert">{error} {report && 'Showing the last report received.'}<button onClick={reload}>Retry</button></div>}
        {history?.healthy === false && <div className="warning" role="alert">Cannot confirm saved scan history. The latest report may be missing from storage.</div>}
        {scanIncomplete > 0 && <div className="warning"><TriangleAlert />Partial scan. Some resources could not be assessed.<button onClick={showScan}>Review gaps</button></div>}
        {namespace !== null && <button className="filter selected scope" onClick={() => chooseNamespace(null)} title="Clear namespace">{namespace || 'Unscoped'}<X /></button>}
        {!report && !error && <p role="status">Loading report…</p>}
        {report && <>
          {view === 'all' && <Overview rows={scoped} report={report} namespace={namespace} family={filters.family} selectFamily={v => update('family',v)} showGuide={showGuide} showScan={showScan}/>}
          <Findings rows={scoped} filters={filters} update={update} reset={reset} view={view} open={setPanel} page={page} setPage={setPage}/>
        </>}
      </div>
    </main>
    {panel === 'guide' ? <Guide close={close} /> : panel === 'scan' ? <ScanPanel report={report} history={history} close={close}/> : panel && <EvidencePanel row={panel} close={close}/>}
  </div>
}
createRoot(document.getElementById('root')).render(<App />)
