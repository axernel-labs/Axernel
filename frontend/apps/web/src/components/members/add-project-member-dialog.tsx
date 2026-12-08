import { type FormEvent, useState } from 'react'
import { Link } from 'react-router-dom'
import type { ProjectRole } from '@/api/contract'
import type { OrganisationMember } from '@/api/organisations'
import type { AddProjectMemberRequest } from '@/api/projects'
import { PROJECT_ROLE_HINTS, PROJECT_ROLE_LABELS, roleOptions } from '@/calc/member-roles'
import { FieldError, FieldShell } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Dialog, DialogBody, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { ROUTES } from '@/lib/routes'
import { RoleField } from './role-field'

const ACCOUNT_ID = 'project-member-account'
const ROLES = roleOptions(PROJECT_ROLE_LABELS, PROJECT_ROLE_HINTS)

/** Gives an organisation member a role in this project. `candidates` are the
 *  organisation's members who have none here yet. */
export function AddProjectMemberDialog({
  open,
  candidates,
  onOpenChange,
  onSubmit,
}: {
  open: boolean
  candidates: OrganisationMember[]
  onOpenChange: (open: boolean) => void
  onSubmit: (input: AddProjectMemberRequest) => Promise<void>
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent size="ask">{open && <AddForm candidates={candidates} onSubmit={onSubmit} onCancel={() => onOpenChange(false)} />}</DialogContent>
    </Dialog>
  )
}

function AddForm({ candidates, onSubmit, onCancel }: { candidates: OrganisationMember[]; onSubmit: (input: AddProjectMemberRequest) => Promise<void>; onCancel: () => void }) {
  const [userId, setUserId] = useState('')
  const [role, setRole] = useState<ProjectRole | ''>('')
  const [submitting, setSubmitting] = useState(false)
  const [failure, setFailure] = useState<string | null>(null)

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const missing = [!userId && 'choose a member', !role && 'choose a role'].filter(Boolean)
    if (missing.length) {
      setFailure(`To add a member, ${missing.join(' and ')}.`)
      return
    }
    setSubmitting(true)
    try {
      await onSubmit({ userId, role: role as ProjectRole })
    } catch (error) {
      setFailure(error instanceof Error ? error.message : 'The member was not added')
      setSubmitting(false)
    }
  }

  return (
    <form aria-label="Add member" noValidate className="grid gap-8" onSubmit={(event) => void submit(event)}>
      <DialogHeader>
        <DialogTitle>Add member</DialogTitle>
        <DialogDescription>Anyone in the organisation can be given a role in this project.</DialogDescription>
      </DialogHeader>
      <DialogBody>
        <FieldShell label="Member" htmlFor={ACCOUNT_ID} required>
          {candidates.length === 0 ? (
            <p className="text-body text-fg-2">
              Every organisation member already has a role here.{' '}
              <Link to={ROUTES.organisationMembers} className="underline decoration-border-strong underline-offset-4 hover:text-foreground">
                Add someone to the organisation
              </Link>{' '}
              first.
            </p>
          ) : (
            <Select
              value={userId}
              onValueChange={(next) => {
                setUserId(next)
                setFailure(null)
              }}
            >
              <SelectTrigger id={ACCOUNT_ID} className="w-full">
                <SelectValue placeholder="Choose a member" />
              </SelectTrigger>
              <SelectContent>
                {candidates.map((member) => (
                  <SelectItem key={member.userId} value={member.userId}>
                    {`${member.name} · ${member.email}`}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          )}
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
