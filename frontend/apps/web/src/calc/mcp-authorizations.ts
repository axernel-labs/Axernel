import type { MCPAuthorization } from '@/api/mcp-authorizations'
import type { Session } from '@/api/sessions'

export type MCPAuthorizationOptions = {
  connectionId: string
  connectionName: string
  verifiedAuthorizations: Pick<MCPAuthorization, 'id' | 'name'>[]
}

export function resolveMCPAuthorizations(
  connections: MCPAuthorizationOptions[],
  defaults: Session['mcpDefaults'],
  selected: Record<string, string | undefined>,
) {
  const fields = connections.map(({ connectionId, connectionName, verifiedAuthorizations }) => {
    const sessionDefault = defaults?.find((item) => item.connectionId === connectionId)
    const defaultAuthorization = verifiedAuthorizations.find((item) => item.id === sessionDefault?.authorizationId)
    const hasInlineCredentials = sessionDefault !== undefined && sessionDefault.authorizationId === undefined
    const authorizations = verifiedAuthorizations.filter((item) => item.id !== defaultAuthorization?.id)
    const selectedId = authorizations.find((item) => item.id === selected[connectionId])?.id

    return {
      connectionId,
      connectionName,
      authorizations,
      defaultAuthorization,
      hasInlineCredentials,
      required: !hasInlineCredentials && !defaultAuthorization,
      selectedId,
      selectionUnavailable: selected[connectionId] !== undefined && selectedId === undefined,
    }
  })

  const problems: string[] = []
  for (const field of fields) {
    if (field.required && !field.authorizations.length) {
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
