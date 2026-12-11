import { http, HttpResponse, type HttpHandler } from 'msw'
import { APIErrorCode, type components } from '@/api/contract'
import { newId, PREVIEW_USER_ID, refused } from '../respond'

type AppConfig = components['schemas']['AppConfig']
type User = components['schemas']['User']
type SignedInUser = components['schemas']['SignedInUser']
type LoginRequest = components['schemas']['LoginRequest']
type SignupRequest = components['schemas']['SignupRequest']

export type PreviewAccount = User & { password: string }

// The account the preview tells a person to sign in as.
const previewAccount: PreviewAccount = { id: PREVIEW_USER_ID, name: 'Ada Lovelace', email: 'ada@example.com', hasPassword: true, password: 'password' }

// The real login session is an HttpOnly cookie, which a mocked response
// cannot set. The preview stands in for it with the signed-in account's id,
// kept in `sessionStorage` so a reload keeps the person signed in.
const SIGNED_IN_KEY = 'axernel.previewSignedIn'

const sameEmail = (left: string, right: string) => left.trim().toLowerCase() === right.trim().toLowerCase()

function signedInAs({ password: _password, ...user }: PreviewAccount): SignedInUser {
  const later = new Date(Date.now() + 3_600_000).toISOString()
  return { user, accessToken: 'preview-access', accessTokenExpiresAt: later, refreshToken: 'preview-refresh', refreshTokenExpiresAt: later }
}

const notSignedIn = () => refused(401, APIErrorCode.unauthenticated, 'Authentication is required.')

// `accounts` grows as the preview signs people up; it lives as long as the tab's JS does.
export function authHandlers(accounts: PreviewAccount[] = [previewAccount]): HttpHandler[] {
  const signedIn = () => accounts.find((account) => account.id === sessionStorage.getItem(SIGNED_IN_KEY))

  return [
    http.post('/api/v1/auth/signup', async ({ request }) => {
      const input = (await request.json()) as SignupRequest
      if (accounts.some((account) => sameEmail(account.email, input.email))) {
        return refused(409, APIErrorCode.account_exists, 'An account with this email already exists.')
      }
      const account: PreviewAccount = { id: newId(), name: input.name, email: input.email, hasPassword: true, password: input.password }
      accounts.push(account)
      sessionStorage.setItem(SIGNED_IN_KEY, account.id)
      return HttpResponse.json<SignedInUser>(signedInAs(account), { status: 201 })
    }),
    http.post('/api/v1/auth/login', async ({ request }) => {
      const input = (await request.json()) as LoginRequest
      const account = accounts.find((candidate) => sameEmail(candidate.email, input.email) && candidate.password === input.password)
      if (!account) return refused(401, APIErrorCode.unauthenticated, 'Invalid email or password.')
      sessionStorage.setItem(SIGNED_IN_KEY, account.id)
      return HttpResponse.json<SignedInUser>(signedInAs(account))
    }),
    http.post('/api/v1/auth/refresh', () => {
      const account = signedIn()
      return account ? HttpResponse.json<SignedInUser>(signedInAs(account)) : notSignedIn()
    }),
    http.post('/api/v1/auth/logout', () => {
      sessionStorage.removeItem(SIGNED_IN_KEY)
      return new HttpResponse(null, { status: 204 })
    }),
    // Preview data has no GitHub to redirect to.
    http.get('/api/v1/config', () => HttpResponse.json<AppConfig>({ githubSignInEnabled: false, signupEnabled: true })),
    http.get('/api/v1/users/current', () => {
      const account = signedIn()
      return account ? HttpResponse.json<User>(signedInAs(account).user) : notSignedIn()
    }),
    http.post('/api/v1/users/current/password', () => {
      sessionStorage.removeItem(SIGNED_IN_KEY)
      return new HttpResponse(null, { status: 204 })
    }),
  ]
}
