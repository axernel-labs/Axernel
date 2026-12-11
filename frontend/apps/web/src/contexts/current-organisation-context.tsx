import * as React from 'react'
import { getCurrentOrganisationId, ORGANISATION_CHANGED, setCurrentOrganisationId } from '@/api/scope'
import { listAllMyOrganisations, type OrganisationMembership } from '@/api/users'

interface CurrentOrganisationValue {
  status: 'loading' | 'ready' | 'error'
  organisations: OrganisationMembership[]
  organisation: OrganisationMembership | null
  select: (id: string) => void
  reload: () => void
}

const CurrentOrganisationContext = React.createContext<CurrentOrganisationValue | undefined>(undefined)

/** The organisations the signed-in account belongs to, and the one the
 *  screens are scoped to. Mounted inside `AccountGate`, so there is always an
 *  account to ask about. */
export function CurrentOrganisationProvider({ children }: { children: React.ReactNode }) {
  const [status, setStatus] = React.useState<CurrentOrganisationValue['status']>('loading')
  const [organisations, setOrganisations] = React.useState<OrganisationMembership[]>([])
  const [selectedId, setSelectedId] = React.useState(getCurrentOrganisationId)

  const reload = React.useCallback(() => {
    setStatus('loading')
    listAllMyOrganisations().then(
      (list) => {
        setOrganisations(list)
        setStatus('ready')
      },
      () => setStatus('error'),
    )
  }, [])

  React.useEffect(reload, [reload])

  React.useEffect(() => {
    const onChange = () => setSelectedId(getCurrentOrganisationId())
    window.addEventListener(ORGANISATION_CHANGED, onChange)
    return () => window.removeEventListener(ORGANISATION_CHANGED, onChange)
  }, [])

  const organisation = organisations.find((candidate) => candidate.id === selectedId) ?? organisations[0] ?? null

  // A stored id the list no longer holds falls back to the first organisation.
  React.useEffect(() => {
    if (status === 'ready' && organisation && organisation.id !== selectedId) setCurrentOrganisationId(organisation.id)
  }, [status, organisation, selectedId])

  // The API layer reads the organisation from the scope, which the effect
  // above writes after the screens' own effects have run. Until the two agree
  // the list is still loading, or a screen fetches with no organisation.
  const settled = !organisation || organisation.id === selectedId

  const value = React.useMemo<CurrentOrganisationValue>(
    () => ({ status: settled ? status : 'loading', organisations, organisation, select: setCurrentOrganisationId, reload }),
    [status, settled, organisations, organisation, reload],
  )

  return <CurrentOrganisationContext.Provider value={value}>{children}</CurrentOrganisationContext.Provider>
}

export function useCurrentOrganisation(): CurrentOrganisationValue {
  const value = React.useContext(CurrentOrganisationContext)
  if (!value) throw new Error('useCurrentOrganisation must be used within a CurrentOrganisationProvider')
  return value
}
