#!/usr/bin/env node
import { readFile, stat } from 'node:fs/promises'
import { resolve } from 'node:path'

const DISCLAIMER = 'Estrutura válida. Correção, coerência, qualidade dos argumentos e domínio do aluno não foram avaliados.'
const PLACEHOLDER = /\b(TODO|TBD|CHANGEME|PREENCHER|PREENCHA|YOUR ANSWER|INSERT HERE)\b|Create `(?:context|driver-tree)\.md`/i

function withoutComments(content) {
  return content.replace(/<!--[\s\S]*?-->/g, '')
}

function meaningful(content) {
  return withoutComments(content)
    .replace(/^\s*```.*$/gm, '')
    .replace(/^\s*[-*]\s*$/gm, '')
    .trim()
}

function section(content, heading) {
  const lines = withoutComments(content).split(/\r?\n/)
  const start = lines.findIndex((line) => line.trim() === `## ${heading}`)
  if (start < 0) return ''
  const relativeEnd = lines.slice(start + 1).findIndex((line) => /^##\s+/.test(line))
  const end = relativeEnd < 0 ? lines.length : start + 1 + relativeEnd
  return lines.slice(start + 1, end).join('\n').trim()
}

function assert(condition, message) {
  if (!condition) throw new Error(message)
}

function assertFilledSection(content, heading, minLength = 20) {
  const value = meaningful(section(content, heading))
  assert(value.length >= minLength, `seção vazia ou insuficiente: ${heading}`)
  assert(!PLACEHOLDER.test(value), `placeholder/texto instrucional encontrado em: ${heading}`)
}

async function loadFile(root, name) {
  const file = resolve(root, name)
  let info
  try { info = await stat(file) } catch { throw new Error(`arquivo ausente: ${name}`) }
  assert(info.isFile(), `não é arquivo: ${name}`)
  assert(info.size > 0, `arquivo vazio: ${name}`)
  const content = await readFile(file, 'utf8')
  assert(meaningful(content).length > 0, `conteúdo apenas em comentário/instrução: ${name}`)
  assert(!PLACEHOLDER.test(withoutComments(content)), `placeholder detectado: ${name}`)
  return content
}

function assertDiagram(content, name, { successConflict = false } = {}) {
  assert(/^# .+/m.test(content), `${name}: título H1 ausente`)
  assertFilledSection(content, 'Descrição textual', 40)
  assertFilledSection(content, 'Legenda', 10)
  if (successConflict) {
    assert(/\b(success|sucesso|confirmad[oa])\b/i.test(withoutComments(content)), `${name}: caminho de sucesso ausente`)
    assert(/\b(conflict|conflito|rejeitad[oa]|ocupado)\b/i.test(withoutComments(content)), `${name}: caminho de conflito ausente`)
  }
}

async function validateLesson01(root) {
  const brief = await loadFile(root, 'brief.md')
  for (const heading of [
    'Problem statement', 'Business outcome and proposed measure', 'Stakeholders and actors',
    'Three primary flows', 'System responsibilities', 'External dependencies and owners',
    'In scope', 'Out of scope', 'Constraints', 'Assumptions and validation',
    'Risks and responses', 'Open questions'
  ]) assertFilledSection(brief, heading)
  const context = await loadFile(root, 'context.md')
  assertDiagram(context, 'context.md')
}

function parseTableRows(content, prefix) {
  return withoutComments(content).split('\n')
    .filter((line) => new RegExp(`^\\|\\s*${prefix}`, 'i').test(line))
    .map((line) => line.split('|').slice(1, -1).map((cell) => cell.trim()))
}

async function validateLesson02(root) {
  const quality = await loadFile(root, 'quality-requirements.md')
  for (const heading of ['Functional requirements', 'Invariants', 'Quality scenarios', 'Conflicts and accepted trade-offs', 'Acceptance procedure']) {
    assertFilledSection(quality, heading)
  }
  const functional = section(quality, 'Functional requirements')
  const invariants = section(quality, 'Invariants')
  assert((functional.match(/\bFR-\d{2}\b/g) ?? []).length >= 5, 'mínimo de cinco requisitos FR-NN não atingido')
  assert((invariants.match(/\bINV-\d{2}\b/g) ?? []).length >= 2, 'mínimo de duas invariantes INV-NN não atingido')
  const rows = parseTableRows(section(quality, 'Quality scenarios'), 'QA-')
  assert(rows.length >= 5, 'mínimo de cinco quality scenarios QA-NN não atingido')
  let must = 0
  for (const [index, row] of rows.entries()) {
    assert(row.length >= 10, `QA row ${index + 1}: colunas insuficientes`)
    assert(row[7]?.length > 0, `QA row ${index + 1}: measure ausente`)
    if (/^must$/i.test(row[8] ?? '')) must += 1
    assert(/proposed|validated/i.test(row[9] ?? ''), `QA row ${index + 1}: validation status ausente`)
  }
  assert(must === 3, `esperados exatamente três drivers Must; encontrados ${must}`)
  const tree = await loadFile(root, 'driver-tree.md')
  assertDiagram(tree, 'driver-tree.md')
  for (const token of ['business outcome', 'quality', 'constraint']) {
    assert(new RegExp(token, 'i').test(withoutComments(tree)), `driver-tree.md: conceito ausente ${token}`)
  }
}

function parseCsv(content) {
  const lines = withoutComments(content).trim().split(/\r?\n/).filter(Boolean)
  assert(lines.length >= 4, 'estimates.csv: header + três cenários obrigatórios')
  const header = lines[0].split(',').map((value) => value.trim())
  return lines.slice(1).map((line) => Object.fromEntries(line.split(',').map((value, index) => [header[index], value.trim()])))
}

async function validateLesson03(root) {
  const csv = await loadFile(root, 'estimates.csv')
  assert(/_(qps|mib_per_year|kib_per_second|requests)/.test(csv.split(/\r?\n/)[0]), 'estimates.csv: unidades ausentes no header')
  const rows = parseCsv(csv)
  for (const scenario of ['baseline', 'adoption-10x', 'campaign-100x']) {
    const row = rows.find((candidate) => candidate.scenario === scenario)
    assert(row, `estimates.csv: cenário ausente ${scenario}`)
    for (const field of ['requests_per_day', 'peak_factor', 'average_qps', 'peak_qps', 'concurrency_requests', 'planned_mib_per_year', 'peak_kib_per_second']) {
      assert(row[field] && Number.isFinite(Number(row[field])), `${scenario}: valor numérico ausente em ${field}`)
    }
  }
  const memo = await loadFile(root, 'estimation-memo.md')
  for (const heading of ['Entradas e unidades', 'Fórmulas', 'Arredondamento', 'Interpretação', 'Limitações', 'Decisão suportada', 'Incertezas conhecidas', 'Gatilhos de revisão']) {
    assertFilledSection(memo, heading)
  }
  assert(/\b(KiB|MiB|requests\/s|QPS)\b/.test(memo), 'estimation-memo.md: unidade explícita ausente')
  assertDiagram(await loadFile(root, 'context.md'), 'context.md')
  assertDiagram(await loadFile(root, 'containers.md'), 'containers.md')
  assertDiagram(await loadFile(root, 'sequence.md'), 'sequence.md', { successConflict: true })
}

async function main() {
  const [portfolioArg, lesson] = process.argv.slice(2)
  if (!portfolioArg || !lesson) throw new Error('argumentos ausentes; uso: validate-artifacts.mjs <portfolio-dir> <lesson-01|lesson-02|lesson-03>')
  const root = resolve(portfolioArg)
  let info
  try { info = await stat(root) } catch { throw new Error(`diretório inválido: ${root}`) }
  assert(info.isDirectory(), `diretório inválido: ${root}`)
  if (lesson === 'lesson-01') await validateLesson01(root)
  else if (lesson === 'lesson-02') await validateLesson02(root)
  else if (lesson === 'lesson-03') await validateLesson03(root)
  else throw new Error(`lesson desconhecida: ${lesson}`)
  console.log(`STRUCTURE PASS ${lesson}`)
  console.log(DISCLAIMER)
  console.log('CONTENT REVIEW REQUIRED')
  console.log('ASSESSMENT PENDING')
}

main().catch((error) => {
  console.error(`STRUCTURE FAIL: ${error.message}`)
  console.error('CONTENT REVIEW REQUIRED')
  console.error('ASSESSMENT PENDING')
  process.exitCode = 1
})
