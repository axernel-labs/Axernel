import type { Project } from '@/api/projects'
import type { APITokenGrants } from '@/api/users'
import { groupGrants, toggled, type APITokenScope } from '@/calc/api-token-draft'
import { FormSection } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'

function CheckRow({ id, label, checked, onChange }: { id: string; label: string; checked: boolean; onChange: (checked: boolean) => void }) {
  return (
    <label htmlFor={id} className="flex min-h-7 cursor-pointer items-center gap-2 text-body text-foreground">
      <Checkbox id={id} checked={checked} onCheckedChange={onChange} />
      <span>{label}</span>
    </label>
  )
}

/** One action on a resource. A native checkbox stretched over a pill, so the pill is the whole target. */
function GrantPill({ id, label, checked, onChange }: { id: string; label: string; checked: boolean; onChange: (checked: boolean) => void }) {
  return (
    <label
      htmlFor={id}
      className="relative inline-flex h-6 items-center rounded-md border border-border px-2 text-meta text-fg-2 transition-colors hover:bg-[var(--wash-hover)] has-checked:border-primary has-checked:bg-primary has-checked:text-primary-foreground has-focus-visible:shadow-[var(--focus-ring)] has-disabled:opacity-50"
    >
      <input id={id} type="checkbox" checked={checked} onChange={(event) => onChange(event.target.checked)} className="absolute inset-0 m-0 cursor-pointer opacity-0 disabled:cursor-not-allowed" />
      {label}
    </label>
  )
}

function GrantPicker({ scope, grants, chosen, onChange }: { scope: string; grants: string[]; chosen: string[]; onChange: (grants: string[]) => void }) {
  return (
    <div className="flex flex-col divide-y divide-border-subtle">
      {groupGrants(grants).map((group) => {
        const all = group.grants.every(({ grant }) => chosen.includes(grant))
        const some = group.grants.some(({ grant }) => chosen.includes(grant))
        return (
          <div key={group.resource} role="group" aria-label={group.label} className="flex flex-col gap-2 py-2 @[900px]:grid @[900px]:grid-cols-[200px_1fr] @[900px]:items-center @[900px]:gap-0">
            <label className="flex cursor-pointer items-center gap-2 text-body text-foreground">
              <Checkbox
                checked={all}
                indeterminate={some && !all}
                aria-label={`Every ${group.label.toLowerCase()} grant`}
                onCheckedChange={(on) => onChange(group.grants.reduce((list, { grant }) => toggled(list, grant, on), chosen))}
              />
              {group.label}
            </label>
            <div className="flex flex-wrap gap-1.5 pl-6 @[900px]:pl-0">
              {group.grants.map(({ grant, action }) => (
                <GrantPill key={grant} id={`${scope}-${grant}`} label={action} checked={chosen.includes(grant)} onChange={(on) => onChange(toggled(chosen, grant, on))} />
              ))}
            </div>
          </div>
        )
      })}
    </div>
  )
}

function SelectAll({ scope, grants, chosen, onChange }: { scope: string; grants: string[]; chosen: string[]; onChange: (grants: string[]) => void }) {
  const all = grants.length > 0 && grants.every((grant) => chosen.includes(grant))
  const label = all ? 'Clear all' : 'Select all'
  return (
    <Button type="button" variant="ghost" size="sm" className="-my-1 -mr-2.5" aria-label={`${label} ${scope} grants`} disabled={!grants.length} onClick={() => onChange(all ? [] : grants)}>
      {label}
    </Button>
  )
}

export function TokenScopeFields({
  projects,
  grants,
  draft,
  onChange,
  projectDescription = 'The projects its project grants apply to.',
}: {
  projects: Project[]
  grants: APITokenGrants | null
  draft: APITokenScope
  onChange: (patch: Partial<APITokenScope>) => void
  projectDescription?: string
}) {
  return (
    <>
      <FormSection label="Projects" description={projectDescription}>
        {projects.map((project) => (
          <CheckRow
            key={project.id}
            id={`token-project-${project.id}`}
            label={project.name}
            checked={draft.projectIds.includes(project.id)}
            onChange={(on) => onChange({ projectIds: toggled(draft.projectIds, project.id, on) })}
          />
        ))}
      </FormSection>
      {grants === null ? (
        <p className="text-meta text-fg-muted">Loading the grants a token can carry…</p>
      ) : (
        <div className="grid grid-cols-1 gap-4 @[900px]:grid-cols-2 @[900px]:gap-0">
          <FormSection
            label="Project grants"
            state={`${draft.projectGrants.length} selected`}
            actions={<SelectAll scope="project" grants={grants.projectGrants} chosen={draft.projectGrants} onChange={(projectGrants) => onChange({ projectGrants })} />}
            className="@[900px]:border-b-0"
            description="What it may do inside the chosen projects. Your own project role still applies."
          >
            <GrantPicker scope="project" grants={grants.projectGrants} chosen={draft.projectGrants} onChange={(projectGrants) => onChange({ projectGrants })} />
          </FormSection>
          <FormSection
            label="Organisation grants"
            state={`${draft.organisationGrants.length} selected`}
            actions={<SelectAll scope="organisation" grants={grants.organisationGrants} chosen={draft.organisationGrants} onChange={(organisationGrants) => onChange({ organisationGrants })} />}
            description="What it may do across the organisation. Your own organisation role still applies."
          >
            <GrantPicker scope="organisation" grants={grants.organisationGrants} chosen={draft.organisationGrants} onChange={(organisationGrants) => onChange({ organisationGrants })} />
          </FormSection>
        </div>
      )}
    </>
  )
}
