import { access, readdir, readFile } from 'node:fs/promises'
import { dirname, extname, resolve } from 'node:path'

const courseRoot = resolve(import.meta.dirname, '..', '..', '..')
const problems = []
async function walk(dir) {
  const files = []
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    if (['node_modules','dist'].includes(entry.name)) continue
    const full = resolve(dir, entry.name)
    if (entry.isDirectory()) files.push(...await walk(full))
    else if (extname(entry.name) === '.md') files.push(full)
  }
  return files
}
for (const file of await walk(courseRoot)) {
  const content = await readFile(file, 'utf8')
  for (const match of content.matchAll(/\]\(([^)]+)\)/g)) {
    const link = match[1].split('#')[0]
    if (!link || /^(https?:|mailto:)/.test(link) || /[{}]/.test(link)) continue
    try { await access(resolve(dirname(file), decodeURIComponent(link))) }
    catch { problems.push(`${file}: ${match[1]}`) }
  }
}
if (problems.length) {
  console.error('STRUCTURE FAIL links:')
  for (const problem of problems) console.error(`- ${problem}`)
  process.exitCode = 1
} else console.log('STRUCTURE PASS links: todos os links relativos do curso existem')
