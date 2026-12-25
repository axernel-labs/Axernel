import { useState } from 'react'
import { ChevronDown } from 'lucide-react'
import type { Project } from '@/api/projects'
import type { APITokenGrants } from '@/api/users'
import { groupGrants, toggled, type APITokenScope, type GrantGroup } from '@/calc/api-token-draft'
import { FormSection, SearchField } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { SegmentedControl } from '@/components/ui/segmented-control'
import { cn } from '@/lib/utils'

type Scope = 'project' | 'organisation'
const SCOPE_LABEL: Record<Scope, string> = { project: 'Project', organisation: 'Organisation' }

function CheckRow({ id, label, checked, onChange }: { id: string; label: string; checked: boolean; onChange: (checked: boolean) => void }) {
  return (
    <label htmlFor={id} className="flex min-h-7 min-w-0 flex-none cursor-pointer items-center gap-2 text-body text-foreground">
      <Checkbox id={id} checked={checked} onCheckedChange={onChange} />
      <span className="min-w-0 truncate" title={label}>
        {label}
      </span>
    </label>
  )
}

/** More projects than this get a search and a list that scrolls, so the permissions stay in view. */
const PROJECTS_SIDE_BY_SIDE = 6

function ProjectPicker({ projects, description, chosen, onChange }: { projects: Project[]; description: string; chosen: string[]; onChange: (projectIds: string[]) => void }) {
  const [query, setQuery] = useState('')
  const many = projects.length > PROJECTS_SIDE_BY_SIDE
  const found = projects.filter(({ name }) => name.toLowerCase().includes(query.trim().toLowerCase()))
  const rows = found.map(({ id, name }) => <CheckRow key={id} id={`token-project-${id}`} label={name} checked={chosen.includes(id)} onChange={(on) => onChange(toggled(chosen, id, on))} />)
  return (
    <FormSection label="Projects" description={description} state={many ? `${chosen.length} of ${projects.length} selected` : undefined}>
      {many ? (
        <div className="flex flex-col gap-2">
          {/* Enter in a form's field submits it, and a search is not an answer. */}
          <SearchField value={query} onChange={setQuery} placeholder="Find a project" label="Find a project" inputProps={{ onKeyDown: (event) => event.key === 'Enter' && event.preventDefault() }} />
          <div className="flex h-40 flex-col overflow-y-auto rounded-[10px] border border-border-subtle px-3 py-1.5">
            {rows}
            {found.length === 0 && <p className="py-1 text-meta text-fg-muted">No matching projects</p>}
          </div>
        </div>
      ) : (
        <div className="flex flex-wrap gap-x-6 gap-y-1">{rows}</div>
      )}
    </FormSection>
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

/** One resource. Its actions stay folded away until asked for, except where the picker is wide enough to show them on the same line. */
function GrantRow({ scope, group, chosen, onChange }: { scope: string; group: GrantGroup; chosen: string[]; onChange: (grants: string[]) => void }) {
  const [open, setOpen] = useState(false)
  const id = `${scope}-${group.resource}`
  const count = group.grants.filter(({ grant }) => chosen.includes(grant)).length
  const all = count === group.grants.length
  return (
    <div role="group" aria-label={group.label} className="py-1 @[900px]:grid @[900px]:grid-cols-[200px_1fr] @[900px]:items-center @[900px]:py-2">
      <div className="flex items-center gap-2">
        <Checkbox
          id={id}
          checked={all}
          indeterminate={count > 0 && !all}
          aria-label={`All permissions for ${group.label.toLowerCase()}`}
          onCheckedChange={(on) => onChange(group.grants.reduce((list, { grant }) => toggled(list, grant, on), chosen))}
        />
        <button type="button" aria-expanded={open} aria-controls={`${id}-actions`} onClick={() => setOpen(!open)} className="focus-ring-edge flex h-8 min-w-0 flex-1 items-center gap-2 rounded-md text-left text-body text-foreground @[900px]:hidden">
          <span className="min-w-0 flex-1 truncate">{group.label}</span>
          <span className={count ? 'text-meta text-foreground' : 'text-meta text-fg-muted'}>{count === 0 ? 'None' : all ? 'All' : `${count} of ${group.grants.length}`}</span>
          <ChevronDown aria-hidden className={cn('size-4 text-fg-muted transition-transform', open && 'rotate-180')} />
        </button>
        <label htmlFor={id} className="hidden cursor-pointer text-body text-foreground @[900px]:block">
          {group.label}
        </label>
      </div>
      <div id={`${id}-actions`} className={cn('flex-wrap gap-1.5 pb-2 pl-6 @[900px]:flex @[900px]:p-0', open ? 'flex' : 'hidden')}>
        {group.grants.map(({ grant, action }) => (
          <GrantPill key={grant} id={`${scope}-${grant}`} label={action} checked={chosen.includes(grant)} onChange={(on) => onChange(toggled(chosen, grant, on))} />
        ))}
      </div>
    </div>
  )
}

function SelectAll({ scope, grants, chosen, onChange }: { scope: string; grants: string[]; chosen: string[]; onChange: (grants: string[]) => void }) {
  const all = grants.length > 0 && grants.every((grant) => chosen.includes(grant))
  const label = all ? 'Clear all' : 'Select all'
  return (
    <Button type="button" variant="ghost" size="sm" className="-my-1 -mr-2.5" aria-label={`${label} ${scope} permissions`} disabled={!grants.length} onClick={() => onChange(all ? [] : grants)}>
      {label}
    </Button>
  )
}

/** One of the two lists. A narrow picker shows only the active one; a wide one shows both, each under its own heading. */
function GrantList({ scope, active, description, grants, chosen, onChange }: { scope: Scope; active: boolean; description: string; grants: string[]; chosen: string[]; onChange: (grants: string[]) => void }) {
  const label = `${SCOPE_LABEL[scope]} permissions`
  return (
    <section aria-label={label} className={cn('min-w-0 flex-col gap-2 @[900px]:flex', active ? 'flex' : 'hidden')}>
      <h3 className="hidden items-baseline gap-2 text-name font-medium text-foreground @[900px]:flex">
        {label}
        <span className="text-meta font-normal text-fg-muted">{`${chosen.length} selected`}</span>
      </h3>
      <div className="flex items-center justify-between gap-2">
        <p className="text-meta text-fg-muted">{description}</p>
        <SelectAll scope={scope} grants={grants} chosen={chosen} onChange={onChange} />
      </div>
      <div className="flex flex-col divide-y divide-border-subtle">
        {groupGrants(grants).map((group) => (
          <GrantRow key={group.resource} scope={scope} group={group} chosen={chosen} onChange={onChange} />
        ))}
      </div>
    </section>
  )
}

export function TokenScopeFields({
  projects,
  grants,
  draft,
  onChange,
  projectDescription = 'Choose the projects this token can access.',
}: {
  projects: Project[]
  grants: APITokenGrants | null
  draft: APITokenScope
  onChange: (patch: Partial<APITokenScope>) => void
  projectDescription?: string
}) {
  const [scope, setScope] = useState<Scope>('project')
  return (
    <>
      <ProjectPicker projects={projects} description={projectDescription} chosen={draft.projectIds} onChange={(projectIds) => onChange({ projectIds })} />
      {grants === null ? (
        <p className="px-5 text-meta text-fg-muted">Loading permissions…</p>
      ) : (
        <div className="flex flex-col gap-3 px-5 py-5">
          <h3 className="text-name font-medium text-foreground @[900px]:hidden">Permissions</h3>
          <SegmentedControl
            fill
            className="@[900px]:hidden"
            aria-label="Permissions"
            options={[
              { value: 'project', label: `Project · ${draft.projectGrants.length}` },
              { value: 'organisation', label: `Organisation · ${draft.organisationGrants.length}` },
            ]}
            value={scope}
            onValueChange={setScope}
          />
          <div className="grid grid-cols-1 @[900px]:grid-cols-2 @[900px]:gap-10">
            <GrantList
              scope="project"
              active={scope === 'project'}
              description="These permissions apply to the selected projects."
              grants={grants.projectGrants}
              chosen={draft.projectGrants}
              onChange={(projectGrants) => onChange({ projectGrants })}
            />
            <GrantList
              scope="organisation"
              active={scope === 'organisation'}
              description="These permissions apply across the organisation."
              grants={grants.organisationGrants}
              chosen={draft.organisationGrants}
              onChange={(organisationGrants) => onChange({ organisationGrants })}
            />
          </div>
        </div>
      )}
    </>
  )
}
