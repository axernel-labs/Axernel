export type SignInDraft = { email: string; password: string }

type SignInSubmit = { status: 'idle' } | { status: 'submitting' } | { status: 'failed'; message: string }

export type SignInState = { draft: SignInDraft; submit: SignInSubmit }

export type SignInAction =
  | { type: 'email changed'; email: string }
  | { type: 'password changed'; password: string }
  | { type: 'submit started' }
  | { type: 'submit failed'; message: string }

export const MISSING_CREDENTIALS = 'Enter your email and password'

const IDLE: SignInSubmit = { status: 'idle' }

export const initialSignInState: SignInState = { draft: { email: '', password: '' }, submit: IDLE }

// The refusal on a wrong password keeps the email and clears the password:
// the platform cannot say which of the two fields was wrong.
export function signInReducer(state: SignInState, action: SignInAction): SignInState {
  switch (action.type) {
    case 'email changed':
      return { draft: { ...state.draft, email: action.email }, submit: IDLE }
    case 'password changed':
      return { draft: { ...state.draft, password: action.password }, submit: IDLE }
    case 'submit started':
      return { ...state, submit: { status: 'submitting' } }
    case 'submit failed':
      return { draft: { ...state.draft, password: '' }, submit: { status: 'failed', message: action.message } }
  }
}

export function signInProblem(state: SignInState): string | null {
  return state.draft.email.trim() === '' || state.draft.password === '' ? MISSING_CREDENTIALS : null
}
