import { Link } from 'react-router-dom'
import type { Agent } from '@/api/agents'
import { DataListHeader, DataListSkeleton, EmptyState, SearchGlyph, type SkeletonBar } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { ROUTES } from '@/lib/routes'
import { AGENT_LIST_COLUMNS, AGENT_LIST_LABELS } from './agent-list-columns'
import { AgentRow } from './agent-row'

export type AgentListStatus = 'loading' | 'ready' | 'error'

const SKELETON_SHAPE: SkeletonBar[] = [
  [
    { w: 160, h: 4 },
    { w: 220, h: 3 },
  ],
  { w: 24, h: 3 },
  { w: 140, h: 3 },
  { w: 120, h: 3 },
  { w: 60, h: 3 },
]

function AgentListPagination({ page, totalPages, onPageChange }: { page: number; totalPages: number; onPageChange: (page: number) => void }) {
  return (
    <div className="flex items-center justify-end gap-3 pt-3 text-meta text-fg-muted">
      <Button type="button" variant="ghost" size="sm" disabled={page <= 1} onClick={() => onPageChange(page - 1)}>
        Previous
      </Button>
      <span>{`Page ${page} of ${totalPages}`}</span>
      <Button type="button" variant="ghost" size="sm" disabled={page >= totalPages} onClick={() => onPageChange(page + 1)}>
        Next
      </Button>
    </div>
  )
}

/** The project's agents. `searching` tells an empty search result apart from
 *  a project with no agents, which is the one that offers to create one. */
export function AgentList({
  status,
  agents,
  searching,
  modelNames,
  environmentNames,
  page,
  totalPages,
  onPageChange,
  onRowClick,
  onReload,
}: {
  status: AgentListStatus
  agents: Agent[]
  searching: boolean
  /** Configured model names by id. */
  modelNames: Record<string, string>
  /** Environment names by the version id an agent pins. */
  environmentNames: Record<string, string>
  page: number
  totalPages: number
  onPageChange: (page: number) => void
  onRowClick: (agentId: string) => void
  onReload: () => void
}) {
  if (status === 'error') {
    return (
      <EmptyState
        title="Agents could not be loaded"
        action={
          <Button variant="outline" onClick={onReload}>
            Try again
          </Button>
        }
      />
    )
  }

  if (status === 'loading') {
    return (
      <div className="flex flex-col">
        <DataListHeader columns={AGENT_LIST_COLUMNS} labels={AGENT_LIST_LABELS} />
        <DataListSkeleton columns={AGENT_LIST_COLUMNS} shape={SKELETON_SHAPE} rows={5} />
      </div>
    )
  }

  if (agents.length === 0) {
    return searching ? (
      <EmptyState icon={<SearchGlyph />} title="No agents match" description="Try another name, or clear the search." />
    ) : (
      <EmptyState
        title="No agents yet"
        description="An agent pins a model, an environment and the instructions every session of it follows."
        action={
          <Button asChild variant="outline">
            <Link to={ROUTES.newAgent}>New agent</Link>
          </Button>
        }
      />
    )
  }

  return (
    <div className="flex flex-col">
      <DataListHeader columns={AGENT_LIST_COLUMNS} labels={AGENT_LIST_LABELS} />
      {agents.map((agent) => (
        <AgentRow
          key={agent.id}
          agent={agent}
          modelName={modelNames[agent.currentVersion.configuredModelId] ?? agent.currentVersion.configuredModelId}
          environmentName={environmentNames[agent.currentVersion.environmentVersionId] ?? agent.currentVersion.environmentVersionId}
          onActivate={() => onRowClick(agent.id)}
        />
      ))}
      {totalPages > 1 && <AgentListPagination page={page} totalPages={totalPages} onPageChange={onPageChange} />}
    </div>
  )
}
