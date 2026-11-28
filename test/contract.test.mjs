// Golden contract suite. Cases: testdata/cases.json. Goldens: testdata/golden/.
// Regenerate goldens:   UPDATE_GOLDEN=1 node --test test/contract.test.mjs
// Run another binary:   ZAID_BIN=./zaid node --test test/contract.test.mjs
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { mkdtempSync, mkdirSync, readFileSync, writeFileSync, rmSync, existsSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, dirname } from 'node:path'
import {
  ROOT, GOLDEN, command, startServer, refusedOrigin, runAll, spawnCollect
} from './lib/harness.mjs'

const CASES = JSON.parse(readFileSync(join(ROOT, 'testdata/cases.json'), 'utf8'))
const UPDATE = process.env.UPDATE_GOLDEN === '1'
const TARGET = process.env.ZAID_BIN

const server = await startServer()
const ctx = { ...server, refused: await refusedOrigin() }
const results = await runAll(CASES, ctx)

CASES.forEach((spec, i) => {
  const file = join(GOLDEN, `${spec.name}.json`)
  const actual = results[i]

  if (UPDATE) {
    mkdirSync(dirname(file), { recursive: true })
    writeFileSync(file, JSON.stringify(actual, null, 2) + '\n')
  }

  test(`contract: ${spec.name}`, () => {
    assert.ok(existsSync(file), `missing golden ${file} (run with UPDATE_GOLDEN=1)`)
    const expected = JSON.parse(readFileSync(file, 'utf8'))
    if (TARGET && spec.lenient) {
      assert.equal(actual.exitCode, expected.exitCode, spec.lenient)
      return
    }
    assert.deepEqual(actual, expected)
  })
})

test('spinner writes to stderr even when stdout is piped, and never pollutes stdout', async () => {
  const env = { PATH: process.env.PATH, ZAID_BASE_URL: `${ctx.origin}/c/9001/slow`, ZAID_MODEL: 'test-model' }
  const [cmd, args] = command(['ask', 'hello'], TARGET)
  const result = await spawnCollect(cmd, args, env)
  assert.equal(result.status, 0)
  assert.match(result.stderr, /Thinking\.\.\./)
  assert.equal(result.stdout, 'Mock reply: <b>bold</b> & "quoted" — नमस्ते\n')
})

test('spinner is suppressed by CI env var and by --json', async () => {
  const base = { PATH: process.env.PATH, ZAID_BASE_URL: `${ctx.origin}/c/9002/slow`, ZAID_MODEL: 'test-model' }
  for (const [env, extra] of [[{ ...base, CI: '1' }, []], [base, ['--json']]]) {
    const [cmd, args] = command(['ask', 'hello', ...extra], TARGET)
    const result = await spawnCollect(cmd, args, env)
    assert.equal(result.status, 0)
    assert.equal(result.stderr, '')
  }
})

const hasScript = spawnSync('sh', ['-c', 'command -v script'], { encoding: 'utf8' }).status === 0
const quote = (s) => `'${s.replaceAll("'", "'\\''")}'`

async function runInTty (cliArgs, scenario) {
  const dir = mkdtempSync(join(tmpdir(), 'zaid-tty-'))
  const errFile = join(dir, 'stderr.txt')
  const [cmd, args] = command(cliArgs, TARGET)
  const inner = `${[cmd, ...args].map(quote).join(' ')} 2>${quote(errFile)}`
  const scriptArgs = process.platform === 'darwin'
    ? ['-q', '/dev/null', 'sh', '-c', inner]
    : ['-qec', `sh -c ${quote(inner)}`, '/dev/null']
  const env = { PATH: process.env.PATH, TERM: 'xterm-256color', ZAID_BASE_URL: `${ctx.origin}/c/9003/${scenario}`, ZAID_MODEL: 'test-model' }
  // `script` needs a real fd for stdin (macOS rejects node's socket pipes).
  const result = await spawnCollect('script', scriptArgs, env, 'ignore')
  const stderr = readFileSync(errFile, 'utf8')
  rmSync(dir, { recursive: true, force: true })
  // macOS `script` echoes the EOF it reads from /dev/null as "^D" plus backspaces.
  let stdout = result.stdout.replace(/^\^D/, '')
  while (stdout.startsWith('\b')) stdout = stdout.slice(1)
  return { ...result, stdout, stderr }
}

test('TTY stdout: input is echoed in color before the streamed reply; spinner goes to stderr', { skip: !hasScript }, async () => {
  const result = await runInTty(['ask', 'hello tty'], 'slow')
  assert.equal(result.status, 0)
  assert.ok(result.stdout.includes('\x1b[1m\x1b[36m'), 'echo should be bold cyan')
  assert.ok(result.stdout.includes('hello tty'), 'input should be echoed')
  assert.ok(result.stdout.indexOf('hello tty') < result.stdout.indexOf('Mock reply'), 'echo precedes reply')
  assert.ok(!result.stdout.includes('Thinking...'), 'spinner must not reach stdout')
  assert.match(result.stderr, /Thinking\.\.\./)
})

test('TTY stdout with --json: no echo, no color, single JSON line', { skip: !hasScript }, async () => {
  const result = await runInTty(['ask', 'hello tty', '--json'], 'ok')
  assert.equal(result.status, 0)
  const lines = result.stdout.split(/\r?\n/).filter(Boolean)
  assert.equal(lines.length, 1)
  assert.ok(!lines[0].includes('\x1b['))
  assert.equal(JSON.parse(lines[0]).input, 'hello tty')
  assert.equal(result.stderr, '')
})
