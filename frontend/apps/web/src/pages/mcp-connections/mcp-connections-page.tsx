import { useCallback, useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { createMCPConnection, listAllMCPConnections, type CreateMCPConnectionRequest, type MCPConnection } from '@/api/mcp-connections'
import { PageHeader } from '@/components/branded'
import { MCPConnectionDialog } from '@/components/mcp/mcp-connection-dialog'
import { MCPConnectionDrawer } from '@/components/mcp/mcp-connection-drawer'
import { MCPConnectionList, type ListStatus } from '@/components/mcp/mcp-connection-list'
import { Button } from '@/components/ui/button'
import { toast } from '@/components/ui/use-toast'

// The open connection is in the address, so a link opens it.
const OPEN_PARAM = 'connection'

export function MCPConnectionsPage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const openId = searchParams.get(OPEN_PARAM)
  const [status, setStatus] = useState<ListStatus>('loading')
  const [connections, setConnections] = useState<MCPConnection[]>([])
  const [creating, setCreating] = useState(false)

  const reload = useCallback(() => {
    setStatus('loading')
    listAllMCPConnections().then(
      (list) => {
        setConnections(list)
        setStatus('ready')
      },
      () => setStatus('error'),
    )
  }, [])

  // `OrganisationGate` remounts this page when the organisation changes.
  useEffect(reload, [reload])

  const open = (id: string | null) => setSearchParams(id ? { [OPEN_PARAM]: id } : {})

  async function create(input: CreateMCPConnectionRequest) {
    const connection = await createMCPConnection(input)
    toast({ title: `Created ${connection.name}`, variant: 'success' })
    setCreating(false)
    reload()
    open(connection.id)
  }

  return (
    <>
      <PageHeader actions={<Button onClick={() => setCreating(true)}>New MCP connection</Button>} />
      <MCPConnectionList status={status} connections={connections} onOpen={(connection) => open(connection.id)} onCreate={() => setCreating(true)} onReload={reload} />
      <MCPConnectionDialog open={creating} onOpenChange={setCreating} onSubmit={create} />
      <MCPConnectionDrawer connectionId={openId} onClose={() => open(null)} />
    </>
  )
}
