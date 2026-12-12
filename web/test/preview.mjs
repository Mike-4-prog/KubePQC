// Local UI fixture only. Never imported by the production build.
import { createServer } from 'node:http'
import { readFile } from 'node:fs/promises'
import { extname } from 'node:path'
import { report } from './sample.mjs'

process.argv.push('--preview')
await import('../build.mjs')

const types = {'.html':'text/html', '.css':'text/css', '.js':'text/javascript', '.woff2':'font/woff2', '.png':'image/png'}
createServer(async ({url}, res) => {
  const json = body => {res.writeHead(200, {'Content-Type':'application/json'}); res.end(JSON.stringify(body))}
  if (url === '/api/report') return json(report)
  if (url === '/api/history') return json({enabled:true, healthy:true, entries:[{id:1,generatedAt:'2026-12-11T09:00:00Z', findings:report.findings.length, score:report.score}]})
  if (url === '/api/history/1') return json({...report,generatedAt:'2026-12-11T09:00:00Z'})
  const path = url === '/' ? '/index.html' : url
  if (/^\/[\w-]+\.(js|html|woff2|css|png)$/.test(path)) {
    try {
      const file = await readFile((path === '/kubepqc.png' ? '../cmd/kubepqc' : '.preview') + path)
      res.writeHead(200,{'Content-Type': types[extname(path)], 'Content-Security-Policy': "default-src 'self'"})
      return res.end(file)
    } catch {}
  }
  res.writeHead(404).end()
}).listen(4187, '127.0.0.1', () => console.log('Sample dashboard at http://127.0.0.1:4187'))
