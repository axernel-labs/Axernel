import type { RoleOption } from '@/calc/member-roles'

/** The roles side by side, each saying what it may do. */
export function RoleField<R extends string>({ name, roles, value, onChange }: { name: string; roles: RoleOption<R>[]; value: R | ''; onChange: (role: R) => void }) {
  return (
    <fieldset>
      <legend className="mb-1.5 text-body font-medium">Role</legend>
      <div className="grid grid-cols-[repeat(auto-fit,minmax(200px,1fr))] gap-2.5">
        {roles.map((option) => (
          <label
            key={option.value}
            className="flex cursor-pointer flex-col gap-0.5 rounded-lg border border-border px-3.5 py-3 hover:bg-[var(--wash-hover)] has-checked:border-foreground has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-ring"
          >
            <input type="radio" name={name} value={option.value} checked={option.value === value} onChange={() => onChange(option.value)} className="sr-only" />
            <span className="text-body font-semibold">{option.label}</span>
            <span className="text-meta text-fg-muted">{option.hint}</span>
          </label>
        ))}
      </div>
    </fieldset>
  )
}
