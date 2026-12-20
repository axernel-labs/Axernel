import { useEffect, useState } from 'react'
import { useParams } from 'react-router-dom'
import { MCPAuthenticationType } from '@/api/contract'
import { getMCPConnection, type MCPConnection } from '@/api/mcp-connections'
import type { Project } from '@/api/projects'
import { EmptyState, PageHeader, SectionHeader } from '@/components/branded'
import { AUTHENTICATION_LABEL } from '@/components/mcp/labels'
import { MCPAuthorizations } from '@/components/mcp/mcp-authorizations'
import { MCPTools } from '@/components/mcp/mcp-tools'
import { UsedByLinks } from '@/components/shared/used-by'
import { Skeleton } from '@/components/ui/skeleton'
import { useCurrentProject } from '@/contexts/current-project-context'
import { useConnectionAuthorizations } from '@/hooks/use-connection-authorizations'
import { useProjectAgents } from '@/hooks/use-project-agents'
import { ROUTES } from '@/lib/routes'

const BACK = { to: ROUTES.mcpConnections, label: 'MCP connections' }

/** `/mcp-connections/:connectionId`: whose access this project has to one
 *  connection, the tools it offers and the agents that use it. */
export function MCPConnectionPage() {
  const connectionId = useParams().connectionId!
  const { status, project } = useCurrentProject()
  const [connection, setConnection] = useState<MCPConnection | null>(null)
  const [failure, setFailure] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false
    setConnection(null)
    setFailure(null)
    getMCPConnection(connectionId).then(
      (found) => {
        if (!cancelled) setConnection(found)
      },
      (error: Error) => {
        if (!cancelled) setFailure(error.message)
      },
    )
    return () => {
      cancelled = true
    }
  }, [connectionId])

  if (failure) return <EmptyState title="This connection could not be loaded" description={failure} />
  if (!connection || status === 'loading') return <Skeleton className="h-40 w-full" />

  const { type, headers, oauth } = connection.authentication
  const facts = [AUTHENTICATION_LABEL[type], headers?.requiredHeaders.join(', '), oauth?.scopes?.join(' ')].filter(Boolean).join(' · ')
  return (
    <>
      <PageHeader
        title={connection.name}
        back={BACK}
        subtitle={
          <>
            {connection.description && <span className="block">{connection.description}</span>}
            <span className="font-mono text-meta">{connection.endpointUrl}</span>
            <span className="block text-meta">{facts}</span>
          </>
        }
      />
      {project ? (
        // Authorizations belong to the project: another project starts from its own.
        <InProject key={`${project.id}:${connection.id}`} connection={connection} project={project} />
      ) : (
        <p className="text-body text-fg-muted">Authorizations belong to a project. Pick one in the sidebar to use this connection from it.</p>
      )}
    </>
  )
}

function InProject({ connection, project }: { connection: MCPConnection; project: Project }) {
  const { list, reload } = useConnectionAuthorizations(connection.id)
  const agents = useProjectAgents()?.filter((agent) => agent.currentVersion.spec.mcpConnections.some(({ connectionName }) => connectionName === connection.name))
  return (
    <div className="flex flex-col gap-10">
      {connection.authentication.type !== MCPAuthenticationType.none && <MCPAuthorizations connection={connection} project={project} list={list} reload={reload} />}
      <MCPTools connection={connection} authorizations={list} />
      {agents && (
        <section aria-label="Used by">
          <SectionHeader title="Used by" />
          {agents.length === 0 ? <p className="text-body text-fg-muted">{`No agent in ${project.name} uses it yet. Add it under Tools in an agent.`}</p> : <UsedByLinks agents={agents} />}
        </section>
      )}
    </div>
  )
}
