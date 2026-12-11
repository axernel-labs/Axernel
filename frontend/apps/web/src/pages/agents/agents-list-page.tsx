import { useCallback, useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { listAllAgents, type Agent } from '@/api/agents'
import { listAllConfiguredModels } from '@/api/configured-models'
import { listAllEnvironmentsWithVersions } from '@/api/environments'
import { pinnedEnvironmentLabel } from '@/calc/environment-choices'
import { filterAgents } from '@/calc/filter-agents'
import { AgentList, type AgentListStatus } from '@/components/agents/agent-list'
import { PageHeader, SearchField } from '@/components/branded'
import { PaginatedPage } from '@/components/shared/pagination'
import { Button } from '@/components/ui/button'
import { agentPath, ROUTES } from '@/lib/routes'

const PAGE_SIZE = 20

// ponytail: every agent is loaded into the browser, because the endpoint has
// no search parameter; move the search server side when it does.
export function AgentsListPage() {
  const navigate = useNavigate()
  const [page, setPage] = useState(1)
  const [query, setQuery] = useState('')
  const [status, setStatus] = useState<AgentListStatus>('loading')
  const [agents, setAgents] = useState<Agent[]>([])
  const [modelNames, setModelNames] = useState<Record<string, string>>({})
  const [environmentNames, setEnvironmentNames] = useState<Record<string, string>>({})

  const load = useCallback(() => {
    setStatus('loading')
    Promise.all([listAllAgents(), listAllConfiguredModels(), listAllEnvironmentsWithVersions()]).then(
      ([allAgents, models, choices]) => {
        setAgents(allAgents)
        setModelNames(Object.fromEntries(models.map((model) => [model.id, model.name])))
        const pinned = allAgents.map((agent) => agent.currentVersion.environmentVersionId)
        setEnvironmentNames(Object.fromEntries(pinned.map((versionId) => [versionId, pinnedEnvironmentLabel(choices, versionId)])))
        setStatus('ready')
      },
      () => setStatus('error'),
    )
  }, [])

  useEffect(load, [load])

  const filtered = filterAgents(agents, query)
  const totalPages = Math.max(1, Math.ceil(filtered.length / PAGE_SIZE))

  return (
    <PaginatedPage>
      <PageHeader
        actions={
          <Button asChild>
            <Link to={ROUTES.newAgent}>New agent</Link>
          </Button>
        }
      />
      {(agents.length > 0 || query) && (
        <div className="mb-3 border-b border-border-subtle pb-3">
          <SearchField
            value={query}
            onChange={(next) => {
              setQuery(next)
              setPage(1)
            }}
            placeholder="Search agents"
            label="Search agents"
            className="max-w-[300px]"
          />
        </div>
      )}
      <AgentList
        status={status}
        agents={filtered.slice((page - 1) * PAGE_SIZE, page * PAGE_SIZE)}
        searching={query.trim() !== ''}
        modelNames={modelNames}
        environmentNames={environmentNames}
        page={page}
        totalPages={totalPages}
        onPageChange={setPage}
        onRowClick={(id) => navigate(agentPath(id))}
        onReload={load}
      />
    </PaginatedPage>
  )
}
