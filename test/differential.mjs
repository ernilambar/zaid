// Differential suite: run the JS CLI and the Go binary against the same mock
// server and inputs, then diff stdout, stderr, exit code and recorded requests.
//
//   make diff
//   ZAID_GO_BIN=/path/to/zaid node --test test/differential.mjs
//
// Named without .test so `bun test` (the JS stack's gate) does not require a
// Go binary; CI and `make diff` run it explicitly.
//
// Expected differences are allowlisted below and must cite the frozen contract
// (testdata/CONTRACT.md). Everything else is a regression.
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { existsSync } from 'node:fs'
import { join } from 'node:path'
import { ROOT, runCase, startServer, refusedOrigin } from './lib/harness.mjs'

const GO = process.env.ZAID_GO_BIN || join(ROOT, 'zaid')
assert.ok(existsSync(GO), `missing Go binary at ${GO} (run "make build" or set ZAID_GO_BIN)`)

const COMMANDS = [
  'ask', 'shell-cmd', 'function-info', 'pr-summary', 'proofread', 'email-writer',
  'regex', 'nepali-writer', 'summarize', 'explain-error', 'man', 'status'
]

const SCENARIOS = {
  success: '{{BASE}}/ok',
  unauthorized: '{{BASE}}/unauthorized',
  'server-error': '{{BASE}}/server-error',
  refused: '{{REFUSED}}'
}

// inputCases supplies each command with its arg / piped stdin / empty modes.
// Commands that take no free text still get all three: pr-summary ignores
// stdin, and status rejects a positional (both frameworks, same exit code).
function inputCases (command) {
  switch (command) {
    case 'summarize':
      return [
        { mode: 'arg', args: ['{{FIXTURES}}/notes.txt'] },
        { mode: 'stdin', args: [], stdin: 'piped summary text\n' },
        { mode: 'empty', args: [], stdin: '' }
      ]
    case 'pr-summary':
      return [
        { mode: 'arg', args: ['{{FIXTURES}}/sample.diff'] },
        { mode: 'stdin', args: [], stdin: 'ignored piped input\n' },
        { mode: 'empty', args: [], stdin: '' }
      ]
    case 'status':
      return [
        { mode: 'arg', args: ['ignored'] },
        { mode: 'stdin', args: [], stdin: 'ignored piped input\n' },
        { mode: 'empty', args: [], stdin: '' }
      ]
    default:
      return [
        { mode: 'arg', args: ['matrix input text'] },
        { mode: 'stdin', args: [], stdin: 'piped matrix input\n' },
        { mode: 'empty', args: [], stdin: '' }
      ]
  }
}

function matrixCases () {
  const cases = []
  for (const command of COMMANDS) {
    for (const input of inputCases(command)) {
      for (const format of ['text', 'json']) {
        for (const [scenario, baseUrl] of Object.entries(SCENARIOS)) {
          const args = [command, ...input.args]
          if (format === 'json') args.push('--json')
          cases.push({
            name: `matrix/${command}/${input.mode}/${format}/${scenario}`,
            args,
            stdin: input.stdin ?? '',
            env: { ZAID_BASE_URL: baseUrl }
          })
        }
      }
    }
  }
  return cases
}

const FRAMEWORK_CASES = [
  { name: 'framework/version', args: ['--version'] },
  { name: 'framework/help', args: ['--help'] },
  { name: 'framework/no-command', args: [] },
  { name: 'framework/unknown-command', args: ['bogus-command'] },
  { name: 'framework/unknown-flag', args: ['ask', 'hello', '--bogus'] },
  // yargs' completion takes no shell (always bash); cobra's requires one.
  { name: 'framework/completion', args: ['completion'], goArgs: ['completion', 'bash'] },
  ...COMMANDS.map((command) => ({ name: `framework/help/${command}`, args: [command, '--help'] }))
]

// Expected differences. `fields` lists what may differ; exit codes and request
// shapes are always compared. An entry that matches nothing fails the suite.
const ALLOWED = [
  { name: 'framework/version', fields: ['stdout'], reason: 'version string changes at cutover (CONTRACT #31)' },
  { name: 'framework/help', fields: ['stdout'], reason: 'yargs vs cobra help formatting (CONTRACT #31)' },
  { name: /^framework\/help\//, fields: ['stdout'], reason: 'yargs vs cobra help formatting (CONTRACT #31)' },
  { name: 'framework/no-command', fields: ['stdout', 'stderr'], reason: 'yargs vs cobra usage formatting (CONTRACT #31)' },
  { name: 'framework/unknown-command', fields: ['stdout', 'stderr'], reason: 'framework parse-error text (CONTRACT #31)' },
  { name: 'framework/unknown-flag', fields: ['stdout', 'stderr'], reason: 'framework parse-error text (CONTRACT #31)' },
  { name: /^framework\/completion/, fields: ['stdout'], reason: 'completion scripts are framework-generated (CONTRACT #31)' },
  { name: /^matrix\/status\/arg\//, fields: ['stdout', 'stderr'], reason: 'framework parse-error text (CONTRACT #31)' },
  { name: /\/refused$/, fields: ['stdout', 'stderr'], reason: 'transport error text is runtime-specific (CONTRACT #1)' }
]

for (const entry of ALLOWED) entry.matched = false

function allowedFields (name) {
  return ALLOWED.find((entry) =>
    (typeof entry.name === 'string' ? entry.name === name : entry.name.test(name))
  )
}

function collectDiffs (name, js, go) {
  const diffs = []
  if (js.exitCode !== go.exitCode) {
    diffs.push({ field: 'exitCode', js: js.exitCode, go: go.exitCode, allowed: false })
  }

  for (const field of ['stdout', 'stderr']) {
    if (js[field] === go[field]) continue
    const entry = allowedFields(name)
    const allowed = Boolean(entry?.fields.includes(field))
    if (allowed) entry.matched = true
    diffs.push({ field, js: js[field], go: go[field], allowed })
  }

  if (JSON.stringify(js.requests) !== JSON.stringify(go.requests)) {
    diffs.push({ field: 'requests', js: js.requests, go: go.requests, allowed: false })
  }

  return diffs
}

const cases = [...matrixCases(), ...FRAMEWORK_CASES]
const server = await startServer()
const ctx = { ...server, refused: await refusedOrigin() }

const results = new Array(cases.length)
let next = 0
const worker = async () => {
  while (next < cases.length) {
    const i = next++
    const spec = cases[i]
    const goSpec = spec.goArgs ? { ...spec, args: spec.goArgs } : spec
    const js = await runCase(spec, i * 2, ctx, null)
    const go = await runCase(goSpec, i * 2 + 1, ctx, GO)
    results[i] = { js, go }
  }
}
await Promise.all(Array.from({ length: 8 }, worker))

cases.forEach((spec, i) => {
  test(`differential: ${spec.name}`, () => {
    const { js, go } = results[i]
    const diffs = collectDiffs(spec.name, js, go)
    const unexpected = diffs.filter((diff) => !diff.allowed)
    if (unexpected.length === 0) return

    const details = unexpected.map((diff) =>
      `${diff.field}\n  JS: ${JSON.stringify(diff.js)}\n  Go: ${JSON.stringify(diff.go)}`
    ).join('\n')
    assert.fail(`${spec.name}: unexpected difference\n${details}`)
  })
})

test('differential: every allowlist entry is used', () => {
  const stale = ALLOWED.filter((entry) => !entry.matched).map((entry) => String(entry.name))
  assert.deepEqual(stale, [], `stale allowlist entries: ${stale.join(', ')}`)
})
