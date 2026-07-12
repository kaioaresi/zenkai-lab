#!/usr/bin/env node
import { access, readFile, stat, writeFile } from 'node:fs/promises'
import { resolve } from 'node:path'

const factsUrl = new URL('./product-owner-facts.json', import.meta.url)
const facts = JSON.parse(await readFile(factsUrl, 'utf8'))
const [command, ...args] = process.argv.slice(2)

function usage() {
  return [
    'Usage:',
    '  node product-owner-simulator.mjs categories',
    '  node product-owner-simulator.mjs start <session.json>',
    '  node product-owner-simulator.mjs ask <session.json> <category> "<question>"',
    '  node product-owner-simulator.mjs status <session.json>',
    '  node product-owner-simulator.mjs close <session.json> <committed-delivery-file>'
  ].join('\n')
}

async function loadSession(path) {
  const content = await readFile(resolve(path), 'utf8')
  return JSON.parse(content)
}

async function saveSession(path, session) {
  await writeFile(resolve(path), `${JSON.stringify(session, null, 2)}\n`)
}

function normalize(value) {
  return value.normalize('NFD').replace(/\p{Diacritic}/gu, '').toLowerCase()
}

try {
  if (command === 'categories') {
    console.log(Object.keys(facts.categories).join('\n'))
  } else if (command === 'start') {
    const [sessionPath] = args
    if (!sessionPath) throw new Error(usage())
    await saveSession(sessionPath, { version: 1, questions: [], revealed: [], closed: false })
    console.log(`SESSION CREATED ${resolve(sessionPath)}`)
  } else if (command === 'ask') {
    const [sessionPath, category, ...questionParts] = args
    const question = questionParts.join(' ').trim()
    if (!sessionPath || !category || !question) throw new Error(usage())
    const entries = facts.categories[category]
    if (!entries) throw new Error(`UNKNOWN CATEGORY ${category}`)
    const session = await loadSession(sessionPath)
    if (session.closed) throw new Error('SESSION CLOSED')
    const normalized = normalize(question)
    const match = entries.find((entry) => entry.keywords.some((keyword) => normalized.includes(normalize(keyword))))
    const response = match ?? { id: null, kind: 'UNKNOWN', answer: 'DESCONHECIDO: o cenário não fornece essa informação.' }
    session.questions.push({ category, question, responseId: response.id, kind: response.kind, answer: response.answer })
    if (response.id && !session.revealed.includes(response.id)) session.revealed.push(response.id)
    await saveSession(sessionPath, session)
    console.log(`${response.kind}: ${response.answer}`)
  } else if (command === 'status') {
    const [sessionPath] = args
    if (!sessionPath) throw new Error(usage())
    const session = await loadSession(sessionPath)
    console.log(`QUESTIONS ${session.questions.length}`)
    console.log(`REVEALED ${session.revealed.join(',') || 'none'}`)
    console.log(`CLOSED ${session.closed}`)
  } else if (command === 'close') {
    const [sessionPath, deliveryPath] = args
    if (!sessionPath || !deliveryPath) throw new Error(usage())
    await access(resolve(deliveryPath))
    const delivery = await stat(resolve(deliveryPath))
    if (delivery.size === 0) throw new Error('DELIVERY EMPTY: record a real attempt before closing')
    const session = await loadSession(sessionPath)
    session.closed = true
    session.delivery = resolve(deliveryPath)
    await saveSession(sessionPath, session)
    const all = Object.values(facts.categories).flat()
    const missed = all.filter((entry) => !session.revealed.includes(entry.id))
    console.log('SESSION CLOSED — facts not discovered before delivery:')
    for (const entry of missed) console.log(`${entry.id} ${entry.kind}: ${entry.answer}`)
  } else {
    throw new Error(usage())
  }
} catch (error) {
  console.error(`ERROR: ${error.message}`)
  process.exitCode = 2
}
