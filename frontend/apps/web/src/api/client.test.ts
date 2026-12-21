// @vitest-environment jsdom
import { http, HttpResponse } from 'msw'
import { setupServer } from 'msw/node'
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from 'vitest'
import { SESSION_EXPIRED } from '@/lib/auth-events'
import { PlatformRequestError, platformFetch } from './client'

const CURRENT_USER = '*/api/v1/users/current'
const REFRESH = '*/api/v1/auth/refresh'

const server = setupServer()
beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
afterEach(() => server.resetHandlers())
afterAll(() => server.close())

const expired = () => HttpResponse.json({ code: 'unauthenticated', message: 'expired' }, { status: 401 })

/** Refuses until a refresh has happened, the way an expired cookie does. */
function expiredUntilRefreshed() {
  let refreshes = 0
  server.use(
    http.post(REFRESH, () => {
      refreshes += 1
      return HttpResponse.json({ user: { id: 'u', name: 'Ada', email: 'ada@example.com' } })
    }),
    http.get(CURRENT_USER, () => (refreshes === 0 ? expired() : HttpResponse.json({ ok: true }))),
  )
  return { refreshCount: () => refreshes }
}

describe('platformFetch', () => {
  it('sends the login cookies and labels a JSON body', async () => {
    let seen: Request | undefined
    server.use(http.post('*/api/v1/organisations/o/projects', ({ request }) => {
      seen = request
      return HttpResponse.json({ id: 'project-1' }, { status: 201 })
    }))

    await platformFetch('/api/v1/organisations/o/projects', { method: 'POST', body: JSON.stringify({ name: 'Demo' }) })

    expect(seen?.credentials).toBe('include')
    expect(seen?.headers.get('Content-Type')).toBe('application/json')
    expect(seen?.headers.get('Authorization')).toBeNull()
  })

  it('carries the platform error through: status, code and message', async () => {
    server.use(http.get(CURRENT_USER, () => HttpResponse.json({ code: 'secret_in_use', message: 'Busy' }, { status: 409 })))

    const error = await platformFetch('/api/v1/users/current').catch((e: unknown) => e)

    expect(error).toBeInstanceOf(PlatformRequestError)
    expect(error).toMatchObject({ status: 409, code: 'secret_in_use', message: 'Busy' })
  })

  it('raises an unreachable error with no status when the request never lands', async () => {
    server.use(http.get(CURRENT_USER, () => HttpResponse.error()))

    await expect(platformFetch('/api/v1/users/current')).rejects.toMatchObject({
      message: 'Couldn’t connect to Axernel.', status: undefined,
    })
  })

  it.each([204, 202])('returns nothing for an empty %i', async (status) => {
    server.use(http.delete('*/api/v1/projects/p/secrets/s', () => new HttpResponse(null, { status })))

    await expect(platformFetch('/api/v1/projects/p/secrets/s', { method: 'DELETE' })).resolves.toBeUndefined()
  })

  describe('an expired login session', () => {
    it('refreshes once and replays the original request', async () => {
      const { refreshCount } = expiredUntilRefreshed()

      await expect(platformFetch('/api/v1/users/current')).resolves.toEqual({ ok: true })
      expect(refreshCount()).toBe(1)
    })

    it('refreshes once for two requests that expire together', async () => {
      const { refreshCount } = expiredUntilRefreshed()

      await Promise.all([platformFetch('/api/v1/users/current'), platformFetch('/api/v1/users/current')])

      expect(refreshCount()).toBe(1)
    })

    it('announces the sign out and raises the 401 when the refresh is refused', async () => {
      server.use(http.post(REFRESH, expired), http.get(CURRENT_USER, expired))
      const onExpired = vi.fn()
      window.addEventListener(SESSION_EXPIRED, onExpired, { once: true })

      await expect(platformFetch('/api/v1/users/current')).rejects.toMatchObject({ status: 401 })
      expect(onExpired).toHaveBeenCalledOnce()
    })

    it('carries on when the refresh is refused but another tab already renewed the cookies', async () => {
      let asked = 0
      server.use(
        http.post(REFRESH, expired),
        http.get(CURRENT_USER, () => (asked++ === 0 ? expired() : HttpResponse.json({ ok: true }))),
      )
      const onExpired = vi.fn()
      window.addEventListener(SESSION_EXPIRED, onExpired)

      await expect(platformFetch('/api/v1/users/current')).resolves.toEqual({ ok: true })
      expect(onExpired).not.toHaveBeenCalled()
      window.removeEventListener(SESSION_EXPIRED, onExpired)
    })

    it('does not refresh when the caller says a 401 is the answer', async () => {
      server.use(http.post('*/api/v1/auth/login', expired))

      await expect(
        platformFetch('/api/v1/auth/login', { method: 'POST', body: '{}', skipRefresh: true }),
      ).rejects.toMatchObject({ status: 401 })
    })
  })
})
