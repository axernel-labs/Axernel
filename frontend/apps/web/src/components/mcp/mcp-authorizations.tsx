import { useEffect, useState } from 'react'
import { EllipsisVertical } from 'lucide-react'
import { MCPAuthenticationType } from '@/api/contract'
import {
  connectMCPAuthorization, createMCPAuthorization, deleteMCPAuthorization, replaceMCPAuthorizationHeaders,
  verifyMCPAuthorization, type CreateMCPAuthorizationRequest, type MCPAuthorization, type MCPAuthorizationConnectResponse,
} from '@/api/mcp-authorizations'
import type { MCPConnection } from '@/api/mcp-connections'
import type { Project } from '@/api/projects'
import { authorizationVerified } from '@/calc/mcp-authorizations'
import { DISCOVERY_SUCCEEDED, mcpAuthorizationReadiness } from '@/calc/resource-condition'
import { isWebAddress } from '@/calc/web-address'
import { absoluteAge, AlertBanner, DataListActions, DataListCell, DataListName, DataListRow, relativeAge, SearchField, SectionHeader, StatusText, useConfirm } from '@/components/branded'
import { Pagination } from '@/components/shared/pagination'
import { Button } from '@/components/ui/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { Skeleton } from '@/components/ui/skeleton'
import { toast } from '@/components/ui/use-toast'
import { useFinder } from '@/hooks/use-finder'
import type { AuthorizationsRead } from '@/hooks/use-connection-authorizations'
import { copyText } from '@/lib/clipboard'
import { onConsentGranted } from '@/lib/mcp-consent-events'
import { MCPAuthorizationDialog, type AuthorizationTarget } from './mcp-authorization-dialog'

const COLUMNS = 'minmax(0,1fr) 170px 220px'
/** The Ready reason between opening a consent link and verifying it. */
const AWAITING_CONSENT = 'AwaitingConsent'
const NONE: MCPAuthorization[] = []

const messageOf = (error: unknown) => (error instanceof Error ? error.message : 'The request failed.')

/** The current project's authorizations for one connection: add, sign in,
 *  check and delete. */
export function MCPAuthorizations({ connection, project, list, reload }: { connection: MCPConnection; project: Project; list: AuthorizationsRead; reload: () => void }) {
  const confirm = useConfirm()
  const [target, setTarget] = useState<AuthorizationTarget>(null)
  const [refusal, setRefusal] = useState<{ title: string; message: string } | null>(null)
  const [consent, setConsent] = useState<(MCPAuthorizationConnectResponse & { authorization: MCPAuthorization }) | null>(null)
  const isOAuth = connection.authentication.type === MCPAuthenticationType.oauth

  const { rows, noMatch, search, pages } = useFinder(list.status === 'ready' ? list.items : NONE, ({ name }) => name)

  async function act(failed: string, work: () => Promise<void>) {
    setRefusal(null)
    try {
      await work()
    } catch (error) {
      setRefusal({ title: failed, message: messageOf(error) })
    }
    reload()
  }

  /** `afterConsent`: consent was granted in some tab, perhaps for another
   *  authorization, so this one still waiting is no failure. */
  async function verify(authorization: MCPAuthorization, afterConsent = false) {
    await act(`Could not verify ${authorization.name}`, async () => {
      const readiness = mcpAuthorizationReadiness(await verifyMCPAuthorization(authorization.id))
      if (afterConsent && readiness.reason === AWAITING_CONSENT) return
      if (readiness.reason === DISCOVERY_SUCCEEDED) {
        setConsent((current) => (current?.authorization.id === authorization.id ? null : current))
        toast({ title: `${authorization.name} verified`, variant: 'success' })
      } else setRefusal({ title: `Couldn’t verify ${authorization.name}`, message: readiness.message })
    })
  }

  useEffect(() => {
    if (consent) return onConsentGranted(() => void verify(consent.authorization, true))
  })

  async function create(input: CreateMCPAuthorizationRequest) {
    const authorization = await createMCPAuthorization(connection.id, input)
    setTarget(null)
    toast({ title: `Created ${authorization.name}`, variant: 'success' })
    reload()
  }

  async function replaceHeaders(authorization: MCPAuthorization, headers: Record<string, string>) {
    await replaceMCPAuthorizationHeaders(authorization.id, headers)
    setTarget(null)
    toast({ title: `Replaced the headers of ${authorization.name}`, variant: 'success' })
    reload()
  }

  async function connect(authorization: MCPAuthorization) {
    await act(`Could not start consent for ${authorization.name}`, async () => {
      const started = await connectMCPAuthorization(authorization.id)
      if (!isWebAddress(started.authorizationUrl)) throw new Error('The consent link is not a web address, so it was not opened.')
      setConsent({ ...started, authorization })
    })
  }

  async function remove(authorization: MCPAuthorization) {
    const removed = await confirm({
      title: `Delete ${authorization.name}?`,
      description: isOAuth
        ? `This removes access to ${connection.name} through this authorization in ${project.name}. To revoke access at the provider, use its account settings.`
        : `This removes the saved headers for ${connection.name} from ${project.name}. It doesn’t revoke the credentials at the provider.`,
      confirmLabel: 'Delete authorization',
      variant: 'destructive',
      onConfirm: () => deleteMCPAuthorization(authorization.id).then(() => null, messageOf),
    })
    if (!removed) return
    setConsent((current) => (current?.authorization.id === authorization.id ? null : current))
    reload()
  }

  return (
    <section aria-label={`Authorizations in ${project.name}`}>
      <SectionHeader
        title={`Authorizations in ${project.name}`}
        hint={isOAuth ? 'Choose a connected account when you start a session.' : 'Each authorization stores a set of headers for this project.'}
        actions={
          <Button size="sm" onClick={() => setTarget('new')}>
            Add authorization
          </Button>
        }
      />
      <div className="flex flex-col gap-3">
        {refusal && <AlertBanner title={refusal.title}>{refusal.message}</AlertBanner>}
        {consent && (
          <AlertBanner
            tone="info"
            title={`Grant access for ${consent.authorization.name}`}
            action={{ label: 'Open the consent page', onClick: () => window.open(consent.authorizationUrl, '_blank', 'noopener') }}
          >
            {`Approve access in the new tab, then return here. This link expires at ${absoluteAge(consent.expiresAt)}.`}
          </AlertBanner>
        )}
        {list.status === 'loading' && <Skeleton className="h-16 w-full" />}
        {list.status === 'error' && <AlertBanner>{list.message}</AlertBanner>}
        {list.status === 'ready' && list.items.length === 0 && <p className="border-t border-border-subtle py-5 text-body text-fg-muted">{`No saved authorizations. Add one to use ${connection.name} from the console.`}</p>}
        {list.status === 'ready' && list.items.length > 0 && (
          <div>
            <SearchField {...search} placeholder="Find an authorization" label="Find an authorization" className="mb-2 max-w-[320px]" />
            {rows.map((authorization) => {
              const readiness = mcpAuthorizationReadiness(authorization)
              const signIn = isOAuth && !authorizationVerified(authorization)
              return (
                <DataListRow key={authorization.id} columns={COLUMNS}>
                  <DataListName name={authorization.name} secondary={authorization.status.lastVerifiedAt ? `Checked ${relativeAge(authorization.status.lastVerifiedAt)}` : 'Not checked yet'} mono={false} />
                  <DataListCell title={readiness.message}>
                    <StatusText domain="mcpAuthorization" state={readiness.reason} />
                  </DataListCell>
                  <DataListActions className="opacity-100">
                    {signIn && readiness.reason === AWAITING_CONSENT && !authorization.deletionTimestamp && (
                      <Button variant="outline" size="sm" aria-label={`Verify ${authorization.name}`} onClick={() => void verify(authorization)}>
                        Verify
                      </Button>
                    )}
                    {!authorization.deletionTimestamp && (
                      <Button variant="outline" size="sm" aria-label={`${signIn ? 'Sign in' : 'Verify'} ${authorization.name}`} onClick={() => void (signIn ? connect(authorization) : verify(authorization))}>
                        {signIn ? 'Sign in' : 'Verify'}
                      </Button>
                    )}
                    <DropdownMenu>
                      <DropdownMenuTrigger asChild>
                        <Button variant="ghost" size="icon-sm" aria-label={`Actions for ${authorization.name}`}>
                          <EllipsisVertical />
                        </Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align="end">
                        {!authorization.deletionTimestamp && (
                          <>
                            <DropdownMenuItem onSelect={() => void copyText(authorization.id).then(() => toast({ title: 'Authorization ID copied', variant: 'success' }))}>Copy ID</DropdownMenuItem>
                            {signIn && <DropdownMenuItem onSelect={() => void verify(authorization)}>Verify</DropdownMenuItem>}
                            {!isOAuth && <DropdownMenuItem onSelect={() => setTarget(authorization)}>Replace headers</DropdownMenuItem>}
                            <DropdownMenuSeparator />
                          </>
                        )}
                        <DropdownMenuItem variant="destructive" onSelect={() => void remove(authorization)}>
                          Delete
                        </DropdownMenuItem>
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </DataListActions>
                </DataListRow>
              )
            })}
            {noMatch && <p className="py-4 text-body text-fg-muted">No matching authorizations</p>}
            <Pagination {...pages} />
          </div>
        )}
      </div>
      <MCPAuthorizationDialog
        connection={connection}
        target={target}
        onOpenChange={(open) => !open && setTarget(null)}
        onCreate={create}
        onReplaceHeaders={replaceHeaders}
      />
    </section>
  )
}
