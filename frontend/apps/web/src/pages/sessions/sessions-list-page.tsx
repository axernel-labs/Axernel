import { useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { listAllAgents } from '@/api/agents'
import { SESSION_VIEWS } from '@/calc/filter-sessions'
import { PageHeader } from '@/components/branded'
import { SessionList } from '@/components/sessions/session-list'
import { Button } from '@/components/ui/button'
import { useCurrentProject } from '@/contexts/current-project-context'
import { ROUTES } from '@/lib/routes'

/** `/sessions`: `?view=` and `?agentId=` open it filtered. */
export function SessionsListPage() {
  const project = useCurrentProject().project!
  const [searchParams] = useSearchParams()
  const [agentNames, setAgentNames] = useState(new Map<string, string>())
  const view = SESSION_VIEWS.find((candidate) => candidate === searchParams.get('view'))

  useEffect(() => {
    listAllAgents().then(
      (agents) => setAgentNames(new Map(agents.map((agent) => [agent.id, agent.name]))),
      () => {},
    )
  }, [])

  return (
    <>
      <PageHeader
        title="Sessions"
        subtitle={`Every session in ${project.name}, from your code or from this console.`}
        actions={
          <Button asChild>
            <Link to={ROUTES.runAgent}>New session</Link>
          </Button>
        }
      />
      <SessionList agentNames={agentNames} initialView={view} initialAgentId={searchParams.get('agentId') ?? undefined} />
    </>
  )
}
