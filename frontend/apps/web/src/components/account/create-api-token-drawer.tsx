import { type FormEvent, useState } from 'react'
import type { Project } from '@/api/projects'
import type { APITokenGrants, CreatedAPIToken } from '@/api/users'
import { apiTokenProblems, EXPIRY_OPTIONS, groupGrants, initialAPITokenDraft, toggled, type APITokenDraft, type Expiry } from '@/calc/api-token-draft'
import { FieldError, FieldShell, FormSection } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Drawer, DrawerActions, DrawerBody, DrawerContent, DrawerFooter, DrawerHeader } from '@/components/ui/drawer'
import { Input } from '@/components/ui/input'
import { SegmentedControl } from '@/components/ui/segmented-control'
import { CopyWell } from '@/components/shared/copy-well'

function CheckRow({ id, label, checked, onChange, mono }: { id: string; label: string; checked: boolean; onChange: (checked: boolean) => void; mono?: boolean }) {
  return (
    <label htmlFor={id} className="flex min-h-7 cursor-pointer items-center gap-2 text-body text-foreground">
      <Checkbox id={id} checked={checked} onCheckedChange={onChange} />
      <span className={mono ? 'font-mono text-meta' : undefined}>{label}</span>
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

/**
 * A new API token, then its secret, once. The drawer stays open on the
 * secret until the person closes it, because the platform never shows it again.
 */
export function CreateAPITokenDrawer({
  open,
  organisationName,
  projects,
  grants,
  onOpenChange,
  onSubmit,
}: {
  open: boolean
  organisationName: string
  projects: Project[]
  grants: APITokenGrants | null
  onOpenChange: (open: boolean) => void
  onSubmit: (draft: APITokenDraft) => Promise<CreatedAPIToken>
}) {
  return (
    <Drawer open={open} onOpenChange={onOpenChange}>
      <DrawerContent size="form">
        {open && <TokenForm organisationName={organisationName} projects={projects} grants={grants} onSubmit={onSubmit} onDone={() => onOpenChange(false)} />}
      </DrawerContent>
    </Drawer>
  )
}

function TokenForm({
  organisationName,
  projects,
  grants,
  onSubmit,
  onDone,
}: {
  organisationName: string
  projects: Project[]
  grants: APITokenGrants | null
  onSubmit: (draft: APITokenDraft) => Promise<CreatedAPIToken>
  onDone: () => void
}) {
  const [draft, setDraft] = useState(initialAPITokenDraft)
  const [submitting, setSubmitting] = useState(false)
  const [failure, setFailure] = useState<string | null>(null)
  const [created, setCreated] = useState<CreatedAPIToken | null>(null)

  const change = (patch: Partial<APITokenDraft>) => {
    setDraft({ ...draft, ...patch })
    setFailure(null)
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const problems = apiTokenProblems(draft)
    if (problems.length) {
      setFailure(`To create the token, ${problems.length > 1 ? `${problems.slice(0, -1).join(', ')} and ${problems.at(-1)}` : problems[0]}.`)
      return
    }
    setSubmitting(true)
    try {
      setCreated(await onSubmit(draft))
    } catch (error) {
      setFailure(error instanceof Error ? error.message : 'The token was not created')
    } finally {
      setSubmitting(false)
    }
  }

  if (created) {
    return (
      <>
        <DrawerHeader title={`${created.token.name} created`} description="Copy the token now. It is not shown again." />
        <DrawerBody>
          <FieldShell label="Token">
            <CopyWell value={created.secret} label="API token" />
          </FieldShell>
          <p className="text-meta text-fg-muted">Send it as an Authorization header: Bearer, then the token. Anyone holding it acts as you within its grants until it expires or is revoked.</p>
        </DrawerBody>
        <DrawerFooter>
          <DrawerActions>
            <Button onClick={onDone}>Done</Button>
          </DrawerActions>
        </DrawerFooter>
      </>
    )
  }

  return (
    <form aria-label="New API token" noValidate className="flex min-h-0 flex-1 flex-col" onSubmit={(event) => void submit(event)}>
      <DrawerHeader title="New API token" description={`For scripts calling ${organisationName} as you.`} />
      <DrawerBody>
        <FieldShell label="Name" htmlFor="token-name" required>
          <Input id="token-name" value={draft.name} placeholder="CI pipeline" onChange={(event) => change({ name: event.target.value })} />
        </FieldShell>
        <FieldShell label="Expires" required>
          <SegmentedControl fill options={EXPIRY_OPTIONS} value={draft.expiry} onValueChange={(expiry: Expiry) => change({ expiry })} aria-label="Expires" />
        </FieldShell>
        <FormSection label="Projects" description="The projects its project grants apply to.">
          {projects.map((project) => (
            <CheckRow
              key={project.id}
              id={`token-project-${project.id}`}
              label={project.name}
              checked={draft.projectIds.includes(project.id)}
              onChange={(on) => change({ projectIds: toggled(draft.projectIds, project.id, on) })}
            />
          ))}
        </FormSection>
        {grants === null ? (
          <p className="text-meta text-fg-muted">Loading the grants a token can carry…</p>
        ) : (
          <>
            <FormSection label="Project grants" description="What it may do inside the chosen projects. Your own project role still applies.">
              <GrantPicker scope="project" grants={grants.projectGrants} chosen={draft.projectGrants} onChange={(projectGrants) => change({ projectGrants })} />
            </FormSection>
            <FormSection label="Organisation grants" description="What it may do across the organisation. Your own organisation role still applies.">
              <GrantPicker scope="organisation" grants={grants.organisationGrants} chosen={draft.organisationGrants} onChange={(organisationGrants) => change({ organisationGrants })} />
            </FormSection>
          </>
        )}
      </DrawerBody>
      <DrawerFooter>
        {failure && <FieldError className="mt-0">{failure}</FieldError>}
        <DrawerActions>
          <Button type="submit" loading={submitting} loadingText="Creating token">
            Create token
          </Button>
        </DrawerActions>
      </DrawerFooter>
    </form>
  )
}
