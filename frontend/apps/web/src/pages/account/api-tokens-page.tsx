import { useCallback, useEffect, useState } from 'react'
import { createAPIToken, listAPITokenGrants, listAPITokens, revokeAPIToken, type APIToken, type APITokenGrants } from '@/api/users'
import { toCreateAPIToken, type APITokenDraft } from '@/calc/api-token-draft'
import { APITokenList, type APITokenListStatus } from '@/components/account/api-token-list'
import { CreateAPITokenDrawer } from '@/components/account/create-api-token-drawer'
import { PageHeader, useConfirm } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { toast } from '@/components/ui/use-toast'
import { useCurrentOrganisation } from '@/contexts/current-organisation-context'
import { useCurrentProject } from '@/contexts/current-project-context'

/** `/api-tokens`: the signed-in person's tokens in the current organisation. */
export function APITokensPage() {
  const confirm = useConfirm()
  const organisation = useCurrentOrganisation().organisation!
  const { projects } = useCurrentProject()
  const [status, setStatus] = useState<APITokenListStatus>('loading')
  const [tokens, setTokens] = useState<APIToken[]>([])
  const [grants, setGrants] = useState<APITokenGrants | null>(null)
  const [creating, setCreating] = useState(false)
  const orgId = organisation.id

  const reload = useCallback(() => {
    // ponytail: the first 100 tokens; an account with more pages through them in a script.
    listAPITokens(orgId).then(
      (page) => {
        setTokens(page.items)
        setStatus('ready')
      },
      () => setStatus('error'),
    )
  }, [orgId])

  useEffect(reload, [reload])

  useEffect(() => {
    listAPITokenGrants().then(setGrants, () => setGrants({ projectGrants: [], organisationGrants: [] }))
  }, [])

  async function create(draft: APITokenDraft) {
    const created = await createAPIToken(orgId, toCreateAPIToken(draft, new Date()))
    reload()
    return created
  }

  async function revoke(token: APIToken) {
    const revoked = await confirm({
      title: `Revoke ${token.name}?`,
      description: 'Every request using this token starts failing at once. A revoked token cannot be used again; make a new one if a script still needs access.',
      confirmLabel: 'Revoke token',
      variant: 'destructive',
      onConfirm: () =>
        revokeAPIToken(orgId, token.id).then(
          () => null,
          (error: Error) => error.message,
        ),
    })
    if (revoked) {
      toast({ title: `${token.name} revoked`, variant: 'success' })
      reload()
    }
  }

  return (
    <>
      <PageHeader
        title="API tokens"
        subtitle={`Your own tokens in ${organisation.name}, for the SDK, the CLI and CI. A token never does more than your own roles allow.`}
        actions={<Button onClick={() => setCreating(true)}>New API token</Button>}
      />
      <APITokenList
        status={status}
        tokens={tokens}
        projectNames={new Map(projects.map((project) => [project.id, project.name]))}
        now={new Date()}
        onRevoke={(token) => void revoke(token)}
        onCreate={() => setCreating(true)}
        onReload={reload}
      />
      <CreateAPITokenDrawer open={creating} organisationName={organisation.name} projects={projects} grants={grants} onOpenChange={setCreating} onSubmit={create} />
    </>
  )
}
