import { describe, expect, it } from 'vitest'
import { MISSING_CREDENTIALS, type SignInAction, initialSignInState, signInProblem, signInReducer } from './sign-in-state'

const TYPED_IN: SignInAction[] = [
  { type: 'email changed', email: 'ada@example.com' },
  { type: 'password changed', password: 'password' },
]

const filled = () => TYPED_IN.reduce(signInReducer, initialSignInState)

describe('the sign in form state', () => {
  it('names missing credentials before anything is sent', () => {
    expect([signInProblem(initialSignInState), signInProblem(filled())]).toEqual([MISSING_CREDENTIALS, null])
  })

  it('keeps the email and clears the password on a refusal', () => {
    const failed = signInReducer(filled(), { type: 'submit failed', message: 'The email or password is not right' })

    expect([failed.draft, failed.submit]).toEqual([
      { email: 'ada@example.com', password: '' },
      { status: 'failed', message: 'The email or password is not right' },
    ])
  })

  it('clears a refusal once the person types again', () => {
    const failed = signInReducer(filled(), { type: 'submit failed', message: 'The email or password is not right' })

    expect(signInReducer(failed, { type: 'password changed', password: 'another' }).submit).toEqual({ status: 'idle' })
  })
})
