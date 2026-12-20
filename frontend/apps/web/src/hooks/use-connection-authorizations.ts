import { useCallback, useEffect, useState } from 'react'
import { listAllMCPAuthorizations, type MCPAuthorization } from '@/api/mcp-authorizations'

export type AuthorizationsRead = { status: 'loading' } | { status: 'ready'; items: MCPAuthorization[] } | { status: 'error'; message: string }

/** The current project's authorizations for one connection, kept on screen
 *  while they are read again. */
export function useConnectionAuthorizations(connectionId: string) {
  const [list, setList] = useState<AuthorizationsRead>({ status: 'loading' })
  const reload = useCallback(() => {
    listAllMCPAuthorizations(connectionId).then(
      (items) => setList({ status: 'ready', items }),
      (error: Error) => setList({ status: 'error', message: error.message }),
    )
  }, [connectionId])
  useEffect(reload, [reload])
  return { list, reload }
}
