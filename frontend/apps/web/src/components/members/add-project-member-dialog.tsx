import { type FormEvent, useState } from 'react'
import type { ProjectRole } from '@/api/contract'
import type { AddProjectMemberRequest } from '@/api/projects'
import { PROJECT_ROLE_HINTS, PROJECT_ROLE_LABELS, roleOptions } from '@/calc/member-roles'
import { FieldError, FieldShell } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Dialog, DialogBody, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { RoleField } from './role-field'

const EMAIL_ID = 'project-member-email'
const ROLES = roleOptions(PROJECT_ROLE_LABELS, PROJECT_ROLE_HINTS)

/** Gives an existing organisation member a role in this project, found by email. */
export function AddProjectMemberDialog({
  open,
  onOpenChange,
  onSubmit,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  onSubmit: (input: AddProjectMemberRequest) => Promise<void>
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent size="ask">{open && <AddForm onSubmit={onSubmit} onCancel={() => onOpenChange(false)} />}</DialogContent>
    </Dialog>
  )
}

function AddForm({ onSubmit, onCancel }: { onSubmit: (input: AddProjectMemberRequest) => Promise<void>; onCancel: () => void }) {
  const [email, setEmail] = useState('')
  const [role, setRole] = useState<ProjectRole | ''>('')
  const [submitting, setSubmitting] = useState(false)
  const [failure, setFailure] = useState<string | null>(null)

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const missing = [!email.trim() && 'enter an email', !role && 'choose a role'].filter(Boolean)
    if (missing.length) {
      setFailure(`To add a member, ${missing.join(' and ')}.`)
      return
    }
    setSubmitting(true)
    try {
      await onSubmit({ email: email.trim(), role: role as ProjectRole })
    } catch (error) {
      setFailure(error instanceof Error ? error.message : 'The member was not added')
      setSubmitting(false)
    }
  }

  return (
    <form aria-label="Add member" noValidate className="grid gap-8" onSubmit={(event) => void submit(event)}>
      <DialogHeader>
        <DialogTitle>Add member</DialogTitle>
        <DialogDescription>Enter the email of an existing organisation member.</DialogDescription>
      </DialogHeader>
      <DialogBody>
        <FieldShell label="Email" htmlFor={EMAIL_ID} required>
          <Input
            id={EMAIL_ID}
            type="email"
            autoComplete="off"
            value={email}
            placeholder="sam@example.com"
            onChange={(event) => {
              setEmail(event.target.value)
              setFailure(null)
            }}
          />
        </FieldShell>
        <RoleField
          id="project-member-role"
          roles={ROLES}
          value={role}
          onChange={(next) => {
            setRole(next)
            setFailure(null)
          }}
        />
        <div role="alert" className="min-h-4">
          <FieldError className="mt-0">{failure}</FieldError>
        </div>
      </DialogBody>
      <DialogFooter>
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" loading={submitting}>
          Add member
        </Button>
      </DialogFooter>
    </form>
  )
}
