import type { Project } from '@/api/projects'
import type { APITokenGrants } from '@/api/users'
import { groupGrants, toggled, type APITokenScope } from '@/calc/api-token-draft'
import { FormSection } from '@/components/branded'
import { Checkbox } from '@/components/ui/checkbox'

function CheckRow({ id, label, checked, onChange }: { id: string; label: string; checked: boolean; onChange: (checked: boolean) => void }) {
  return (
    <label htmlFor={id} className="flex min-h-7 cursor-pointer items-center gap-2 text-body text-foreground">
      <Checkbox id={id} checked={checked} onCheckedChange={onChange} />
      <span>{label}</span>
    </label>
  )
}

function GrantPicker({ scope, grants, chosen, onChange }: { scope: string; grants: string[]; chosen: string[]; onChange: (grants: string[]) => void }) {
  return (
    <div className="flex flex-col gap-3">
      {groupGrants(grants).map((group) => {
        const all = group.grants.every(({ grant }) => chosen.includes(grant))
        const some = group.grants.some(({ grant }) => chosen.includes(grant))
        return (
          <div key={group.resource} className="flex flex-col gap-1">
            <label className="flex cursor-pointer items-center gap-2 text-body font-medium text-foreground">
              <Checkbox
                checked={all}
                indeterminate={some && !all}
                aria-label={`Every ${group.label.toLowerCase()} grant`}
                onCheckedChange={(on) => onChange(group.grants.reduce((list, { grant }) => toggled(list, grant, on), chosen))}
              />
              {group.label}
            </label>
            <div className="flex flex-wrap gap-x-4 pl-6">
              {group.grants.map(({ grant, action }) => (
                <CheckRow key={grant} id={`${scope}-${grant}`} label={action} checked={chosen.includes(grant)} onChange={(on) => onChange(toggled(chosen, grant, on))} />
              ))}
            </div>
          </div>
        )
      })}
    </div>
  )
}

export function TokenScopeFields({
  projects,
  grants,
  draft,
  onChange,
  collapsibleGrants,
  projectDescription = 'The projects its project grants apply to.',
}: {
  projects: Project[]
  grants: APITokenGrants | null
  draft: APITokenScope
  onChange: (patch: Partial<APITokenScope>) => void
  collapsibleGrants?: boolean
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
        <>
          <FormSection
            label="Project grants"
            collapsible={collapsibleGrants}
            state={collapsibleGrants ? `${draft.projectGrants.length} selected` : undefined}
            description="What it may do inside the chosen projects. Your own project role still applies."
          >
            <GrantPicker scope="project" grants={grants.projectGrants} chosen={draft.projectGrants} onChange={(projectGrants) => onChange({ projectGrants })} />
          </FormSection>
          <FormSection
            label="Organisation grants"
            collapsible={collapsibleGrants}
            state={collapsibleGrants ? `${draft.organisationGrants.length} selected` : undefined}
            description="What it may do across the organisation. Your own organisation role still applies."
          >
            <GrantPicker scope="organisation" grants={grants.organisationGrants} chosen={draft.organisationGrants} onChange={(organisationGrants) => onChange({ organisationGrants })} />
          </FormSection>
        </>
      )}
    </>
  )
}
