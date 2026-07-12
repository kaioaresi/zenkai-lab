import assert from 'node:assert/strict'
import { readFile, readdir } from 'node:fs/promises'
import { resolve } from 'node:path'
import test from 'node:test'

const root = resolve(import.meta.dirname, '..')
test('assessments do not expose model answers', async () => {
  const dir = resolve(root, 'assessments')
  const banned = /^##\s+(Resposta(?:-modelo)?|Model response|Gabarito|Solução(?: comentada)?)\b/im
  for (const file of (await readdir(dir)).filter((name)=>name.endsWith('.md'))) {
    assert.doesNotMatch(await readFile(resolve(dir,file),'utf8'), banned, `${file} exposes an answer`)
  }
})
test('validators never emit MODULE APPROVED', async () => {
  for (const file of [resolve(root,'labs','validate-artifacts.mjs'),resolve(root,'..','starter','scripts','validate-module-01.mjs')]) {
    assert.doesNotMatch(await readFile(file,'utf8'), /MODULE APPROVED/i)
  }
})
test('canonical lessons separate structural and pedagogical validation', async () => {
  for (const file of ['lesson-01.md','lesson-02.md','lesson-03.md']) {
    const content = await readFile(resolve(root,file),'utf8')
    assert.match(content,/STRUCTURE PASS/)
    assert.match(content,/não avalia|não foram avaliados/i)
    assert.match(content,/ASSESSMENT PENDING|avaliação pendente/i)
  }
})
