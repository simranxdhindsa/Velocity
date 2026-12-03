#!/usr/bin/env node
// Watches the dev deploy pipeline on GitLab and prints it as it happens: a header per pipeline,
// a progress bar, the jobs' real logs and the result. Runs as the "deploy" pane of `npm run dev`,
// so it prints new lines instead of redrawing the screen (Go and Vite share the same output).
//
// Usage: node scripts/deploy-watch.mjs [--branch dev] [--delay 5] [--every 5]
// Login: GITLAB_TOKEN, else the token saved by `glab auth login`. Without one it says so and exits.
// Uses Node's fetch, not glab: glab's own DNS lookup times out on some Macs.
import { execFile } from 'node:child_process'
import { promisify } from 'node:util'
import { pathToFileURL } from 'node:url'

const HOST = 'git.apy.team'
const ROOT = `https://${HOST}/api/v4`
const PROJECT = `${ROOT}/projects/${encodeURIComponent('platform/experiments/velocity')}`

const c = {
  dim: s => `\x1b[2m${s}\x1b[22m`, bold: s => `\x1b[1m${s}\x1b[22m`,
  green: s => `\x1b[32m${s}\x1b[39m`, red: s => `\x1b[31m${s}\x1b[39m`,
  yellow: s => `\x1b[33m${s}\x1b[39m`, blue: s => `\x1b[34m${s}\x1b[39m`, cyan: s => `\x1b[36m${s}\x1b[39m`,
}
const ICON = { success: '✅', failed: '❌', running: '🔄', pending: '⏳', created: '⏳', canceled: '⛔', skipped: '⏭️', manual: '✋' }
const DONE = new Set(['success', 'failed', 'canceled', 'skipped'])

export function bar(fraction, width = 24) {
  const f = Math.max(0, Math.min(1, fraction))
  const full = Math.round(f * width)
  return c.green('█'.repeat(full)) + c.dim('░'.repeat(width - full)) + ` ${String(Math.round(f * 100)).padStart(3)}%`
}

export function dur(seconds) {
  if (!seconds && seconds !== 0) return ''
  const s = Math.round(seconds)
  return s < 60 ? `${s}s` : `${Math.floor(s / 60)}m ${String(s % 60).padStart(2, '0')}s`
}

const clock = () => new Date().toLocaleTimeString('en-US', { hour: 'numeric', minute: '2-digit', second: '2-digit' })

// GitLab job logs carry collapsible-section markers and carriage-return redraws: keep only what a
// person would see on the job page.
export function cleanTrace(text) {
  return text
    .replace(/section_(start|end):\d+:[^\r\n]*\r?/g, '')
    .replace(/\x1b\[0K/g, '')
    .split('\n')
    .map(l => l.split('\r').filter(Boolean).pop() ?? '')
    .filter(l => l.trim() !== '')
}

// Progress: finished jobs count fully; a running job counts by its elapsed time against the same
// job's last successful run, capped so it never shows 100% before it ends.
export function progress(jobs, typical) {
  if (!jobs.length) return 0
  let done = 0
  for (const j of jobs) {
    if (DONE.has(j.status)) done += 1
    else if (j.status === 'running' && j.started_at) {
      const took = (Date.now() - Date.parse(j.started_at)) / 1000
      done += Math.min(0.95, took / (typical[j.name] || 60))
    }
  }
  return done / jobs.length
}

async function token() {
  if (process.env.GITLAB_TOKEN) return process.env.GITLAB_TOKEN
  try {
    const { stdout } = await promisify(execFile)('glab', ['config', 'get', 'token', '--host', HOST], { timeout: 5000 })
    return stdout.trim()
  } catch { return '' }
}

function client(tok) {
  const get = async (url, text = false) => {
    const res = await fetch(url, { headers: { 'PRIVATE-TOKEN': tok }, signal: AbortSignal.timeout(15000) })
    if (!res.ok) throw new Error(`GitLab answered ${res.status}`)
    return text ? res.text() : res.json()
  }
  return {
    latest: branch => get(`${PROJECT}/pipelines?ref=${encodeURIComponent(branch)}&per_page=1`).then(a => a[0]),
    pipeline: (projectId, id) => get(`${ROOT}/projects/${projectId}/pipelines/${id}`),
    commitTitle: sha => get(`${PROJECT}/repository/commits/${sha}`).then(x => x.title).catch(() => ''),
    // The deploy itself runs in a downstream pipeline (trigger job), possibly in another project.
    downstream: id => get(`${PROJECT}/pipelines/${id}/bridges`).then(b => b.map(x => x.downstream_pipeline).filter(Boolean)),
    jobs: (projectId, id) => get(`${ROOT}/projects/${projectId}/pipelines/${id}/jobs?per_page=100`).then(a => a.sort((x, y) => x.id - y.id)),
    trace: (projectId, jobId) => get(`${ROOT}/projects/${projectId}/jobs/${jobId}/trace`, true),
  }
}

// Everything one pipeline needs: its jobs (upstream and downstream) with a log cursor per job.
async function snapshot(api, p) {
  const [own, downs] = await Promise.all([api.jobs(p.project_id, p.id), api.downstream(p.id)])
  const jobs = own.map(j => ({ ...j, projectId: p.project_id }))
  let status = p.status
  for (const d of downs) {
    const [dj, dp] = await Promise.all([api.jobs(d.project_id, d.id), api.pipeline(d.project_id, d.id).catch(() => d)])
    jobs.push(...dj.map(j => ({ ...j, projectId: d.project_id })))
    status = dp.status ?? d.status
  }
  return { jobs, status }
}

async function typicalDurations(api, branch, skipId) {
  const out = {}
  try {
    const res = await fetch(`${PROJECT}/pipelines?ref=${encodeURIComponent(branch)}&status=success&per_page=2`, { headers: { 'PRIVATE-TOKEN': api.tok }, signal: AbortSignal.timeout(15000) })
    const prev = (await res.json()).find(p => p.id !== skipId)
    if (prev) for (const j of (await snapshot(api, prev)).jobs) if (j.duration) out[j.name] = j.duration
  } catch { /* no history: progress falls back to 60s per job */ }
  return out
}

async function main() {
  const args = process.argv.slice(2)
  const opt = (name, def) => { const i = args.indexOf(`--${name}`); return i >= 0 ? args[i + 1] : def }
  const branch = opt('branch', 'dev')
  const delay = Number(opt('delay', 5)) * 1000
  const every = Number(opt('every', 5)) * 1000

  // Look up the login while Go and Vite start, so the first check lands right after the delay.
  const [tok] = await Promise.all([token(), new Promise(r => setTimeout(r, delay))])
  if (!tok) {
    console.log(c.dim('Deploy watch is off: no GitLab login. Run `glab auth login --hostname git.apy.team` to turn it on.'))
    return
  }
  const api = { ...client(tok), tok }

  let watching = null   // { id, started, typical, logged: Map<jobId, lineCount>, lastStatus: Map<jobId, status> }
  let lastSeen = null
  let offline = false

  const start = async p => {
    const title = await api.commitTitle(p.sha)
    watching = { id: p.id, started: Date.parse(p.created_at) || Date.now(), typical: await typicalDurations(api, branch, p.id), logged: new Map(), lastStatus: new Map() }
    console.log(c.cyan(`╭─ 🚀 Deploy #${p.id} started on ${branch}  ${c.dim(p.sha.slice(0, 7))}  ${title}`))
    console.log(c.cyan('│  ') + c.dim(p.web_url))
  }

  const tick = async () => {
    const p = await api.latest(branch)
    if (offline) { console.log(c.green('GitLab is reachable again.')); offline = false }
    if (!p) return

    if (!watching) {
      if (lastSeen === null) {
        // First look: a deploy still running is followed; a finished one is reported once, then
        // it stays quiet until a new one starts. The trigger job finishes at once, so the status
        // that counts is the downstream deploy pipeline's.
        const { status } = await snapshot(api, p)
        if (!DONE.has(status)) { await start(p); return }
        const ago = Math.round((Date.now() - Date.parse(p.updated_at)) / 60000)
        console.log(c.dim(`Last deploy on ${branch}: `) + `${ICON[status] ?? '•'} ${status} ${c.dim(`#${p.id}, ${ago < 1 ? 'just now' : `${ago} min ago`}. Watching for the next one.`)}`)
        lastSeen = p.id
        return
      }
      if (p.id === lastSeen) return
      await start(p)
    }

    const snap = await snapshot(api, { ...p, id: watching.id, project_id: p.project_id })
    for (const j of snap.jobs) {
      const before = watching.lastStatus.get(j.id)
      if (before !== j.status) {
        watching.lastStatus.set(j.id, j.status)
        if (j.status !== 'created' || before) {
          const took = DONE.has(j.status) && j.duration ? c.dim(` in ${dur(j.duration)}`) : ''
          console.log(c.cyan('│  ') + `${ICON[j.status] ?? '•'} ${c.bold(j.name)} ${c.dim(j.stage)} ${j.status}${took}`)
        }
      }
      if (j.status === 'created' || j.status === 'pending' || j.status === 'skipped' || j.status === 'manual') continue
      const lines = cleanTrace(await api.trace(j.projectId, j.id).catch(() => ''))
      const shown = watching.logged.get(j.id) ?? 0
      for (const line of lines.slice(shown)) console.log(c.cyan('│  ') + c.dim(`${j.name} │ `) + line)
      watching.logged.set(j.id, lines.length)
    }

    if (DONE.has(snap.status)) {
      const total = dur((Date.now() - watching.started) / 1000)
      const msg = snap.status === 'success' ? c.green(`✅ Deployed to ${branch} in ${total}`) : c.red(`${ICON[snap.status]} Deploy ${snap.status} after ${total}. Open the link above to see why.`)
      console.log(c.cyan('╰─ ') + msg + c.dim(`  ${clock()}`))
      lastSeen = watching.id
      watching = null
      return
    }
    const finished = snap.jobs.filter(j => DONE.has(j.status)).length
    console.log(c.cyan('│  ') + bar(progress(snap.jobs, watching.typical)) + c.dim(`  ${finished}/${snap.jobs.length} steps, ${dur((Date.now() - watching.started) / 1000)}`))
  }

  for (;;) {
    try { await tick() } catch (e) {
      if (!offline) console.log(c.yellow(`Deploy watch cannot reach GitLab (${e.message}). Will keep trying.`))
      offline = true
    }
    await new Promise(r => setTimeout(r, every))
  }
}

if (import.meta.url === pathToFileURL(process.argv[1]).href) main()
