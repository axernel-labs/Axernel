import { type FormEvent, useReducer } from 'react'
import { Link } from 'react-router-dom'
import { FieldError, FieldShell } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { PasswordInput } from '@/components/ui/password-input'
import { ROUTES } from '@/lib/routes'
import { MIN_PASSWORD_LENGTH } from '@/calc/form-rules'
import { type SignUpDraft, initialSignUpState, signUpProblem, signUpReducer } from '@/calc/sign-up-state'

const ORG_NAME_ID = 'sign-up-org-name'
const NAME_ID = 'sign-up-name'
const EMAIL_ID = 'sign-up-email'
const PASSWORD_ID = 'sign-up-password'

export function SignUpForm({ returnTo, onSubmit }: { returnTo?: string; onSubmit: (draft: SignUpDraft) => Promise<void> }) {
  const [state, dispatch] = useReducer(signUpReducer, initialSignUpState)
  const failure = state.submit.status === 'failed' ? state.submit.message : null

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const problem = signUpProblem(state)
    if (problem) {
      dispatch({ type: 'submit failed', message: problem })
      return
    }
    dispatch({ type: 'submit started' })
    try {
      await onSubmit(state.draft)
    } catch (error) {
      dispatch({ type: 'submit failed', message: error instanceof Error ? error.message : 'The account was not created' })
    }
  }

  return (
    <form aria-label="Create account" noValidate className="flex flex-col gap-4" onSubmit={(event) => void submit(event)}>
      <FieldShell label="Organisation" htmlFor={ORG_NAME_ID} required>
        <Input
          id={ORG_NAME_ID}
          autoComplete="organization"
          placeholder="Analytical Engines"
          value={state.draft.orgName}
          onChange={(event) => dispatch({ type: 'org name changed', orgName: event.target.value })}
        />
      </FieldShell>
      <FieldShell label="Name" htmlFor={NAME_ID} required>
        <Input
          id={NAME_ID}
          autoComplete="name"
          placeholder="Ada Lovelace"
          value={state.draft.name}
          onChange={(event) => dispatch({ type: 'name changed', name: event.target.value })}
        />
      </FieldShell>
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
      <FieldShell label="Password" htmlFor={PASSWORD_ID} required hint={!failure && `At least ${MIN_PASSWORD_LENGTH} characters`}>
        <PasswordInput
          id={PASSWORD_ID}
          autoComplete="new-password"
          value={state.draft.password}
          onChange={(event) => dispatch({ type: 'password changed', password: event.target.value })}
        />
      </FieldShell>
      <div role="alert" className="min-h-4">
        <FieldError className="mt-0">{failure}</FieldError>
      </div>
      <Button type="submit" size="lg" className="w-full" loading={state.submit.status === 'submitting'}>
        Create account
      </Button>
      <p className="text-center text-body text-fg-2">
        Already have an account? <Link to={ROUTES.signIn} state={{ from: returnTo }} className="text-foreground underline">Sign in</Link>
      </p>
    </form>
  )
}
