import { APIErrorCode, type components } from './contract'
import { clearCurrentAccount, setCurrentAccount } from './account-store'
import { platformFetch } from './client'
import { mapUser, type Account } from './mappers/user'
import { withRefusals } from './refusals'

type SignedInUser = components['schemas']['SignedInUser']
type LoginRequest = components['schemas']['LoginRequest']
export type SignupRequest = components['schemas']['SignupRequest']

export type { Account }

// Signing up signs in: the platform creates the account, an organisation and
// a Default project, and sets the login cookies on this response. The tokens
// in the body are for API clients; the browser relies on the cookies only.
export async function signUp(input: SignupRequest): Promise<Account> {
  const response = await withRefusals(
    platformFetch<SignedInUser>('/api/v1/auth/signup', { method: 'POST', body: JSON.stringify(input), skipRefresh: true }),
    {
      [APIErrorCode.account_exists]: 'An account with this email already exists',
      [APIErrorCode.signup_disabled]: 'Sign up is turned off on this platform',
    },
  )
  const account = mapUser(response.user)
  setCurrentAccount(account)
  return account
}

export async function signIn(input: LoginRequest): Promise<Account> {
  const response = await withRefusals(
    platformFetch<SignedInUser>('/api/v1/auth/login', { method: 'POST', body: JSON.stringify(input), skipRefresh: true }),
    { [APIErrorCode.unauthenticated]: 'The email or password is not right' },
  )
  const account = mapUser(response.user)
  setCurrentAccount(account)
  return account
}

// Signing out cannot fail from where the person sits: the account is
// forgotten whether or not the platform answers, because someone who asked
// to leave must not stay signed in here over a dropped network.
export async function signOut(): Promise<void> {
  await platformFetch<void>('/api/v1/auth/logout', { method: 'POST', skipRefresh: true }).catch(() => undefined)
  clearCurrentAccount()
}

/** Where the browser goes to sign in with GitHub. A link, not a request: the
 *  platform redirects to GitHub and back to `returnTo` with the cookies set,
 *  or to `/login?auth_error=<code>` when it fails. */
export function githubSignInPath(returnTo: string): string {
  return `/api/v1/auth/github?return_to=${encodeURIComponent(returnTo)}`
}

/** Messages for the `auth_error` codes the GitHub callback redirects with. */
const GITHUB_ERRORS: Record<string, string> = {
  oauth_denied: 'GitHub sign-in was cancelled.',
  [APIErrorCode.oauth_state_invalid]: 'The GitHub sign-in could not be verified. Try again.',
  [APIErrorCode.oauth_state_expired]: 'The GitHub sign-in took too long. Try again.',
  [APIErrorCode.oauth_provider_failed]: 'GitHub did not answer. Try again.',
  [APIErrorCode.oauth_email_unverified]: 'Your GitHub email is not verified.',
  [APIErrorCode.account_exists]: 'An account with this email already exists. Sign in with your password.',
  [APIErrorCode.signup_disabled]: 'Sign up is turned off on this platform.',
}

export function githubSignInError(code: string): string {
  return GITHUB_ERRORS[code] ?? 'GitHub sign-in failed. Try again.'
}

/**
 * Coming back from GitHub the browser holds the cookies, but this app never
 * saw an answer naming who signed in. Asks the platform, and remembers them.
 * `null` means nobody is signed in, which is not an error.
 */
export async function resumeAccount(): Promise<Account | null> {
  try {
    const account = mapUser(await platformFetch<components['schemas']['User']>('/api/v1/users/current'))
    setCurrentAccount(account)
    return account
  } catch {
    return null
  }
}

/**
 * One cheap authenticated read, so an expired access cookie is renewed before
 * the browser follows a plain link (a download), which cannot renew it: the
 * refresh cookie is only sent to `/api/v1/auth`. Rejects when the login
 * session cannot be renewed, which also signs the person out.
 */
export async function renewLogin(): Promise<void> {
  await platformFetch<components['schemas']['User']>('/api/v1/users/current')
}
