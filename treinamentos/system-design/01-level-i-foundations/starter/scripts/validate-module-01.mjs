import { access, readFile } from 'node:fs/promises'
import { resolve } from 'node:path'

const root = resolve(import.meta.dirname, '..', '..', 'module-01')
const required = [
  'README.md', 'lesson-01.md', 'lesson-02.md', 'lesson-03.md', 'instructor-guide.md',
  'labs/lab-01.md', 'labs/lab-02.md', 'labs/lab-03.md', 'labs/validate-artifacts.mjs',
  'solo/README.md', 'solo/product-owner-simulator.mjs', 'solo/manual-cards.md',
  'assessments/assessment-01.md', 'assessments/assessment-02.md', 'assessments/assessment-03.md',
  'assessments/module-review.md', 'assessments/assessment-flow.md', 'assessments/rubric-calibration.md',
  'assessments/transfer-assessment.md',
  'solutions/assessment-01-solution.md', 'solutions/assessment-02-solution.md',
  'solutions/assessment-03-solution.md', 'solutions/module-review-solution.md',
  'solutions/transfer-assessment-solution.md', 'solutions/reference-answers.md',
  'pilot/README.md', 'pilot/maturity-criteria.md', 'quality-review/inventory.md',
  'quality-review/beginner-desk-review.md', 'quality-review/instructor-desk-review.md',
  'quality-review/validation-report.md', 'quality-review/final-report.md'
]
const sections = [
  'Contexto do problema','Objetivos observáveis','Pré-requisitos','Vocabulário essencial',
  'Explicação progressiva dos conceitos','Modelo mental','Exemplo resolvido','Diagrama explicado',
  'Alternativas','Trade-offs','Erros comuns','Prática guiada passo a passo','Exercício independente',
  'Comandos necessários','Resultado esperado','Critérios de sucesso','Autoavaliação','Solução comentada',
  'Próxima etapa','Referências complementares'
]

try {
  for (const file of required) await access(resolve(root, file))
  for (const lesson of ['lesson-01.md','lesson-02.md','lesson-03.md']) {
    const content = await readFile(resolve(root, lesson), 'utf8')
    let last = -1
    for (const [index, name] of sections.entries()) {
      const heading = `## ${index + 1}. ${name}`
      const found = content.indexOf(heading)
      if (found <= last) throw new Error(`${lesson}: heading ausente ou fora de ordem: ${heading}`)
      last = found
    }
  }
  const banned = /^##\s+(Resposta(?:-modelo)?|Model response|Gabarito|Solução(?: comentada)?)\b/im
  for (const file of ['assessment-01.md','assessment-02.md','assessment-03.md','module-review.md']) {
    const content = await readFile(resolve(root, 'assessments', file), 'utf8')
    if (banned.test(content)) throw new Error(`assessments/${file}: resposta exposta no enunciado`)
  }
  console.log(`STRUCTURE PASS module-01: ${required.length} arquivos e 20 seções por lesson`)
  console.log('Estrutura válida. Correção, coerência, qualidade dos argumentos e domínio do aluno não foram avaliados.')
  console.log('CONTENT REVIEW REQUIRED')
  console.log('ASSESSMENT PENDING')
} catch (error) {
  console.error(`STRUCTURE FAIL module-01: ${error.message}`)
  console.error('CONTENT REVIEW REQUIRED')
  console.error('ASSESSMENT PENDING')
  process.exitCode = 1
}
