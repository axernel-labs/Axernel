import { describe, expect, it } from 'vitest'
import { PASSWORD_TOO_SHORT } from './form-rules'
import {
  MISSING_FIELDS, MISSING_ORG_NAME, type SignUpAction, initialSignUpState, signUpProblem, signUpReducer,
} from './sign-up-state'

const typed = (...actions: SignUpAction[]) => actions.reduce(signUpReducer, initialSignUpState)
const org = { type: 'org name changed', orgName: 'Analytical Engines' } as const
const name = { type: 'name changed', name: 'Ada Lovelace' } as const
const email = { type: 'email changed', email: 'ada@example.com' } as const
const password = (value: string) => ({ type: 'password changed', password: value }) as const

describe('the sign up form state', () => {
  it.each([
    ['nothing typed', typed(), MISSING_ORG_NAME],
    ['only the organisation', typed(org), MISSING_FIELDS],
    ['a short password', typed(org, name, email, password('abcdefghijk')), PASSWORD_TOO_SHORT],
    ['11 Unicode characters', typed(org, name, email, password('🔑'.repeat(11))), PASSWORD_TOO_SHORT],
    ['more than 72 bytes', typed(org, name, email, password('é'.repeat(37))), 'Password exceeds 72 bytes. Try a shorter password.'],
    ['everything filled', typed(org, name, email, password('abcdefghijkl')), null],
  ])('names the first problem before anything is sent, given %s', (_, state, problem) => {
    expect(signUpProblem(state)).toBe(problem)
  })

  it('keeps every field on a refusal, since the platform names the reason', () => {
    const filled = typed(org, name, email, password('a long enough password'))

    const failed = signUpReducer(filled, { type: 'submit failed', message: 'An account with this email already exists' })

    expect(failed.draft).toEqual(filled.draft)
    expect(failed.submit).toEqual({ status: 'failed', message: 'An account with this email already exists' })
  })
})
