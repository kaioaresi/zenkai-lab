import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { mkdtemp, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import test from 'node:test'

const validator = new URL('./validate-artifacts.mjs', import.meta.url).pathname
const run = (dir, lesson) => execFileSync(process.execPath, [validator, dir, lesson], { encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'] })
const expectFail = (dir, lesson, pattern) => {
  assert.throws(() => run(dir, lesson), (error) => pattern.test(`${error.stderr ?? ''}`))
}

const diagram = (title, body = 'A --> B: success\nB --> A: conflict') => `# ${title}\n\n## Diagrama\n\n${body}\n\n## Legenda\n\nA e B representam responsabilidades distintas.\n\n## Descrição textual\n\nDescrição textual completa com participantes, direção das relações e objetivo desta vista.\n`

const brief = `# Brief\n\n${[
  'Problem statement', 'Business outcome and proposed measure', 'Stakeholders and actors',
  'Three primary flows', 'System responsibilities', 'External dependencies and owners',
  'In scope', 'Out of scope', 'Constraints', 'Assumptions and validation',
  'Risks and responses', 'Open questions'
].map((heading) => `## ${heading}\n\nConteúdo preenchido e específico para esta seção do artefato.`).join('\n\n')}\n`

const qualityRows = [
  ['QA-01','Performance','Patient','Search','Peak','Search','Return slots','p95 <= 500 ms','Must','Proposed'],
  ['QA-02','Correctness','Request','Competes','Concurrent','Booking','One commit','exactly 1 commit','Must','Validated later'],
  ['QA-03','Security','Patient','Reads','Normal','Appointment','Deny','zero data leaked','Must','Proposed'],
  ['QA-04','Operability','Engineer','Starts','Clean','Starter','Healthy','under 10 min','Should','Proposed'],
  ['QA-05','Availability','Patient','Books','Open hours','Booking','Respond','99.5 percent','Should','Proposed']
]
const quality = (rows = qualityRows, fr = 5, inv = 2) => `# Quality\n\n## Functional requirements\n\n${Array.from({length:fr},(_,i)=>`- FR-0${i+1}: comportamento observável completo.`).join('\n')}\n\n## Invariants\n\n${Array.from({length:inv},(_,i)=>`- INV-0${i+1}: condição sempre verdadeira.`).join('\n')}\n\n## Quality scenarios\n\n| ID | Attribute | Source | Stimulus | Environment | Artifact | Response | Measure | Priority | Status/validation |\n|---|---|---|---|---|---|---|---|---|---|\n${rows.map((row)=>`| ${row.join(' | ')} |`).join('\n')}\n\n## Conflicts and accepted trade-offs\n\nCorreção vence latência no caminho de escrita e a consequência foi registrada.\n\n## Acceptance procedure\n\nExecutar workload definido, medir sinal e comparar com limiar proposto.\n`

const csv = `scenario,requests_per_day,peak_factor,average_qps,peak_qps,concurrency_requests,planned_mib_per_year,peak_kib_per_second,notes\nbaseline,1920,5,0.022,0.11,0.055,257,1.1,rounded\nadoption-10x,19200,5,0.222,1.11,0.555,2570,11,linear\ncampaign-100x,192000,20,2.222,44.44,22.22,25700,444.4,load-test\n`
const memo = `# Memo\n\n${['Entradas e unidades','Fórmulas','Arredondamento','Interpretação','Limitações','Decisão suportada','Incertezas conhecidas','Gatilhos de revisão'].map((heading)=>`## ${heading}\n\nAnálise preenchida com requests/s, QPS, KiB e MiB, hipótese e consequência para decisão.`).join('\n\n')}\n`

async function fixture() {
  return mkdtemp(join(tmpdir(), 'alexandria-validator-'))
}

async function validLesson1(dir) {
  await writeFile(join(dir, 'brief.md'), brief)
  await writeFile(join(dir, 'context.md'), diagram('Context'))
}
async function validLesson2(dir, content = quality()) {
  await writeFile(join(dir, 'quality-requirements.md'), content)
  await writeFile(join(dir, 'driver-tree.md'), diagram('Driver tree', 'business outcome --> quality\nbusiness outcome --> constraint'))
}
async function validLesson3(dir, csvContent = csv) {
  await writeFile(join(dir, 'estimates.csv'), csvContent)
  await writeFile(join(dir, 'estimation-memo.md'), memo)
  await writeFile(join(dir, 'context.md'), diagram('Context'))
  await writeFile(join(dir, 'containers.md'), diagram('Containers'))
  await writeFile(join(dir, 'sequence.md'), diagram('Sequence'))
}

for (const [lesson, setup] of [['lesson-01',validLesson1],['lesson-02',validLesson2],['lesson-03',validLesson3]]) {
  test(`positive case: ${lesson}`, async () => {
    const dir = await fixture(); try { await setup(dir); assert.match(run(dir, lesson), new RegExp(`STRUCTURE PASS ${lesson}[\\s\\S]*não foram avaliados[\\s\\S]*CONTENT REVIEW REQUIRED[\\s\\S]*ASSESSMENT PENDING`)) } finally { await rm(dir,{recursive:true,force:true}) }
  })
}

test('rejects missing file', async () => { const dir=await fixture(); try { await writeFile(join(dir,'brief.md'),brief); expectFail(dir,'lesson-01',/arquivo ausente: context\.md/) } finally { await rm(dir,{recursive:true,force:true}) } })
test('rejects empty file', async () => { const dir=await fixture(); try { await writeFile(join(dir,'brief.md'),''); expectFail(dir,'lesson-01',/arquivo vazio/) } finally { await rm(dir,{recursive:true,force:true}) } })
test('rejects empty section', async () => { const dir=await fixture(); try { await validLesson1(dir); await writeFile(join(dir,'brief.md'),brief.replace('## Open questions\n\nConteúdo preenchido e específico para esta seção do artefato.','## Open questions\n')); expectFail(dir,'lesson-01',/seção vazia/) } finally { await rm(dir,{recursive:true,force:true}) } })
test('rejects unfilled original template and placeholders', async () => { const dir=await fixture(); try { await writeFile(join(dir,'brief.md'),'# Brief\n\n## Problem statement\n\nPREENCHER\n'); expectFail(dir,'lesson-01',/placeholder/) } finally { await rm(dir,{recursive:true,force:true}) } })
test('rejects content only in HTML comments', async () => { const dir=await fixture(); try { await writeFile(join(dir,'brief.md'),'<!-- ## Problem statement\ncomplete answer -->'); expectFail(dir,'lesson-01',/apenas em comentário/) } finally { await rm(dir,{recursive:true,force:true}) } })
test('rejects fewer than five functional requirements', async () => { const dir=await fixture(); try { await validLesson2(dir,quality(qualityRows,4,2)); expectFail(dir,'lesson-02',/cinco requisitos/) } finally { await rm(dir,{recursive:true,force:true}) } })
test('rejects fewer than two invariants', async () => { const dir=await fixture(); try { await validLesson2(dir,quality(qualityRows,5,1)); expectFail(dir,'lesson-02',/duas invariantes/) } finally { await rm(dir,{recursive:true,force:true}) } })
test('rejects anything other than exactly three Must drivers', async () => { const dir=await fixture(); try { const rows=qualityRows.map((row)=>[...row]); rows[3][8]='Must'; await validLesson2(dir,quality(rows)); expectFail(dir,'lesson-02',/exatamente três/) } finally { await rm(dir,{recursive:true,force:true}) } })
test('rejects quality scenario without measure', async () => { const dir=await fixture(); try { const rows=qualityRows.map((row)=>[...row]); rows[0][7]=''; await validLesson2(dir,quality(rows)); expectFail(dir,'lesson-02',/measure ausente/) } finally { await rm(dir,{recursive:true,force:true}) } })
test('rejects quality scenario without validation status', async () => { const dir=await fixture(); try { const rows=qualityRows.map((row)=>[...row]); rows[0][9]=''; await validLesson2(dir,quality(rows)); expectFail(dir,'lesson-02',/validation status ausente/) } finally { await rm(dir,{recursive:true,force:true}) } })
test('rejects estimates without units in header', async () => { const dir=await fixture(); try { await validLesson3(dir,csv.replaceAll('_qps','_value').replaceAll('_mib_per_year','_value2').replaceAll('_kib_per_second','_value3').replaceAll('_requests','_value4')); expectFail(dir,'lesson-03',/unidades ausentes/) } finally { await rm(dir,{recursive:true,force:true}) } })
test('rejects missing baseline, 10x or campaign scenario', async () => { const dir=await fixture(); try { await validLesson3(dir,csv.replace('campaign-100x','other')); expectFail(dir,'lesson-03',/cenário ausente campaign-100x/) } finally { await rm(dir,{recursive:true,force:true}) } })
test('rejects diagram without textual description', async () => { const dir=await fixture(); try { await validLesson3(dir); await writeFile(join(dir,'context.md'),'# Context\n\n## Legenda\n\nLegenda longa e válida.\n'); expectFail(dir,'lesson-03',/Descrição textual/) } finally { await rm(dir,{recursive:true,force:true}) } })
test('rejects sequence without success path', async () => { const dir=await fixture(); try { await validLesson3(dir); await writeFile(join(dir,'sequence.md'),diagram('Sequence','A --> B: request\nB --> A: conflict')); expectFail(dir,'lesson-03',/sucesso ausente/) } finally { await rm(dir,{recursive:true,force:true}) } })
test('rejects sequence without conflict path', async () => { const dir=await fixture(); try { await validLesson3(dir); await writeFile(join(dir,'sequence.md'),diagram('Sequence','A --> B: request\nB --> A: success')); expectFail(dir,'lesson-03',/conflito ausente/) } finally { await rm(dir,{recursive:true,force:true}) } })
test('rejects unknown lesson', async () => { const dir=await fixture(); try { expectFail(dir,'lesson-99',/lesson desconhecida/) } finally { await rm(dir,{recursive:true,force:true}) } })
test('rejects invalid directory', () => { expectFail('/path/that/does/not/exist','lesson-01',/diretório inválido/) })
test('rejects missing arguments', () => { assert.throws(()=>execFileSync(process.execPath,[validator],{stdio:['ignore','pipe','pipe']}),(error)=>/argumentos ausentes/.test(`${error.stderr}`)) })
