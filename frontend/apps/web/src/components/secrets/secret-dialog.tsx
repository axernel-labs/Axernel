import { type FormEvent, useReducer, useState } from 'react'
import type { Secret } from '@/api/secrets'
import { blankRow, initialSecretDraft, secretDraftReducer, secretProblem, type SecretDraft } from '@/calc/secret-draft'
import { FieldError, FieldShell, KeyValueRows } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Dialog, DialogBody, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { PasswordInput } from '@/components/ui/password-input'

const NAME_ID = 'secret-name'
const DESCRIPTION_ID = 'secret-description'

export function SecretDialog({
  open,
  secret,
  onOpenChange,
  onSubmit,
}: {
  open: boolean
  secret?: Secret
  onOpenChange: (open: boolean) => void
  onSubmit: (draft: SecretDraft) => Promise<void>
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent size="form">
        {/* Mounted only while open, so every open starts from its own seed. */}
        <SecretForm secret={secret} onSubmit={onSubmit} onCancel={() => onOpenChange(false)} />
      </DialogContent>
    </Dialog>
  )
}

function SecretForm({ secret: opened, onSubmit, onCancel }: { secret?: Secret; onSubmit: (draft: SecretDraft) => Promise<void>; onCancel: () => void }) {
  // The page clears its target the moment the dialog starts to close, so the
  // form keeps the subject it opened on and its title does not flip on the way out.
  const [secret] = useState(opened)
  const [state, dispatch] = useReducer(secretDraftReducer, secret, initialSecretDraft)
  const failure = state.submit.status === 'failed' ? state.submit.message : null
  const title = secret ? `Edit ${secret.name}` : 'New secret'
  const change = (field: 'name' | 'description') => (event: { target: { value: string } }) => dispatch({ type: 'field changed', field, value: event.target.value })

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const problem = secretProblem(state, secret ? 'edit' : 'create')
    if (problem) {
      dispatch({ type: 'submit failed', message: problem })
      return
    }
    dispatch({ type: 'submit started' })
    try {
      await onSubmit(state.draft)
    } catch (error) {
      dispatch({ type: 'submit failed', message: error instanceof Error ? error.message : 'The secret was not saved' })
    }
  }

  return (
    <form aria-label={title} noValidate className="grid gap-8" onSubmit={(event) => void submit(event)}>
      <DialogHeader>
        <DialogTitle>{title}</DialogTitle>
      </DialogHeader>
      {/* Many rows outgrow a short window, so the body scrolls and the actions
          stay in reach. The inset keeps focus rings unclipped. */}
      <DialogBody className="-mx-1 max-h-[calc(100dvh-240px)] overflow-y-auto px-1">
        <FieldShell label="Name" htmlFor={NAME_ID} required>
          <Input id={NAME_ID} value={state.draft.name} placeholder="github" onChange={change('name')} />
        </FieldShell>
        <FieldShell label="Description" htmlFor={DESCRIPTION_ID}>
          <Input id={DESCRIPTION_ID} value={state.draft.description} placeholder="Read access to the release repository" onChange={change('description')} />
        </FieldShell>
        <FieldShell
          label={secret ? 'New values' : 'Values'}
          required={!secret}
          hint={
            secret
              ? `Enter every key you want in version ${secret.currentVersion.version + 1}. Omitted keys won’t carry over. Leave all rows blank to keep version ${secret.currentVersion.version}.`
              : 'Stored by the platform and never shown again'
          }
        >
          <div className="grid gap-3">
            {secret && (
              <p className="truncate font-mono text-meta text-fg-2" title={secret.currentVersion.keys.join(', ')}>
                {`Version ${secret.currentVersion.version}: ${secret.currentVersion.keys.join(', ')}`}
              </p>
            )}
            <KeyValueRows
              rows={state.draft.rows}
              onChange={(rows) => dispatch({ type: 'rows changed', rows })}
              makeRow={blankRow}
              addLabel="Add value"
              keyPlaceholder="token"
              removeLabel="Remove value"
              renderValue={(row, _, update) => (
                <PasswordInput autoComplete="off" aria-label="Value" placeholder="value" value={row.value} onChange={(event) => update({ value: event.target.value })} className="w-full" />
              )}
            />
          </div>
        </FieldShell>
        <div role="alert" className="min-h-4">
          <FieldError className="mt-0">{failure}</FieldError>
        </div>
      </DialogBody>
      <DialogFooter>
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" loading={state.submit.status === 'submitting'}>
          {secret ? 'Save' : 'Create secret'}
        </Button>
      </DialogFooter>
    </form>
  )
}
