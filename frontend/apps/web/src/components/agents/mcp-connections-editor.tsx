import type { MCPConnection } from '@/api/mcp-connections'
import { NEW_MCP_CONNECTION, type MCPConnectionRow } from '@/calc/agent-draft'
import { FieldShell } from '@/components/branded'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { ROUTES } from '@/lib/routes'
import { useRowKeys } from '@/lib/use-row-keys'
import { ListEditor, ListEditorRow } from './list-editor'

/** The organisation's MCP connections the agent may call, by name, with all
 *  of a connection's tools or only the ones listed. */
export function MCPConnectionsEditor({
  rows,
  onChange,
  connections,
  disabled,
}: {
  rows: MCPConnectionRow[]
  onChange: (rows: MCPConnectionRow[]) => void
  connections: MCPConnection[]
  disabled?: boolean
}) {
  const patch = (index: number, change: Partial<MCPConnectionRow>) => onChange(rows.map((row, at) => (at === index ? { ...row, ...change } : row)))
  const rowKeys = useRowKeys(rows.length)

  return (
    <ListEditor
      addLabel="Add MCP connection"
      onAdd={() => onChange([...rows, NEW_MCP_CONNECTION])}
      available={connections.length > 0}
      missing={{ text: 'This organisation has no MCP connections yet.', to: ROUTES.mcpConnections, linkLabel: 'Add one' }}
      disabled={disabled}
    >
      {rows.map((row, index) => {
        const id = (field: string) => `agent-mcp-${index}-${field}`
        return (
          <ListEditorRow
            key={rowKeys.keys[index]}
            onRemove={() => {
              rowKeys.removed(index)
              onChange(rows.filter((_, at) => at !== index))
            }}
            removeLabel={`Remove MCP connection ${row.connectionName}`}
            disabled={disabled}
          >
            <FieldShell span={1} label="MCP connection" htmlFor={id('name')}>
              <Select value={row.connectionName} onValueChange={(connectionName) => patch(index, { connectionName })} disabled={disabled}>
                <SelectTrigger id={id('name')}>
                  <SelectValue placeholder="Choose a connection" />
                </SelectTrigger>
                <SelectContent>
                  {connections.map((connection) => (
                    <SelectItem key={connection.id} value={connection.name}>
                      {connection.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </FieldShell>
            <FieldShell span={1} label="All tools" htmlFor={id('all')} hint={row.allTools ? 'Every tool the connection offers, now and later.' : 'Only the tools listed below.'}>
              <div className="flex h-8 items-center">
                <Switch id={id('all')} checked={row.allTools} onCheckedChange={(allTools) => patch(index, { allTools })} disabled={disabled} />
              </div>
            </FieldShell>
            {!row.allTools && (
              <FieldShell label="Allowed tools" htmlFor={id('tools')} hint="Exact tool names, one per line.">
                <Textarea id={id('tools')} rows={3} className="font-mono" placeholder={'search_issues\nget_issue'} value={row.toolsText} onChange={(event) => patch(index, { toolsText: event.target.value })} disabled={disabled} />
              </FieldShell>
            )}
          </ListEditorRow>
        )
      })}
    </ListEditor>
  )
}
