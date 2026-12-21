import { useNavigate } from 'react-router-dom'
import type { Agent } from '@/api/agents'
import type { MCPConnection } from '@/api/mcp-connections'
import { DataListCell, DataListName, DataListRow, SearchField } from '@/components/branded'
import { Pagination } from '@/components/shared/pagination'
import { usedByLabel } from '@/components/shared/used-by'
import { useFinder } from '@/hooks/use-finder'
import { cn } from '@/lib/utils'
import { mcpConnectionPath } from '@/lib/routes'
import { AUTHENTICATION_LABEL } from './labels'

export const CONNECTION_COLUMNS = 'minmax(0,1.6fr) 130px minmax(0,1.3fr) 110px'

/** The organisation's connections, with whether the current project can use
 *  each. `standings` fill in a moment after the rows. */
export function MCPConnectionList({ connections, standings, agents }: { connections: MCPConnection[]; standings: Map<string, { label: string; ok: boolean }>; agents: Agent[] | null }) {
  const navigate = useNavigate()
  const { rows, noMatch, search, pages } = useFinder(connections, ({ name, description, endpointUrl }) => `${name} ${description} ${endpointUrl}`)
  return (
    <>
      <SearchField {...search} placeholder="Find a connection" label="Find a connection" className="mb-3 max-w-[320px]" />
      {rows.map(({ id, name, endpointUrl, authentication }) => {
        const standing = standings.get(id)
        return (
          <DataListRow key={id} columns={CONNECTION_COLUMNS} label={name} onActivate={() => navigate(mcpConnectionPath(id))}>
            <DataListName name={name} secondary={endpointUrl} mono={false} />
            <DataListCell>{AUTHENTICATION_LABEL[authentication.type]}</DataListCell>
            <DataListCell className={cn(standing && !standing.ok && 'text-warn')}>{standing?.label}</DataListCell>
            <DataListCell>{usedByLabel(agents && agents.filter((agent) => agent.currentVersion.spec.mcpConnections.some(({ connectionName }) => connectionName === name)))}</DataListCell>
          </DataListRow>
        )
      })}
      {noMatch && <p className="py-6 text-body text-fg-muted">No matching connections</p>}
      <Pagination {...pages} />
    </>
  )
}
