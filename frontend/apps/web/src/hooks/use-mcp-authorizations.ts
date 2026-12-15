import { useEffect, useState } from 'react'
import type { AgentMCPConnection } from '@/api/agents'
import { APIErrorCode, MCPAuthenticationType } from '@/api/contract'
import { listAllMCPAuthorizations } from '@/api/mcp-authorizations'
import { listAllMCPConnections } from '@/api/mcp-connections'
import { isNotFound, refusedWith } from '@/api/refusals'
import type { Session } from '@/api/sessions'
import { resolveMCPAuthorizations, type MCPAuthorizationOptions } from '@/calc/mcp-authorizations'

type Lookup = {
  options: MCPAuthorizationOptions[]
  connectionsFailed?: boolean
  missingConnection?: string
}

async function loadOptions(connections: AgentMCPConnection[]): Promise<Lookup> {
  const available = await listAllMCPConnections().catch(() => undefined)
  if (!available) return { options: [], connectionsFailed: true }

  const authenticated = []
  for (const { connectionName } of connections) {
    const connection = available.find((item) => item.name === connectionName)
    if (!connection) return { options: [], missingConnection: connectionName }
    if (connection.authentication.type !== MCPAuthenticationType.none) authenticated.push(connection)
  }

  const options = await Promise.all(authenticated.map(async (connection) => ({
    connectionId: connection.id,
    connectionName: connection.name,
    authentication: connection.authentication.type,
    authorizations: await listAllMCPAuthorizations(connection.id).catch(() => undefined),
  })))
  return { options }
}

export function useMCPAuthorizations(
  scope: 'session' | 'run',
  connections: AgentMCPConnection[],
  defaults: Session['mcpDefaults'] = [],
) {
  const [lookup, setLookup] = useState<Lookup>()
  const [selected, setSelected] = useState<Record<string, string | undefined>>({})
  const [refreshCount, setRefreshCount] = useState(0)
  const [defaultsBlocked, setDefaultsBlocked] = useState(false)
  const { fields, request, problems } = resolveMCPAuthorizations(lookup?.options ?? [], defaults, selected)
  const lookupFailed = lookup?.connectionsFailed || fields.some((field) => field.lookupFailed)

  function refresh() {
    if (lookup?.missingConnection || fields.some((field) => field.required)) setDefaultsBlocked(true)
    else if (!lookupFailed) setDefaultsBlocked(false)
    setLookup(undefined)
    setRefreshCount((count) => count + 1)
  }

  useEffect(() => {
    if (!connections.length) return
    let active = true
    loadOptions(connections).then((result) => { if (active) setLookup(result) })
    return () => { active = false }
  }, [connections, refreshCount])

  function select(connectionId: string, authorizationId?: string) {
    setSelected((current) => ({ ...current, [connectionId]: authorizationId }))
  }

  async function refreshAfterRefusal(error: unknown) {
    const message = (error as Error).message
    const deleting = refusedWith(error, APIErrorCode.mcp_authorization_deleting)
    if (!connections.length || (!deleting && !isNotFound(error))) return message

    const updated = await loadOptions(connections)
    setLookup(updated)
    const resolved = resolveMCPAuthorizations(updated.options, defaults, selected)
    const unavailable = resolved.fields.some((field) => field.selectionUnavailable || field.defaultUnavailable)
    if (deleting || unavailable) setDefaultsBlocked(true)
    return unavailable ? null : message
  }

  const loading = connections.length > 0 && !lookup
  const blockers = [...problems]
  if (loading) blockers.push('Wait for MCP authorizations to load.')
  if (lookup?.missingConnection) blockers.push(`MCP connection "${lookup.missingConnection}" is unavailable.`)
  const hasOverride = Object.values(selected).some(Boolean)
  const canUseDefaults = scope === 'run' && !defaultsBlocked && !(lookup?.connectionsFailed && hasOverride)
  if (lookupFailed && !canUseDefaults && !problems.length) {
    blockers.push('Try loading MCP authorizations again.')
  }

  return {
    scope,
    fields,
    request,
    loading,
    connectionsFailed: lookup?.connectionsFailed,
    missingConnection: lookup?.missingConnection,
    blockers,
    refresh,
    select,
    refreshAfterRefusal,
    reset: () => setSelected({}),
  }
}

export type MCPAuthorizationState = ReturnType<typeof useMCPAuthorizations>
