import { useCallback, useEffect, useState } from 'react'
import { Navigate, useNavigate, useSearchParams } from 'react-router-dom'
import { MCPAuthenticationType } from '@/api/contract'
import { listAllMCPAuthorizations } from '@/api/mcp-authorizations'
import { createMCPConnection, listAllMCPConnections, type CreateMCPConnectionRequest, type MCPConnection } from '@/api/mcp-connections'
import { connectionStanding } from '@/calc/mcp-authorizations'
import { DataListSkeleton, EmptyState, PageHeader } from '@/components/branded'
import { MCPConnectionForm } from '@/components/mcp/mcp-connection-form'
import { CONNECTION_COLUMNS, MCPConnectionList } from '@/components/mcp/mcp-connection-list'
import { Button } from '@/components/ui/button'
import { toast } from '@/components/ui/use-toast'
import { useCurrentOrganisation } from '@/contexts/current-organisation-context'
import { useCurrentProject } from '@/contexts/current-project-context'
import { useProjectAgents } from '@/hooks/use-project-agents'
import { mcpConnectionPath } from '@/lib/routes'

type Loaded = { status: 'loading' } | { status: 'error' } | { status: 'ready'; connections: MCPConnection[] }

const NONE: MCPConnection[] = []

export function MCPConnectionsPage() {
  const navigate = useNavigate()
  // Where an open connection used to be in the address; saved links still say it.
  const linkedId = useSearchParams()[0].get('connection')
  const { organisation } = useCurrentOrganisation()
  const projectId = useCurrentProject().project?.id
  const agents = useProjectAgents()
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })
  const [standings, setStandings] = useState(new Map<string, ReturnType<typeof connectionStanding>>())
  const [creating, setCreating] = useState(false)
  const connections = loaded.status === 'ready' ? loaded.connections : NONE

  const reload = useCallback(() => {
    setLoaded({ status: 'loading' })
    listAllMCPConnections().then(
      (list) => setLoaded({ status: 'ready', connections: list }),
      () => setLoaded({ status: 'error' }),
    )
  }, [])
  // `OrganisationGate` remounts this page when the organisation changes.
  useEffect(reload, [reload])

  // ponytail: one request per connection, because a connection does not carry
  // its project's authorizations.
  useEffect(() => {
    let stale = false
    setStandings(new Map())
    for (const { id, authentication } of projectId ? connections : NONE) {
      const read = authentication.type === MCPAuthenticationType.none ? Promise.resolve([]) : listAllMCPAuthorizations(id)
      read.then(
        (authorizations) => !stale && setStandings((before) => new Map(before).set(id, connectionStanding(authentication.type, authorizations))),
        // The row still opens the connection, which says what went wrong.
        () => {},
      )
    }
    return () => {
      stale = true
    }
  }, [connections, projectId])

  async function create(input: CreateMCPConnectionRequest) {
    const connection = await createMCPConnection(input)
    toast({ title: `Added ${connection.name}`, variant: 'success' })
    navigate(mcpConnectionPath(connection.id))
  }

  if (linkedId) return <Navigate to={mcpConnectionPath(linkedId)} replace />

  return (
    <>
      <PageHeader
        title="MCP connections"
        subtitle={`Tool servers shared by every project in ${organisation!.name}.`}
        actions={
          <Button aria-expanded={creating} onClick={() => setCreating(!creating)}>
            New connection
          </Button>
        }
      />
      {creating && <MCPConnectionForm onSubmit={create} onCancel={() => setCreating(false)} />}
      {loaded.status === 'loading' && <DataListSkeleton columns={CONNECTION_COLUMNS} shape={[[{ w: 120, h: 4 }, { w: 200, h: 3 }], { w: 60, h: 3 }, { w: 100, h: 3 }, { w: 60, h: 3 }]} rows={3} />}
      {loaded.status === 'error' && <EmptyState title="MCP connections could not be loaded" action={<Button variant="outline" onClick={reload}>Try again</Button>} />}
      {connections.length > 0 && <MCPConnectionList connections={connections} standings={standings} agents={agents} />}
      {loaded.status === 'ready' && connections.length === 0 && !creating && (
        <EmptyState
          title="No MCP connections yet"
          description="Connect a tool server such as GitHub or Linear. Each project sets up its own access."
          action={<Button variant="outline" onClick={() => setCreating(true)}>New connection</Button>}
        />
      )}
    </>
  )
}
