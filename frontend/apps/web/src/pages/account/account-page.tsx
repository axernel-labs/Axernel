import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import {
  changePassword,
  getCurrentUser,
  type User,
} from '@/api/users'
import { ChangePasswordForm } from '@/components/account/change-password-form'
import { CopyWell } from '@/components/shared/copy-well'
import { DataListSkeleton, DetailList, DetailRow, EmptyState, FormSection, PageHeader } from '@/components/branded'
import { useCurrentAccount } from '@/contexts/current-account-context'
import { ROUTES } from '@/lib/routes'

type Profile = { status: 'loading' } | { status: 'error' } | { status: 'ready'; user: User }

/** `/account`: who is signed in, and their password. */
export function AccountPage() {
  const navigate = useNavigate()
  const { signOut } = useCurrentAccount()
  const [profile, setProfile] = useState<Profile>({ status: 'loading' })

  useEffect(() => {
    getCurrentUser().then(
      (user) => setProfile({ status: 'ready', user }),
      () => setProfile({ status: 'error' }),
    )
  }, [])

  async function submitPassword(currentPassword: string, newPassword: string) {
    await changePassword({ currentPassword, newPassword })
    // The platform has already cleared the login cookies. Leave first, so the
    // account gate does not send sign-in a reason of its own.
    navigate(ROUTES.signIn, { replace: true, state: { notice: 'Your password was changed. Sign in with the new one.' } })
    await signOut()
  }

  return (
    <div className="flex flex-col">
      <PageHeader title="Account" subtitle="Your profile and how you sign in." />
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
    </div>
  )
}
