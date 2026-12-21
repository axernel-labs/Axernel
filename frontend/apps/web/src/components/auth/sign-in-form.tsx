import { type FormEvent, useReducer } from 'react'
import { Link } from 'react-router-dom'
import { FieldError, FieldShell } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { PasswordInput } from '@/components/ui/password-input'
import { ROUTES } from '@/lib/routes'
import { type SignInDraft, initialSignInState, signInProblem, signInReducer } from '@/calc/sign-in-state'

const EMAIL_ID = 'sign-in-email'
const PASSWORD_ID = 'sign-in-password'

export function SignInForm({ signupOffered, returnTo, onSubmit }: { signupOffered: boolean; returnTo?: string; onSubmit: (draft: SignInDraft) => Promise<void> }) {
  const [state, dispatch] = useReducer(signInReducer, initialSignInState)
  const failure = state.submit.status === 'failed' ? state.submit.message : null

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const problem = signInProblem(state)
    if (problem) {
      dispatch({ type: 'submit failed', message: problem })
      return
    }
    dispatch({ type: 'submit started' })
    try {
      await onSubmit(state.draft)
    } catch (error) {
      dispatch({ type: 'submit failed', message: error instanceof Error ? error.message : 'Couldn’t sign in. Try again.' })
    }
  }

  return (
    <form aria-label="Sign in" noValidate className="flex flex-col gap-4" onSubmit={(event) => void submit(event)}>
      <FieldShell label="Email" htmlFor={EMAIL_ID} required>
        <Input
          id={EMAIL_ID}
          type="email"
          autoComplete="username"
          placeholder="ada@example.com"
          value={state.draft.email}
          onChange={(event) => dispatch({ type: 'email changed', email: event.target.value })}
        />
      </FieldShell>
      <FieldShell label="Password" htmlFor={PASSWORD_ID} required>
        <PasswordInput
          id={PASSWORD_ID}
          autoComplete="current-password"
          value={state.draft.password}
          onChange={(event) => dispatch({ type: 'password changed', password: event.target.value })}
        />
      </FieldShell>
      <div role="alert" className="min-h-4">
        <FieldError className="mt-0">{failure}</FieldError>
      </div>
      <Button type="submit" size="lg" className="w-full" loading={state.submit.status === 'submitting'}>
        Sign in
      </Button>
      {signupOffered && (
        <p className="text-center text-body text-fg-2">
          Don&apos;t have an account? <Link to={ROUTES.signUp} state={{ from: returnTo }} className="text-foreground underline">Sign up</Link>
        </p>
      )}
    </form>
  )
}
