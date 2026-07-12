import { afterEach, describe, expect, it } from 'vitest'
import { buildApp } from '../src/app.js'

const apps: ReturnType<typeof buildApp>[] = []

afterEach(async () => {
  await Promise.all(apps.splice(0).map(async (app) => app.close()))
})

describe('foundation starter', () => {
  it('returns the training stage', async () => {
    const app = buildApp()
    apps.push(app)

    const response = await app.inject({ method: 'GET', url: '/' })

    expect(response.statusCode).toBe(200)
    expect(response.json()).toEqual({
      name: 'alexandria-appointments',
      stage: 'foundation'
    })
  })

  it('returns a positive health response', async () => {
    const app = buildApp()
    apps.push(app)

    const response = await app.inject({ method: 'GET', url: '/health' })

    expect(response.statusCode).toBe(200)
    expect(response.json()).toEqual({ status: 'ok' })
  })

  it('returns 404 for an unknown route', async () => {
    const app = buildApp()
    apps.push(app)

    const response = await app.inject({ method: 'GET', url: '/not-found' })

    expect(response.statusCode).toBe(404)
  })
})
