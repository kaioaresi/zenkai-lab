import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { mkdtemp, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import test from 'node:test'

const cli = new URL('./product-owner-simulator.mjs', import.meta.url).pathname
const run = (...args) => execFileSync(process.execPath, [cli, ...args], { encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'] })

test('reveals a fact only through an appropriate category/question and logs it', async () => {
  const dir = await mkdtemp(join(tmpdir(), 'po-positive-'))
  try {
    const session = join(dir, 'session.json')
    run('start', session)
    assert.match(run('ask', session, 'pain', 'Qual é a dor atual nas planilhas?'), /^FACT:/)
    const stored = JSON.parse(await (await import('node:fs/promises')).readFile(session, 'utf8'))
    assert.equal(stored.questions.length, 1)
    assert.deepEqual(stored.revealed, ['P-01'])
  } finally { await rm(dir, { recursive: true, force: true }) }
})

test('returns unknown for an unsupported question without revealing a fact', async () => {
  const dir = await mkdtemp(join(tmpdir(), 'po-unknown-'))
  try {
    const session = join(dir, 'session.json')
    run('start', session)
    assert.match(run('ask', session, 'pain', 'Qual é a cor preferida?'), /^UNKNOWN: DESCONHECIDO/)
  } finally { await rm(dir, { recursive: true, force: true }) }
})

test('distinguishes an assumption from a fact', async () => {
  const dir = await mkdtemp(join(tmpdir(), 'po-assumption-'))
  try {
    const session = join(dir, 'session.json')
    run('start', session)
    assert.match(run('ask', session, 'volume', 'Qual é o uso e pico esperado?'), /^ASSUMPTION:/)
  } finally { await rm(dir, { recursive: true, force: true }) }
})

test('does not reveal undiscovered facts before a non-empty delivery exists', async () => {
  const dir = await mkdtemp(join(tmpdir(), 'po-close-'))
  try {
    const session = join(dir, 'session.json')
    const empty = join(dir, 'delivery.md')
    run('start', session)
    await writeFile(empty, '')
    assert.throws(() => run('close', session, empty))
    await writeFile(empty, '# Attempt committed\n')
    assert.match(run('close', session, empty), /facts not discovered/)
  } finally { await rm(dir, { recursive: true, force: true }) }
})

test('rejects missing arguments and invalid categories', async () => {
  assert.throws(() => run())
  const dir = await mkdtemp(join(tmpdir(), 'po-invalid-'))
  try {
    const session = join(dir, 'session.json')
    run('start', session)
    assert.throws(() => run('ask', session, 'invalid', 'question'))
  } finally { await rm(dir, { recursive: true, force: true }) }
})
