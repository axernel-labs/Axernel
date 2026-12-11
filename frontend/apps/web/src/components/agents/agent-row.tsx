import type { Agent } from '@/api/agents'
import { absoluteAge, DataListCell, DataListName, DataListRow, relativeAge } from '@/components/branded'
import { AGENT_LIST_COLUMNS } from './agent-list-columns'

export function AgentRow({
  agent,
  modelName,
  environmentName,
  onActivate,
}: {
  agent: Agent
  modelName: string
  environmentName: string
  onActivate: () => void
}) {
  return (
    <DataListRow columns={AGENT_LIST_COLUMNS} onActivate={onActivate} label={agent.name}>
      <DataListName name={agent.name} secondary={agent.description || undefined} mono={false} />
      <DataListCell numeric>{agent.currentVersion.version}</DataListCell>
      <DataListCell title={modelName}>{modelName}</DataListCell>
      <DataListCell title={environmentName}>{environmentName}</DataListCell>
      <DataListCell title={absoluteAge(agent.updatedAt) ?? undefined}>{relativeAge(agent.updatedAt)}</DataListCell>
    </DataListRow>
  )
}
