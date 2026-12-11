import { absoluteAge, DataListCell, DataListHeader, DataListName, DataListRow, DataListSkeleton, EmptyState, relativeAge, type SkeletonBar } from '@/components/branded'
import { Button } from '@/components/ui/button'
import type { MCPConnection } from '@/api/mcp-connections'
import { AUTHENTICATION_LABEL } from './labels'

export type ListStatus = 'loading' | 'ready' | 'error'

const COLUMNS = 'minmax(200px,320px) minmax(200px,1fr) 120px 100px'
const LABELS = ['Name', 'Endpoint URL', 'Authentication', 'Created']

const SKELETON_SHAPE: SkeletonBar[] = [[{ w: 120, h: 4 }, { w: 200, h: 3 }], { w: 220, h: 3 }, { w: 60, h: 3 }, { w: 60, h: 3 }]

export function MCPConnectionList({
  status,
  connections,
  onOpen,
  onCreate,
  onReload,
}: {
  status: ListStatus
  connections: MCPConnection[]
  onOpen: (connection: MCPConnection) => void
  onCreate: () => void
  onReload: () => void
}) {
  if (status === 'error') {
    return <EmptyState title="MCP connections could not be loaded" action={<Button variant="outline" onClick={onReload}>Try again</Button>} />
  }

  if (status === 'loading') {
    return (
      <div className="flex flex-col">
        <DataListHeader columns={COLUMNS} labels={LABELS} />
        <DataListSkeleton columns={COLUMNS} shape={SKELETON_SHAPE} rows={3} />
      </div>
    )
  }

  if (connections.length === 0) {
    return (
      <EmptyState
        title="No MCP connections yet"
        description="An MCP connection is an MCP server this organisation's agents can call tools on."
        action={<Button variant="outline" onClick={onCreate}>New MCP connection</Button>}
      />
    )
  }

  return (
    <div className="flex flex-col">
      <DataListHeader columns={COLUMNS} labels={LABELS} />
      {connections.map((connection) => (
        <DataListRow key={connection.id} columns={COLUMNS} onActivate={() => onOpen(connection)} label={connection.name}>
          <DataListName name={connection.name} secondary={connection.description || undefined} mono={false} />
          <DataListCell mono title={connection.endpointUrl}>{connection.endpointUrl}</DataListCell>
          <DataListCell>{AUTHENTICATION_LABEL[connection.authentication.type]}</DataListCell>
          <DataListCell title={absoluteAge(connection.createdAt) ?? undefined}>{relativeAge(connection.createdAt)}</DataListCell>
        </DataListRow>
      ))}
    </div>
  )
}
