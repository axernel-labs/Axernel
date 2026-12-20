import { useEffect, useState } from 'react'
import { MCPAuthenticationType } from '@/api/contract'
import { discoverMCPTools, type MCPConnection, type MCPTool } from '@/api/mcp-connections'
import { authorizationVerified } from '@/calc/mcp-authorizations'
import { AlertBanner, SearchField, SectionHeader } from '@/components/branded'
import { Pagination } from '@/components/shared/pagination'
import { Skeleton } from '@/components/ui/skeleton'
import type { AuthorizationsRead } from '@/hooks/use-connection-authorizations'
import { useFinder } from '@/hooks/use-finder'

const NONE: MCPTool[] = []

type Read = { status: 'loading' } | { status: 'ready'; tools: MCPTool[] } | { status: 'error'; message: string }

/** What the connection offers, asked of the server itself with the first
 *  authorization that works. */
export function MCPTools({ connection, authorizations }: { connection: MCPConnection; authorizations: AuthorizationsRead }) {
  const { type } = connection.authentication
  const working = authorizations.status === 'ready' ? authorizations.items.find((item) => !item.deletionTimestamp && authorizationVerified(item)) : undefined
  const listable = type === MCPAuthenticationType.none || (type === MCPAuthenticationType.headers && working !== undefined)
  return (
    <section aria-label="Tools">
      <SectionHeader title="Tools" />
      {listable ? (
        <ToolList key={working?.id} connectionId={connection.id} authorizationId={working?.id} />
      ) : (
        <p className="text-body text-fg-muted">
          {type === MCPAuthenticationType.oauth
            ? 'Axernel cannot list the tools of a connection that uses OAuth yet. Agents can still call them.'
            : authorizations.status === 'ready' && 'Add an authorization that works to see the tools.'}
        </p>
      )}
    </section>
  )
}

function ToolList({ connectionId, authorizationId }: { connectionId: string; authorizationId?: string }) {
  const [read, setRead] = useState<Read>({ status: 'loading' })
  const { rows, noMatch, search, pages } = useFinder(read.status === 'ready' ? read.tools : NONE, ({ name, description }) => `${name} ${description}`)

  useEffect(() => {
    discoverMCPTools(connectionId, authorizationId ? { authorizationId } : {}).then(
      (tools) => setRead({ status: 'ready', tools }),
      (error: Error) => setRead({ status: 'error', message: error.message }),
    )
  }, [connectionId, authorizationId])

  if (read.status === 'loading') return <Skeleton className="h-24 w-full" />
  if (read.status === 'error') return <AlertBanner title="The tools could not be listed">{read.message}</AlertBanner>
  if (read.tools.length === 0) return <p className="text-body text-fg-muted">The server offers no tools.</p>
  return (
    <>
      <SearchField {...search} placeholder="Find a tool" label="Find a tool" className="mb-3 max-w-[320px]" />
      <dl>
        {rows.map((tool) => (
          <div key={tool.name} className="grid grid-cols-[minmax(0,1fr)_minmax(0,2fr)] gap-4 border-t border-border-subtle py-2.5">
            <dt className="font-mono text-meta [overflow-wrap:anywhere]">{tool.name}</dt>
            <dd className="text-body text-fg-muted">{tool.description}</dd>
          </div>
        ))}
      </dl>
      {noMatch && <p className="text-body text-fg-muted">No tool matches.</p>}
      <Pagination {...pages} />
    </>
  )
}
