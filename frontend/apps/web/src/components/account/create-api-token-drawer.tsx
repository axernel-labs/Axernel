import { type FormEvent, useState } from 'react'
import type { Project } from '@/api/projects'
import type { APITokenGrants, CreatedAPIToken } from '@/api/users'
import { apiTokenProblems, EXPIRY_OPTIONS, initialAPITokenDraft, type APITokenDraft, type Expiry } from '@/calc/api-token-draft'
import { FieldError, FieldShell } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Drawer, DrawerActions, DrawerBody, DrawerContent, DrawerFooter, DrawerHeader } from '@/components/ui/drawer'
import { Input } from '@/components/ui/input'
import { SegmentedControl } from '@/components/ui/segmented-control'
import { CopyWell } from '@/components/shared/copy-well'
import { TokenScopeFields } from './token-scope-fields'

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
          <code className="text-meta">Authorization: Bearer &lt;token&gt;</code>
          <p className="text-meta text-fg-muted">Keep your token private. Anyone with it can use the permissions you selected.</p>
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
    <form aria-label="New API token" noValidate className="row-span-full flex min-h-0 flex-col" onSubmit={(event) => void submit(event)}>
      <DrawerHeader title="New API token" description={`Choose what the token can do in ${organisationName}. Your roles still limit its access.`} />
      <DrawerBody className="flex-1">
        <FieldShell label="Name" htmlFor="token-name" required>
          <Input id="token-name" value={draft.name} placeholder="CI pipeline" onChange={(event) => change({ name: event.target.value })} />
        </FieldShell>
        <FieldShell label="Expires" required>
          <SegmentedControl fill options={EXPIRY_OPTIONS} value={draft.expiry} onValueChange={(expiry: Expiry) => change({ expiry })} aria-label="Expires" />
        </FieldShell>
        <div className="-mx-5">
          <TokenScopeFields projects={projects} grants={grants} draft={draft} onChange={change} />
        </div>
      </DrawerBody>
      <DrawerFooter>
        {failure && <FieldError className="mt-0">{failure}</FieldError>}
        <DrawerActions leading={<p className="text-meta text-fg-muted">{`${draft.projectGrants.length} project, ${draft.organisationGrants.length} organisation permissions`}</p>}>
          <Button type="submit" loading={submitting} loadingText="Creating token">
            Create token
          </Button>
        </DrawerActions>
      </DrawerFooter>
    </form>
  )
}
