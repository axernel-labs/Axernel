import { MCPAuthenticationType, MCPAuthorizationConditionStatus } from '@/api/contract'
import type { MCPAuthorization } from '@/api/mcp-authorizations'
import type { Session } from '@/api/sessions'
import { DISCOVERY_SUCCEEDED, READY } from './resource-condition'

export type MCPAuthorizationOptions = {
  connectionId: string
  connectionName: string
  authentication: MCPAuthenticationType
  authorizations?: MCPAuthorization[]
}

function verified(authorization: MCPAuthorization) {
  const ready = authorization.status.conditions?.find((condition) => condition.type === READY)
  return ready?.status === MCPAuthorizationConditionStatus.True && ready.reason === DISCOVERY_SUCCEEDED
}

export function resolveMCPAuthorizations(
  connections: MCPAuthorizationOptions[],
  defaults: Session['mcpDefaults'],
  selected: Record<string, string | undefined>,
) {
  const fields = connections.map(({ connectionId, connectionName, authentication, authorizations: all }) => {
    const sessionDefault = defaults?.find((item) => item.connectionId === connectionId)
    const hasInlineCredentials = sessionDefault !== undefined && sessionDefault.authorizationId === undefined
    const available = (all ?? []).filter((item) => !item.deletionTimestamp)
    const saved = available.find((item) => item.id === sessionDefault?.authorizationId)
    const defaultAuthorization = saved && (authentication === MCPAuthenticationType.headers || verified(saved)) ? saved : undefined
    const authorizations = available.filter((item) => item !== saved && verified(item))
    const selection = selected[connectionId]
    const selectedId = authorizations.find((item) => item.id === selection)?.id
    const lookupFailed = all === undefined
    const required = lookupFailed ? !sessionDefault : !hasInlineCredentials && !defaultAuthorization
    const selectionUnavailable = !lookupFailed && selection !== undefined && !selectedId
    const defaultUnavailable = !lookupFailed && !!sessionDefault?.authorizationId && !defaultAuthorization && !selection
    const warning = defaultAuthorization && !verified(defaultAuthorization) && !selection
      ? `The session authorization for ${connectionName} is unverified. You can still run, but the connection may fail.`
      : undefined

    return {
      connectionId,
      connectionName,
      authorizations,
      defaultAuthorization,
      hasInlineCredentials,
      required,
      selectedId,
      selectionUnavailable,
      defaultUnavailable,
      warning,
      lookupFailed,
      canUseDefault: !required && !selection,
    }
  })

  const problems: string[] = []
  for (const field of fields) {
    if (field.lookupFailed) {
      if (!field.canUseDefault) problems.push(`Try loading authorizations for ${field.connectionName} again.`)
    } else if (field.required && !field.authorizations.length) {
      problems.push(`Add or verify an authorization for ${field.connectionName}.`)
    } else if (field.selectionUnavailable) {
      problems.push(`Choose another authorization for ${field.connectionName}.`)
    } else if (field.required && !field.selectedId) {
      problems.push(`Choose an authorization for ${field.connectionName}.`)
    }
  }

  const mcpCredentials = fields.flatMap(({ connectionName, selectedId }) =>
    selectedId ? [{ connectionName, authorizationId: selectedId }] : [],
  )

  return {
    fields,
    problems,
    request: mcpCredentials.length ? { mcpCredentials } : {},
  }
}
