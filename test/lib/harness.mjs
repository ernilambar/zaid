// Shared harness for the golden contract suite and the differential suite.
// Mock OpenAI server, fixture paths, git repo setups and one runner that
// spawns a CLI and records stdout, stderr, exit code and requests.
import { spawn, spawnSync } from 'node:child_process'
import { createServer } from 'node:http'
import { fileURLToPath } from 'node:url'
import { mkdtempSync, readFileSync, rmSync, realpathSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

export const ROOT = fileURLToPath(new URL('../../', import.meta.url))
const CLI = join(ROOT, 'src/index.mjs')
const FIXTURES = join(ROOT, 'testdata/fixtures')
export const GOLDEN = join(ROOT, 'testdata/golden')

// The shipped artifact is a Bun-compiled binary, so the contract is pinned to
// the Bun runtime.
const BUN = process.versions.bun ? process.execPath : 'bun'
const RECORDED_HEADERS = ['authorization', 'content-type', 'x-opencode-session']
const SESSION_RE = /^ses_[0-9a-f]{32}$/
const DEFAULT_ENV = { ZAID_BASE_URL: '{{BASE}}/ok', ZAID_MODEL: 'test-model' }
const GIT_ENV = {
  GIT_CONFIG_GLOBAL: '/dev/null',
  GIT_CONFIG_NOSYSTEM: '1',
  GIT_AUTHOR_NAME: 'zaid',
  GIT_AUTHOR_EMAIL: 'zaid@example.test',
  GIT_AUTHOR_DATE: '2026-01-01T00:00:00Z',
  GIT_COMMITTER_NAME: 'zaid',
  GIT_COMMITTER_EMAIL: 'zaid@example.test',
  GIT_COMMITTER_DATE: '2026-01-01T00:00:00Z'
}

const fixture = (name) => readFileSync(join(FIXTURES, name))

// command resolves a run target. target is an explicit binary (Go) or empty
// for the JS CLI under Bun.
export function command (args, target) {
  return target ? [target, args] : [BUN, [CLI, ...args]]
}

// Mock OpenAI-compatible server. URL shape: /c/<caseId>/<scenario>/<endpoint>
function respond (scenario, url, body, res) {
  const send = (status, type, data, extra = {}) => {
    res.writeHead(status, { 'content-type': type, ...extra })
    res.end(data)
  }
  const error = (status, message, extra) =>
    send(status, 'application/json', JSON.stringify({ error: { message, type: 'mock_error' } }), extra)

  if (scenario === 'unauthorized') return error(401, 'Invalid API key')
  if (scenario === 'server-error') return error(500, 'Upstream exploded', { 'retry-after-ms': '1' })
  if (scenario === 'not-found') return send(404, 'text/plain', 'nope')
  if (scenario === 'slow') return setTimeout(() => respond('ok', url, body, res), 500)

  if (url.endsWith('.html')) return send(200, 'text/html; charset=utf-8', fixture('article.html'))
  if (url.endsWith('/models')) return send(200, 'application/json', fixture('models.json'))
  if (url.endsWith('/chat/completions')) {
    if (!body?.stream) return send(200, 'application/json', fixture('chat.json'))
    // Dribble the stream in small chunks so parsers must handle split lines.
    const data = fixture(scenario === 'sse-edge' ? 'stream-edge.sse' : 'stream.sse')
    res.writeHead(200, { 'content-type': 'text/event-stream', 'cache-control': 'no-cache' })
    let offset = 0
    const pump = () => {
      if (offset >= data.length) return res.end()
      res.write(data.subarray(offset, offset + 16))
      offset += 16
      setImmediate(pump)
    }
    return pump()
  }
  send(404, 'text/plain', 'unknown endpoint')
}

export async function startServer () {
  const log = new Map()
  const server = createServer((req, res) => {
    const chunks = []
    req.on('data', (chunk) => chunks.push(chunk))
    req.on('end', () => {
      const match = req.url.match(/^\/c\/(\d+)\/([^/?]+)/)
      if (!match) return res.writeHead(404).end()
      const [prefix, id, scenario] = match
      const raw = Buffer.concat(chunks).toString('utf8')
      let body = null
      if (raw) {
        try { body = JSON.parse(raw) } catch { body = raw }
      }
      const headers = {}
      for (const name of RECORDED_HEADERS) {
        if (req.headers[name] !== undefined) headers[name] = req.headers[name]
      }
      if (!log.has(id)) log.set(id, [])
      log.get(id).push({ method: req.method, path: req.url.slice(prefix.length - scenario.length - 1), headers, body })
      respond(scenario, req.url, body, res)
    })
  })
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve))
  server.unref()
  return { origin: `http://127.0.0.1:${server.address().port}`, requests: (id) => log.get(String(id)) ?? [] }
}

export async function refusedOrigin () {
  const server = createServer()
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve))
  const origin = `http://127.0.0.1:${server.address().port}`
  await new Promise((resolve) => server.close(resolve))
  return origin
}

function setupRepo (kind, cwd) {
  const env = { PATH: process.env.PATH, HOME: cwd, ...GIT_ENV }
  const git = (...args) => {
    const result = spawnSync('git', args, { cwd, env, encoding: 'utf8' })
    if (result.status !== 0) throw new Error(`git ${args.join(' ')}: ${result.stderr}`)
  }
  const write = (file, text) => writeFileSync(join(cwd, file), text)
  const feature = () => {
    git('init', '-q', '-b', 'main')
    write('a.txt', 'alpha\n')
    git('add', '-A')
    git('commit', '-q', '-m', 'base')
    git('checkout', '-q', '-b', 'feature')
    write('a.txt', 'alpha\nbeta\n')
    write('b.txt', 'new file\n')
    git('add', '-A')
    git('commit', '-q', '-m', 'change')
  }

  switch (kind) {
    case 'empty':
      git('init', '-q', '-b', 'main')
      break
    case 'unrelated':
      git('init', '-q', '-b', 'base-branch')
      git('commit', '-q', '--allow-empty', '-m', 'on branch a')
      git('checkout', '-q', '--orphan', 'unrelated')
      git('commit', '-q', '--allow-empty', '-m', 'on branch b')
      break
    case 'feature':
      feature()
      break
    case 'origin-head':
      feature()
      git('update-ref', 'refs/remotes/origin/main', 'main')
      git('symbolic-ref', 'refs/remotes/origin/HEAD', 'refs/remotes/origin/main')
      break
    case 'trunk-dirty':
      git('init', '-q', '-b', 'trunk')
      write('a.txt', 'alpha\n')
      git('add', '-A')
      git('commit', '-q', '-m', 'base')
      write('a.txt', 'alpha\ngamma\n')
      break
    default:
      throw new Error(`unknown repo setup: ${kind}`)
  }
}

// runCase executes spec (same shape as testdata/cases.json) under id against
// ctx. Outputs are normalized so two runs with different mock ids compare.
export function runCase (spec, id, ctx, target = process.env.ZAID_BIN) {
  const cwd = realpathSync(mkdtempSync(join(tmpdir(), 'zaid-contract-')))
  if (spec.repo) setupRepo(spec.repo, cwd)

  const base = `${ctx.origin}/c/${id}`
  const sub = (s) => s.replaceAll('{{BASE}}', base).replaceAll('{{REFUSED}}', ctx.refused).replaceAll('{{FIXTURES}}', FIXTURES)
  const norm = (s) => s.replaceAll(base, '{{BASE}}').replaceAll(ctx.refused, '{{REFUSED}}').replaceAll(FIXTURES, '{{FIXTURES}}').replaceAll(cwd, '{{CWD}}')

  // CI=1 disables the spinner so stderr is deterministic; spinner behaviour
  // has its own tests in contract.test.mjs.
  const env = { PATH: process.env.PATH, HOME: cwd, CI: '1', ...GIT_ENV }
  for (const [key, value] of Object.entries({ ...DEFAULT_ENV, ...spec.env })) {
    if (value === null) delete env[key]
    else env[key] = sub(value)
  }

  const [cmd, args] = command((spec.args ?? []).map(sub), target)

  return new Promise((resolve) => {
    const child = spawn(cmd, args, { cwd, env })
    let stdout = ''
    let stderr = ''
    child.stdout.setEncoding('utf8')
    child.stderr.setEncoding('utf8')
    child.stdout.on('data', (chunk) => { stdout += chunk })
    child.stderr.on('data', (chunk) => { stderr += chunk })
    // Commands that never read stdin (status, pr-summary) exit while the pipe
    // is still open; EPIPE is expected and irrelevant.
    child.stdin.on('error', () => {})
    child.stdin.end(sub(spec.stdin ?? ''))
    child.on('close', (exitCode) => {
      rmSync(cwd, { recursive: true, force: true })
      const sessions = []
      const requests = JSON.parse(norm(JSON.stringify(ctx.requests(id))))
      for (const request of requests) {
        const session = request.headers['x-opencode-session']
        if (session === undefined || !SESSION_RE.test(session)) continue
        if (!sessions.includes(session)) sessions.push(session)
        request.headers['x-opencode-session'] = `ses_<hex32 #${sessions.indexOf(session) + 1}>`
      }
      resolve({ exitCode, stdout: norm(stdout), stderr: norm(stderr), requests })
    })
  })
}

export async function runAll (cases, ctx, limit = 8, target) {
  const results = new Array(cases.length)
  let next = 0
  const worker = async () => {
    while (next < cases.length) {
      const i = next++
      results[i] = await runCase(cases[i], i, ctx, target)
    }
  }
  await Promise.all(Array.from({ length: limit }, worker))
  return results
}

export function spawnCollect (cmd, args, env, stdin = 'pipe') {
  return new Promise((resolve) => {
    const child = spawn(cmd, args, { env, stdio: [stdin, 'pipe', 'pipe'] })
    let stdout = ''
    let stderr = ''
    child.stdout.setEncoding('utf8')
    child.stderr.setEncoding('utf8')
    child.stdout.on('data', (chunk) => { stdout += chunk })
    child.stderr.on('data', (chunk) => { stderr += chunk })
    child.stdin?.end()
    child.on('close', (status) => resolve({ status, stdout, stderr }))
  })
}
