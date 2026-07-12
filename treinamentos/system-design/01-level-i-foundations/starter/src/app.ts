import Fastify, { type FastifyInstance } from 'fastify'

export function buildApp(): FastifyInstance {
  const app = Fastify({
    logger: process.env.NODE_ENV !== 'test',
    genReqId: (request) => {
      const providedId = request.headers['x-request-id']
      return typeof providedId === 'string' ? providedId : crypto.randomUUID()
    }
  })

  app.get('/', async () => ({
    name: 'alexandria-appointments',
    stage: 'foundation'
  }))

  app.get('/health', async () => ({ status: 'ok' }))

  return app
}
