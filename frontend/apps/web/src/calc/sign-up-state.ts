export type SignUpDraft = { orgName: string; name: string; email: string; password: string }

type SignUpSubmit = { status: 'idle' } | { status: 'submitting' } | { status: 'failed'; message: string }

export type SignUpState = { draft: SignUpDraft; submit: SignUpSubmit }

export type SignUpAction =
  | { type: 'org name changed'; orgName: string }
  | { type: 'name changed'; name: string }
  | { type: 'email changed'; email: string }
  | { type: 'password changed'; password: string }
  | { type: 'submit started' }
  | { type: 'submit failed'; message: string }

// The backend's own floor (`SignupRequest` password), said before
// the request rather than after it.
export const MIN_PASSWORD_LENGTH = 8

export const MISSING_ORG_NAME = 'Enter an organisation name'

export const MISSING_FIELDS = 'Enter your name, email and a password'

export const PASSWORD_TOO_SHORT = `Password must be at least ${MIN_PASSWORD_LENGTH} characters`

const IDLE: SignUpSubmit = { status: 'idle' }

export const initialSignUpState: SignUpState = { draft: { orgName: '', name: '', email: '', password: '' }, submit: IDLE }

export function signUpReducer(state: SignUpState, action: SignUpAction): SignUpState {
  switch (action.type) {
    case 'org name changed':
      return { ...state, draft: { ...state.draft, orgName: action.orgName }, submit: IDLE }
    case 'name changed':
      return { ...state, draft: { ...state.draft, name: action.name }, submit: IDLE }
    case 'email changed':
      return { ...state, draft: { ...state.draft, email: action.email }, submit: IDLE }
    case 'password changed':
      return { ...state, draft: { ...state.draft, password: action.password }, submit: IDLE }
    case 'submit started':
      return { ...state, submit: { status: 'submitting' } }
    case 'submit failed':
      return { ...state, submit: { status: 'failed', message: action.message } }
  }
}

export function signUpProblem(state: SignUpState): string | null {
  const { orgName, name, email, password } = state.draft
  if (!orgName.trim()) return MISSING_ORG_NAME
  if (!name.trim() || !email.trim() || !password) return MISSING_FIELDS
  if (password.length < MIN_PASSWORD_LENGTH) return PASSWORD_TOO_SHORT
  return null
}
