import { Fragment, type ReactNode } from 'react'
import { Navigate, useLocation } from 'react-router-dom'
import { useCurrentAccount } from '@/contexts/current-account-context'
import { ROUTES } from '@/lib/routes'

/**
 * Wraps every route but the account screens, turning away anyone who has not
 * signed in. Read synchronously from the stored account, not asked of the
 * platform, so there is no loading state here: a login session the platform
 * has since refused is found by the first call that uses it, which forgets
 * the account and lands the person back here. Keyed on the account, so a
 * sign-in as someone else in another tab remounts everything inside and no
 * screen keeps the previous account's rows.
 */
export function AccountGate({ children }: { children: ReactNode }) {
  const { account } = useCurrentAccount()
  const location = useLocation()

  if (!account) {
    return <Navigate to={ROUTES.signIn} replace state={{ from: `${location.pathname}${location.search}` }} />
  }
  return <Fragment key={account.id}>{children}</Fragment>
}
