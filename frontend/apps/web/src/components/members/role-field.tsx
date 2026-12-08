import type { RoleOption } from '@/calc/member-roles'
import { FieldShell } from '@/components/branded'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'

/** A role picker that says what the chosen role may do. */
export function RoleField<R extends string>({ id, roles, value, onChange }: { id: string; roles: RoleOption<R>[]; value: R | ''; onChange: (role: R) => void }) {
  return (
    <FieldShell label="Role" htmlFor={id} required hint={roles.find((option) => option.value === value)?.hint}>
      <Select value={value} onValueChange={(role) => onChange(role as R)}>
        <SelectTrigger id={id} className="w-full">
          <SelectValue placeholder="Choose a role" />
        </SelectTrigger>
        <SelectContent>
          {roles.map((option) => (
            <SelectItem key={option.value} value={option.value}>
              {option.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </FieldShell>
  )
}
