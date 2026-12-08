import { useCallback, useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import {
  changePassword,
  createAPIToken,
  getCurrentUser,
  listAPITokenGrants,
  listAPITokens,
  revokeAPIToken,
  type APIToken,
  type APITokenGrants,
  type User,
} from '@/api/users'
import { toCreateAPIToken, type APITokenDraft } from '@/calc/api-token-draft'
import { APITokenList, type APITokenListStatus } from '@/components/account/api-token-list'
import { ChangePasswordForm } from '@/components/account/change-password-form'
import { CopyWell } from '@/components/shared/copy-well'
import { DataListSkeleton, DetailList, DetailRow, EmptyState, FormSection, PageHeader, useConfirm } from '@/components/branded'
import { CreateAPITokenDrawer } from '@/components/account/create-api-token-drawer'
import { Button } from '@/components/ui/button'
import { toast } from '@/components/ui/use-toast'
import { useCurrentAccount } from '@/contexts/current-account-context'
import { useCurrentOrganisation } from '@/contexts/current-organisation-context'
import { useCurrentProject } from '@/contexts/current-project-context'
import { ROUTES } from '@/lib/routes'

type Profile = { status: 'loading' } | { status: 'error' } | { status: 'ready'; user: User }

/** `/account`: who is signed in, their password, and their API tokens for
 *  the current organisation. */
export function AccountPage() {
  const navigate = useNavigate()
  const confirm = useConfirm()
  const { signOut } = useCurrentAccount()
  const { organisation } = useCurrentOrganisation()
  const { projects } = useCurrentProject()
  const [profile, setProfile] = useState<Profile>({ status: 'loading' })
  const [tokensStatus, setTokensStatus] = useState<APITokenListStatus>('loading')
  const [tokens, setTokens] = useState<APIToken[]>([])
  const [grants, setGrants] = useState<APITokenGrants | null>(null)
  const [creating, setCreating] = useState(false)
  const orgId = organisation!.id

  const reloadTokens = useCallback(() => {
    // ponytail: the first 100 tokens; an account with more pages through them in a script.
    listAPITokens(orgId).then(
      (page) => {
        setTokens(page.items)
        setTokensStatus('ready')
      },
      () => setTokensStatus('error'),
    )
  }, [orgId])

  useEffect(() => {
    getCurrentUser().then(
      (user) => setProfile({ status: 'ready', user }),
      () => setProfile({ status: 'error' }),
    )
    listAPITokenGrants().then(setGrants, () => setGrants({ projectGrants: [], organisationGrants: [] }))
  }, [])

  useEffect(reloadTokens, [reloadTokens])

  async function submitPassword(currentPassword: string, newPassword: string) {
    await changePassword({ currentPassword, newPassword })
    // The platform has already cleared the login cookies. Leave first, so the
    // account gate does not send sign-in a reason of its own.
    navigate(ROUTES.signIn, { replace: true, state: { notice: 'Your password was changed. Sign in with the new one.' } })
    await signOut()
  }

  async function create(draft: APITokenDraft) {
    const created = await createAPIToken(orgId, toCreateAPIToken(draft, new Date()))
    reloadTokens()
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
      reloadTokens()
    }
  }

  return (
    <div className="flex max-w-[1200px] flex-col px-2.5 py-2">
      <PageHeader />
      <FormSection label="Profile">
        {profile.status === 'loading' && <DataListSkeleton columns="minmax(0,1fr)" shape={[{ w: 240, h: 4 }]} rows={2} />}
        {profile.status === 'error' && <EmptyState title="Your account could not be loaded" />}
        {profile.status === 'ready' && (
          <DetailList>
            <DetailRow label="Name">{profile.user.name}</DetailRow>
            <DetailRow label="Email">{profile.user.email}</DetailRow>
            <DetailRow label="Account id">
              <CopyWell value={profile.user.id} label="account id" className="h-8 max-w-[420px]" />
            </DetailRow>
          </DetailList>
        )}
      </FormSection>
      {profile.status === 'ready' && profile.user.hasPassword && (
        <FormSection label="Password" description="Changing it signs you out on every device, this one included.">
          <ChangePasswordForm onSubmit={submitPassword} />
        </FormSection>
      )}
      {profile.status === 'ready' && !profile.user.hasPassword && (
        <FormSection label="Password">
          <p className="text-body text-fg-2">This account signs in with GitHub and has no password.</p>
        </FormSection>
      )}
      <FormSection
        label="API tokens"
        description={`Personal tokens for scripts, in ${organisation!.name}. Each is limited to the projects and grants you choose and to your own roles.`}
        actions={
          <Button variant="ghost" size="sm" onClick={() => setCreating(true)}>
            New API token
          </Button>
        }
      >
        <APITokenList
          status={tokensStatus}
          tokens={tokens}
          projectNames={new Map(projects.map((project) => [project.id, project.name]))}
          now={new Date()}
          onRevoke={(token) => void revoke(token)}
          onCreate={() => setCreating(true)}
          onReload={reloadTokens}
        />
      </FormSection>
      <CreateAPITokenDrawer open={creating} organisationName={organisation!.name} projects={projects} grants={grants} onOpenChange={setCreating} onSubmit={create} />
    </div>
  )
}
