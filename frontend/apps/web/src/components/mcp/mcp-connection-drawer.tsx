import { useEffect, useState } from 'react'
import { getMCPConnection, type MCPConnection } from '@/api/mcp-connections'
import { AlertBanner } from '@/components/branded'
import { Drawer, DrawerBody, DrawerContent, DrawerHeader } from '@/components/ui/drawer'
import { Skeleton } from '@/components/ui/skeleton'
import { useCurrentProject } from '@/contexts/current-project-context'
import { useConnectionAuthorizations } from '@/hooks/use-connection-authorizations'
import { MCPAuthorizations } from './mcp-authorizations'

/** One connection's authorizations over the form that needs one, so nothing
 *  typed there is lost. */
export function MCPConnectionDrawer({ connectionId, onClose }: { connectionId: string | null; onClose: () => void }) {
  return (
    <Drawer open={connectionId !== null} onOpenChange={(open) => !open && onClose()}>
      <DrawerContent size="work">{connectionId && <ConnectionAuthorizations key={connectionId} connectionId={connectionId} />}</DrawerContent>
    </Drawer>
  )
}

function ConnectionAuthorizations({ connectionId }: { connectionId: string }) {
  const { project } = useCurrentProject()
  const { list, reload } = useConnectionAuthorizations(connectionId)
  const [connection, setConnection] = useState<MCPConnection | null>(null)
  const [failure, setFailure] = useState<string | null>(null)

  useEffect(() => {
    getMCPConnection(connectionId).then(setConnection, (error: Error) => setFailure(error.message))
  }, [connectionId])

  return (
    <>
      <DrawerHeader title={connection?.name ?? 'MCP connection'} description={connection?.endpointUrl} />
      <DrawerBody>
        {failure && <AlertBanner>{failure}</AlertBanner>}
        {!failure && !(connection && project) && <Skeleton className="h-40 w-full" />}
        {connection && project && <MCPAuthorizations connection={connection} project={project} list={list} reload={reload} />}
      </DrawerBody>
    </>
  )
}
