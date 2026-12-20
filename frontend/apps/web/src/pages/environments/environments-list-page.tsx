import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { listAllEnvironmentsWithVersions } from '@/api/environments'
import { pinnedEnvironment, type EnvironmentChoice } from '@/calc/environment-choices'
import { PageHeader } from '@/components/branded'
import { EnvironmentList, type EnvironmentListStatus } from '@/components/environments/environment-list'
import { Button } from '@/components/ui/button'
import { useProjectAgents } from '@/hooks/use-project-agents'
import { ROUTES } from '@/lib/routes'

export function EnvironmentsListPage() {
  const [status, setStatus] = useState<EnvironmentListStatus>('loading')
  const [choices, setChoices] = useState<EnvironmentChoice[]>([])
  const agents = useProjectAgents()

  const load = useCallback(() => {
    setStatus('loading')
    listAllEnvironmentsWithVersions().then(
      (found) => {
        setChoices(found)
        setStatus('ready')
      },
      () => setStatus('error'),
    )
  }, [])
  const agentsUsing = Object.fromEntries(choices.map(({ environment }) => [environment.id, agents && agents.filter((agent) => pinnedEnvironment(choices, agent.currentVersion.environmentVersionId)?.environment.id === environment.id)]))

  useEffect(load, [load])

  return (
    <>
      <PageHeader
        title="Environments"
        subtitle="Environments define the image, resources and variables for agent sandboxes."
        actions={
          <Button asChild>
            <Link to={ROUTES.newEnvironment}>New environment</Link>
          </Button>
        }
      />
      <EnvironmentList status={status} environments={choices.map(({ environment }) => environment)} agentsUsing={agentsUsing} onReload={load} />
    </>
  )
}
