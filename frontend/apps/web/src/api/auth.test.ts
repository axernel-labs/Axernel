// @vitest-environment jsdom
import { http, HttpResponse } from 'msw'
import { setupServer } from 'msw/node'
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest'
import { SESSION_EXPIRED } from '@/lib/auth-events'
import { clearCurrentAccount, getCurrentAccount, type Account } from './account-store'
import { resumeAccount, signIn, signOut, signUp } from './auth'
import { APIErrorCode, type components } from './contract'

const ada: components['schemas']['User'] = { id: 'user-1', name: 'Ada Lovelace', email: 'ada@example.com', hasPassword: true }

const signedIn = () => ({ user: ada, accessToken: 't', accessTokenExpiresAt: '2026-01-01T01:00:00Z', refreshToken: 'r', refreshTokenExpiresAt: '2026-02-01T00:00:00Z' })
const accepted = () => http.post('*/api/v1/auth/login', () => HttpResponse.json(signedIn()))
const refused = (code: APIErrorCode, status: number) => HttpResponse.json({ code, message: 'refused' }, { status })

const server = setupServer()
beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
beforeEach(() => clearCurrentAccount())
afterEach(() => server.resetHandlers())
afterAll(() => server.close())

describe('signing in', () => {
  it('remembers who signed in, and nothing that could make a request', async () => {
    server.use(accepted())

    await signIn({ email: 'ada@example.com', password: 'password' })

    expect(getCurrentAccount()).toEqual({ id: 'user-1', name: 'Ada Lovelace', email: 'ada@example.com' })
    expect(JSON.stringify({ ...localStorage })).not.toMatch(/"t"|"r"|token/i)
  })

  it('says a wrong email or password in words the form can show', async () => {
    server.use(http.post('*/api/v1/auth/login', () => refused(APIErrorCode.unauthenticated, 401)))

    await expect(signIn({ email: 'ada@example.com', password: 'wrong' })).rejects.toThrow('The email or password is not right')
    expect(getCurrentAccount()).toBeNull()
  })
})

describe('signing up', () => {
  it.each([
    [APIErrorCode.account_exists, 409, 'An account with this email already exists'],
    [APIErrorCode.signup_disabled, 403, 'Sign up is turned off on this platform'],
  ])('rewords %s', async (code, status, sentence) => {
    server.use(http.post('*/api/v1/auth/signup', () => refused(code, status)))

    await expect(signUp({ organisationName: 'Analytical Engines', name: 'Ada', email: 'ada@example.com', password: 'a long enough password' })).rejects.toThrow(sentence)
    expect(getCurrentAccount()).toBeNull()
  })
})

describe('signing out', () => {
  it('forgets the account even when the platform cannot be reached', async () => {
    server.use(accepted(), http.post('*/api/v1/auth/logout', () => HttpResponse.error()))
    await signIn({ email: 'ada@example.com', password: 'password' })

    await signOut()

    expect(getCurrentAccount()).toBeNull()
  })

  it('happens by itself when the login session can no longer be renewed', async () => {
    server.use(accepted())
    await signIn({ email: 'ada@example.com', password: 'password' })

    window.dispatchEvent(new Event(SESSION_EXPIRED))

    expect(getCurrentAccount()).toBeNull()
  })
})

describe('signing in with GitHub', () => {
  it('remembers who came back from GitHub with cookies', async () => {
    server.use(http.get('*/api/v1/users/current', () => HttpResponse.json(ada)))

    expect((await resumeAccount())?.name).toBe('Ada Lovelace')
    expect(getCurrentAccount()?.email).toBe('ada@example.com')
  })

  it('finds nobody on an ordinary visit', async () => {
    server.use(
      http.get('*/api/v1/users/current', () => refused(APIErrorCode.unauthenticated, 401)),
      http.post('*/api/v1/auth/refresh', () => refused(APIErrorCode.unauthenticated, 401)),
    )

    expect(await resumeAccount()).toBeNull()
    expect(getCurrentAccount()).toBeNull()
  })
})

describe('another tab', () => {
  function anotherTabStores(account: Account | null) {
    if (account) localStorage.setItem('axernel.currentAccount', JSON.stringify(account))
    else localStorage.removeItem('axernel.currentAccount')
    window.dispatchEvent(new StorageEvent('storage', { key: 'axernel.currentAccount' }))
  }

  it('takes on the account another tab signed in as', async () => {
    server.use(accepted())
    await signIn({ email: 'ada@example.com', password: 'password' })

    anotherTabStores({ id: 'user-2', name: 'Grace Hopper', email: 'grace@example.com' })

    expect(getCurrentAccount()).toEqual({ id: 'user-2', name: 'Grace Hopper', email: 'grace@example.com' })
  })

  it('forgets the account when another tab signs out', async () => {
    server.use(accepted())
    await signIn({ email: 'ada@example.com', password: 'password' })

    anotherTabStores(null)

    expect(getCurrentAccount()).toBeNull()
  })
})
