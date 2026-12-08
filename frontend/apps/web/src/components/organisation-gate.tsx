import { Fragment, type ReactNode } from 'react'
import { EmptyState, NoConnectionGlyph } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { useCurrentAccount } from '@/contexts/current-account-context'
import { useCurrentOrganisation } from '@/contexts/current-organisation-context'

/** Keeps every signed-in screen off the page until there is an organisation
 *  to scope it to. Keyed on the organisation, so switching it remounts what is
 *  inside (the project list included) and nothing shows the previous
 *  organisation's rows. */
export function OrganisationGate({ children }: { children: ReactNode }) {
  const { status, organisation, reload } = useCurrentOrganisation()
  const { signOut } = useCurrentAccount()

  if (status === 'loading') return null
  if (status === 'error') {
    return (
      <EmptyState
        icon={<NoConnectionGlyph />}
        className="h-screen gap-6"
        title="Your organisations did not load"
        description="The platform did not answer. Try again in a moment."
        action={<Button onClick={reload}>Try again</Button>}
      />
    )
  }
  if (!organisation) {
    return (
      <EmptyState
        className="h-screen"
        title="You are not in an organisation yet"
        description="Ask an organisation admin to add you, then sign in again."
        action={<Button variant="outline" onClick={() => void signOut()}>Sign out</Button>}
      />
    )
  }
  return <Fragment key={organisation.id}>{children}</Fragment>
}
