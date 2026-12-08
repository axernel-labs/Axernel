import { type FormEvent, useState } from 'react'
import { FieldError, FieldShell } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { PasswordInput } from '@/components/ui/password-input'

// The platform's own bounds (`ChangePasswordRequest.newPassword`).
const MIN_LENGTH = 12
const MAX_LENGTH = 72

/** Everything wrong with the three fields, all at once (§9). */
function passwordProblems(current: string, next: string, again: string): string[] {
  const problems: string[] = []
  if (!current) problems.push('Enter your current password.')
  if (next.length < MIN_LENGTH) problems.push(`The new password needs at least ${MIN_LENGTH} characters.`)
  if (next.length > MAX_LENGTH) problems.push(`The new password can have at most ${MAX_LENGTH} characters.`)
  if (next !== again) problems.push('The new password and its repeat do not match.')
  return problems
}

/** Changes the password. The platform then signs this account out
 *  everywhere, this browser included, so success leaves the page. */
export function ChangePasswordForm({ onSubmit }: { onSubmit: (currentPassword: string, newPassword: string) => Promise<void> }) {
  const [current, setCurrent] = useState('')
  const [next, setNext] = useState('')
  const [again, setAgain] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [failure, setFailure] = useState<string[]>([])

  const edit = (set: (value: string) => void) => (event: { target: { value: string } }) => {
    set(event.target.value)
    setFailure([])
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const problems = passwordProblems(current, next, again)
    if (problems.length) {
      setFailure(problems)
      return
    }
    setSubmitting(true)
    try {
      await onSubmit(current, next)
    } catch (error) {
      setFailure([error instanceof Error ? error.message : 'The password was not changed'])
      setSubmitting(false)
    }
  }

  return (
    <form aria-label="Change password" noValidate className="flex max-w-[400px] flex-col gap-4" onSubmit={(event) => void submit(event)}>
      <FieldShell label="Current password" htmlFor="current-password" required>
        <PasswordInput id="current-password" autoComplete="current-password" value={current} onChange={edit(setCurrent)} />
      </FieldShell>
      <FieldShell label="New password" htmlFor="new-password" required hint={`At least ${MIN_LENGTH} characters`}>
        <PasswordInput id="new-password" autoComplete="new-password" value={next} onChange={edit(setNext)} />
      </FieldShell>
      <FieldShell label="Repeat new password" htmlFor="repeat-password" required>
        <PasswordInput id="repeat-password" autoComplete="new-password" value={again} onChange={edit(setAgain)} />
      </FieldShell>
      <div role="alert" className="min-h-4">
        {failure.map((line) => (
          <FieldError key={line} className="mt-0">
            {line}
          </FieldError>
        ))}
      </div>
      <Button type="submit" className="self-start" loading={submitting} loadingText="Changing password">
        Change password
      </Button>
    </form>
  )
}
