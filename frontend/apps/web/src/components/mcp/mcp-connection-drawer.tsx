import { useCallback, useEffect, useState } from 'react'
import { EllipsisVertical } from 'lucide-react'
import { MCPAuthenticationType } from '@/api/contract'
import {
  connectMCPAuthorization, createMCPAuthorization, deleteMCPAuthorization, listMCPAuthorizations, replaceMCPAuthorizationHeaders,
  verifyMCPAuthorization, type CreateMCPAuthorizationRequest, type MCPAuthorization, type MCPAuthorizationConnectResponse,
} from '@/api/mcp-authorizations'
import { discoverMCPTools, getMCPConnection, type MCPConnection, type MCPTool } from '@/api/mcp-connections'
import type { Project } from '@/api/projects'
import { countOf } from '@/calc/count-of'
import { DISCOVERY_SUCCEEDED, mcpAuthorizationReadiness } from '@/calc/resource-condition'
import { isWebAddress } from '@/calc/web-address'
import {
  absoluteAge, AlertBanner, DataListActions, DataListCell, DataListHeader, DataListName, DataListRow, DetailList, DetailRow, FormSection, relativeAge,
  StatusText, useConfirm,
} from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Drawer, DrawerBody, DrawerContent, DrawerHeader } from '@/components/ui/drawer'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { Skeleton } from '@/components/ui/skeleton'
import { toast } from '@/components/ui/use-toast'
import { useCurrentProject } from '@/contexts/current-project-context'
import { AUTHENTICATION_LABEL } from './labels'
import { MCPAuthorizationDialog, type AuthorizationTarget } from './mcp-authorization-dialog'

type Loaded<T> = { status: 'loading' } | { status: 'ready'; value: T } | { status: 'error'; message: string }

type Tools = { status: 'idle' } | { status: 'loading'; via: string } | { status: 'ready'; via: string; items: MCPTool[] } | { status: 'error'; via: string; message: string }

const AUTHORIZATION_COLUMNS = 'minmax(0,1fr) 150px 110px 32px'

const OAUTH_DISCOVERY_UNSUPPORTED = 'The platform cannot list tools through OAuth yet. Verify checks the consent instead.'

const messageOf = (error: unknown) => (error instanceof Error ? error.message : 'The platform refused the request')

/** One MCP connection, and the current project's authorizations for it. */
export function MCPConnectionDrawer({ connectionId, onClose }: { connectionId: string | null; onClose: () => void }) {
  return (
    <Drawer open={connectionId !== null} onOpenChange={(open) => !open && onClose()}>
      <DrawerContent size="work">{connectionId && <ConnectionDetail key={connectionId} connectionId={connectionId} />}</DrawerContent>
    </Drawer>
  )
}

function ConnectionDetail({ connectionId }: { connectionId: string }) {
  const { project } = useCurrentProject()
  const [connection, setConnection] = useState<Loaded<MCPConnection>>({ status: 'loading' })
  const [tools, setTools] = useState<Tools>({ status: 'idle' })

  useEffect(() => {
    getMCPConnection(connectionId).then(
      (value) => setConnection({ status: 'ready', value }),
      (error: unknown) => setConnection({ status: 'error', message: messageOf(error) }),
    )
  }, [connectionId])

  const discover = useCallback(
    (via: string, authorizationId?: string) => {
      setTools({ status: 'loading', via })
      discoverMCPTools(connectionId, authorizationId ? { authorizationId } : {}).then(
        (items) => setTools({ status: 'ready', via, items }),
        (error: unknown) => setTools({ status: 'error', via, message: messageOf(error) }),
      )
    },
    [connectionId],
  )

  if (connection.status !== 'ready') {
    return (
      <>
        <DrawerHeader title="MCP connection" />
        <DrawerBody>
          {connection.status === 'loading' ? <Skeleton className="h-40 w-full" /> : <AlertBanner>{connection.message}</AlertBanner>}
        </DrawerBody>
      </>
    )
  }

  const { value } = connection
  const { type, headers, oauth } = value.authentication
  return (
    <>
      <DrawerHeader title={value.name} description={value.description || undefined} />
      <DrawerBody className="gap-0 p-0">
        <FormSection label="Connection">
          <DetailList>
            <DetailRow label="Endpoint URL">
              <span className="truncate font-mono">{value.endpointUrl}</span>
            </DetailRow>
            <DetailRow label="Transport">
              <span className="font-mono">{value.transport}</span>
            </DetailRow>
            <DetailRow label="Authentication">{AUTHENTICATION_LABEL[type]}</DetailRow>
            {headers && (
              <DetailRow label="Header names">
                <span className="truncate font-mono">{headers.requiredHeaders.join(', ')}</span>
              </DetailRow>
            )}
            {oauth?.clientId && (
              <DetailRow label="OAuth client">
                <span className="truncate font-mono">{oauth.clientId}</span>
              </DetailRow>
            )}
            {oauth?.scopes?.length ? (
              <DetailRow label="Scopes">
                <span className="truncate font-mono">{oauth.scopes.join(' ')}</span>
              </DetailRow>
            ) : null}
            <DetailRow label="Created" title={absoluteAge(value.createdAt) ?? undefined}>
              {relativeAge(value.createdAt)}
            </DetailRow>
          </DetailList>
        </FormSection>
        {!project ? (
          <FormSection label={type === MCPAuthenticationType.none ? 'Tools' : 'Authorizations'}>
            <p className="text-body text-fg-muted">Tools are listed and credentials kept per project. Pick a project in the sidebar to use this connection from it.</p>
          </FormSection>
        ) : type === MCPAuthenticationType.none ? (
          <FormSection
            label="Tools"
            description="This connection takes no credentials."
            actions={
              <Button variant="outline" size="sm" loading={tools.status === 'loading'} onClick={() => discover('no credentials')}>
                Discover tools
              </Button>
            }
          >
            <ToolList tools={tools} />
          </FormSection>
        ) : (
          // Authorizations belong to the project: another project starts from its own list.
          <Authorizations key={project.id} connection={value} project={project} tools={tools} onDiscover={discover} />
        )}
      </DrawerBody>
    </>
  )
}

function Authorizations({
  connection,
  project,
  tools,
  onDiscover,
}: {
  connection: MCPConnection
  project: Project
  tools: Tools
  onDiscover: (via: string, authorizationId?: string) => void
}) {
  const confirm = useConfirm()
  const [authorizations, setAuthorizations] = useState<Loaded<MCPAuthorization[]>>({ status: 'loading' })
  const [target, setTarget] = useState<AuthorizationTarget>(null)
  const [refusal, setRefusal] = useState<{ title: string; message: string } | null>(null)
  const [consent, setConsent] = useState<(MCPAuthorizationConnectResponse & { name: string }) | null>(null)
  const isOAuth = connection.authentication.type === MCPAuthenticationType.oauth

  const reload = useCallback(() => {
    listMCPAuthorizations(connection.id).then(
      (page) => setAuthorizations({ status: 'ready', value: page.items }),
      (error: unknown) => setAuthorizations({ status: 'error', message: messageOf(error) }),
    )
  }, [connection.id])

  useEffect(reload, [reload])

  async function act(failed: string, work: () => Promise<void>) {
    setRefusal(null)
    try {
      await work()
    } catch (error) {
      setRefusal({ title: failed, message: messageOf(error) })
    }
    reload()
  }

  async function verify(authorization: MCPAuthorization) {
    await act(`Could not verify ${authorization.name}`, async () => {
      const readiness = mcpAuthorizationReadiness(await verifyMCPAuthorization(authorization.id))
      if (readiness.reason === DISCOVERY_SUCCEEDED) toast({ title: `${authorization.name} listed the connection's tools`, variant: 'success' })
      else setRefusal({ title: `${authorization.name} did not pass the check`, message: readiness.message })
    })
  }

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
      setConsent({ ...started, name: authorization.name })
    })
  }

  async function remove(authorization: MCPAuthorization) {
    const removed = await confirm({
      title: `Delete ${authorization.name}?`,
      description: `Sessions in ${project.name} can no longer use it for ${connection.name}. Consent already given upstream is not revoked.`,
      confirmLabel: 'Delete authorization',
      variant: 'destructive',
      onConfirm: () => deleteMCPAuthorization(authorization.id).then(() => null, messageOf),
    })
    if (removed) reload()
  }

  return (
    <>
      <FormSection label={`Authorizations in ${project.name}`} description="The credentials this project's sessions use for this connection.">
        {refusal && <AlertBanner title={refusal.title}>{refusal.message}</AlertBanner>}
        {consent && (
          <AlertBanner
            tone="info"
            title={`Grant access for ${consent.name}`}
            action={{ label: 'Open the consent page', onClick: () => window.open(consent.authorizationUrl, '_blank', 'noopener') }}
          >
            {`Finish in the page that opens, then verify. The link works until ${absoluteAge(consent.expiresAt)}.`}
          </AlertBanner>
        )}
        {authorizations.status === 'loading' && <Skeleton className="h-16 w-full" />}
        {authorizations.status === 'error' && <AlertBanner>{authorizations.message}</AlertBanner>}
        {authorizations.status === 'ready' &&
          (authorizations.value.length === 0 ? (
            <p className="text-body text-fg-muted">No authorizations in this project yet.</p>
          ) : (
            <div className="flex flex-col">
              <DataListHeader columns={AUTHORIZATION_COLUMNS} labels={['Name', 'Status', 'Last verified', '']} />
              {authorizations.value.map((authorization) => {
                const readiness = mcpAuthorizationReadiness(authorization)
                return (
                  <DataListRow key={authorization.id} columns={AUTHORIZATION_COLUMNS}>
                    <DataListName name={authorization.name} secondary={authorization.id} />
                    <DataListCell title={readiness.message}>
                      <StatusText domain="mcpAuthorization" state={readiness.reason} />
                    </DataListCell>
                    <DataListCell title={absoluteAge(authorization.status.lastVerifiedAt) ?? undefined}>
                      {relativeAge(authorization.status.lastVerifiedAt) ?? 'Never'}
                    </DataListCell>
                    <DataListActions className="opacity-100">
                      <DropdownMenu>
                        <DropdownMenuTrigger asChild>
                          <Button variant="ghost" size="icon-sm" aria-label={`Actions for ${authorization.name}`}>
                            <EllipsisVertical />
                          </Button>
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end">
                          {!authorization.deletionTimestamp && (
                            <>
                              {isOAuth && <DropdownMenuItem onSelect={() => void connect(authorization)}>Connect</DropdownMenuItem>}
                              <DropdownMenuItem onSelect={() => void verify(authorization)}>Verify</DropdownMenuItem>
                              <DropdownMenuItem disabled={isOAuth} reason={isOAuth ? OAUTH_DISCOVERY_UNSUPPORTED : undefined} onSelect={() => onDiscover(authorization.name, authorization.id)}>
                                Discover tools
                              </DropdownMenuItem>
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
            </div>
          ))}
        <div>
          <Button variant="outline" size="sm" onClick={() => setTarget('new')}>
            Add authorization
          </Button>
        </div>
      </FormSection>
      {tools.status !== 'idle' && (
        <FormSection label="Tools">
          <ToolList tools={tools} />
        </FormSection>
      )}
      <MCPAuthorizationDialog
        connection={connection}
        target={target}
        onOpenChange={(open) => !open && setTarget(null)}
        onCreate={create}
        onReplaceHeaders={replaceHeaders}
      />
    </>
  )
}

function ToolList({ tools }: { tools: Tools }) {
  if (tools.status === 'idle') return null
  if (tools.status === 'loading') return <Skeleton className="h-16 w-full" />
  if (tools.status === 'error') return <AlertBanner title={`Tools could not be listed with ${tools.via}`}>{tools.message}</AlertBanner>
  return (
    <div className="flex flex-col gap-3">
      <p className="text-meta text-fg-muted">{`${countOf(tools.items.length, 'tool')}, listed with ${tools.via}`}</p>
      <ul className="flex flex-col gap-3">
        {tools.items.map((tool) => (
          <li key={tool.name} className="flex flex-col">
            <span className="font-mono text-body text-foreground">{tool.name}</span>
            {tool.description && <span className="text-meta text-fg-muted">{tool.description}</span>}
          </li>
        ))}
      </ul>
    </div>
  )
}
