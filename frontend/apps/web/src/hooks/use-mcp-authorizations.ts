import { useEffect, useState } from 'react'
import type { AgentMCPConnection } from '@/api/agents'
import { MCPAuthenticationType } from '@/api/contract'
import { listAllMCPAuthorizations } from '@/api/mcp-authorizations'
import { listAllMCPConnections } from '@/api/mcp-connections'
import type { Session } from '@/api/sessions'
import { resolveMCPAuthorizations, type MCPAuthorizationOptions } from '@/calc/mcp-authorizations'
import { DISCOVERY_SUCCEEDED, mcpAuthorizationReadiness } from '@/calc/resource-condition'

async function loadOptions(connections: AgentMCPConnection[]): Promise<MCPAuthorizationOptions[]> {
  const available = await listAllMCPConnections()
  const options = connections.map(async ({ connectionName }) => {
    const connection = available.find((item) => item.name === connectionName)
    if (!connection) throw new Error(`MCP connection "${connectionName}" is unavailable.`)
    if (connection.authentication.type === MCPAuthenticationType.none) return []
    const all = await listAllMCPAuthorizations(connection.id)
    const verifiedAuthorizations = all.filter((item) => mcpAuthorizationReadiness(item).reason === DISCOVERY_SUCCEEDED)
    return [{ connectionId: connection.id, connectionName, verifiedAuthorizations }]
  })
  return (await Promise.all(options)).flat()
}

export function useMCPAuthorizations(connections: AgentMCPConnection[], defaults: Session['mcpDefaults'] = []) {
  const [options, setOptions] = useState<MCPAuthorizationOptions[]>()
  const [error, setError] = useState<string>()
  const [selected, setSelected] = useState<Record<string, string | undefined>>({})
  const [refreshCount, setRefreshCount] = useState(0)

  function refresh() {
    setError(undefined)
    setOptions(undefined)
    setRefreshCount((count) => count + 1)
  }

  useEffect(() => {
    if (!connections.length) return
    let active = true
    loadOptions(connections).then(
      (items) => { if (active) setOptions(items) },
      (reason: Error) => { if (active) setError(reason.message) },
    )
    return () => { active = false }
  }, [connections, refreshCount])

  function select(connectionId: string, authorizationId?: string) {
    setSelected((current) => ({ ...current, [connectionId]: authorizationId }))
  }

  const loading = connections.length > 0 && !options && !error
  const { fields, request, problems } = resolveMCPAuthorizations(options ?? [], defaults, selected)
  const blockers = [...problems]
  if (loading) blockers.push('Wait for MCP authorizations to load.')
  if (error) blockers.push('Try loading MCP authorizations again.')

  return {
    fields,
    request,
    loading,
    error,
    blockers,
    refresh,
    select,
    reset: () => setSelected({}),
  }
}

export type MCPAuthorizationState = ReturnType<typeof useMCPAuthorizations>
