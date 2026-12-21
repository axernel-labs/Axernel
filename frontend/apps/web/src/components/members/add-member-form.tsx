import { useState } from 'react'
import type { RoleOption } from '@/calc/member-roles'
import { FieldShell } from '@/components/branded'
import { DialogForm } from '@/components/shared/dialog-form'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { RoleField } from './role-field'

const PERSON_ID = 'new-member'

/** Gives somebody who already has an account a role. `people` are the ones to
 *  choose from, where this account may see them; otherwise it takes an email. */
export function AddMemberForm<R extends string>({
  roles,
  people,
  personHint,
  onSubmit,
  onCancel,
}: {
  roles: RoleOption<R>[]
  people: { name: string; email: string }[] | null
  personHint: string
  onSubmit: (input: { email: string; role: R }) => Promise<void>
  onCancel: () => void
}) {
  const [email, setEmail] = useState('')
  const [role, setRole] = useState<R | ''>('')
  const missing = [!email.trim() && (people ? 'choose a person' : 'enter an email'), !role && 'choose a role'].filter(Boolean)

  return (
    <DialogForm
      inline
      title="Add member"
      submitLabel="Add"
      problem={missing.length ? `To add a member, ${missing.join(' and ')}.` : null}
      onSubmit={() => onSubmit({ email: email.trim(), role: role as R })}
      onCancel={onCancel}
    >
      <FieldShell label={people ? 'Person' : 'Email'} htmlFor={PERSON_ID} required hint={personHint} className="max-w-[460px]">
        {people ? (
          <Select value={email} onValueChange={setEmail}>
            <SelectTrigger id={PERSON_ID}>
              <SelectValue placeholder={people.length === 0 ? 'Everyone is already here' : 'Choose a person'} />
            </SelectTrigger>
            <SelectContent>
              {people.map((person) => (
                <SelectItem key={person.email} value={person.email}>
                  {`${person.name}, ${person.email}`}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        ) : (
          <Input id={PERSON_ID} type="email" autoComplete="off" value={email} placeholder="sam@example.com" onChange={(event) => setEmail(event.target.value)} />
        )}
      </FieldShell>
      <RoleField name={`${PERSON_ID}-role`} roles={roles} value={role} onChange={setRole} />
    </DialogForm>
  )
}
