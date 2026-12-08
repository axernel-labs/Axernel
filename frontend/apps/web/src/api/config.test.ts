// @vitest-environment jsdom
import { http, HttpResponse } from 'msw'
import { setupServer } from 'msw/node'
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from 'vitest'

const offered = { githubSignInEnabled: true, signupEnabled: false }

const server = setupServer()
beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
afterEach(() => server.resetHandlers())
afterAll(() => server.close())

// The config is kept for the page load, so each test starts from a fresh module.
async function freshPage() {
  vi.resetModules()
  return (await import('./config')).getAppConfig
}

describe('reading the platform config', () => {
  it('asks the platform once per page load', async () => {
    let asked = 0
    server.use(
      http.get('*/api/v1/config', () => {
        asked += 1
        return HttpResponse.json(offered)
      }),
    )
    const getAppConfig = await freshPage()

    expect([await getAppConfig(), await getAppConfig()]).toEqual([offered, offered])
    expect(asked).toBe(1)
  })

  it('asks again after a read that failed', async () => {
    const getAppConfig = await freshPage()
    server.use(http.get('*/api/v1/config', () => HttpResponse.json({ code: 'internal', message: 'down' }, { status: 500 }), { once: true }))
    await expect(getAppConfig()).rejects.toThrow()

    server.use(http.get('*/api/v1/config', () => HttpResponse.json(offered)))

    expect(await getAppConfig()).toEqual(offered)
  })
})
