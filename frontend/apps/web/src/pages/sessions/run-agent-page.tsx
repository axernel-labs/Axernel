import { useCallback, useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { listAllAgents, type Agent } from '@/api/agents'
import { listAllComputeProviders, type ComputeProvider } from '@/api/compute-providers'
import { listAllFiles, uploadFile, type PlatformFile } from '@/api/files'
import { DataListSkeleton, EmptyState } from '@/components/branded'
import { RunAgentForm } from '@/components/sessions/run-agent-form'
import { Button } from '@/components/ui/button'
import { ROUTES } from '@/lib/routes'

type Loaded = { status: 'loading' } | { status: 'error' } | { status: 'ready'; agents: Agent[]; files: PlatformFile[]; providers: ComputeProvider[] }

async function load(): Promise<Loaded> {
  const [agents, files, providers] = await Promise.all([
    listAllAgents(),
    listAllFiles('project'),
    // Only organisation admins may list them; without the list the default still runs.
    listAllComputeProviders().catch(() => []),
  ])
  return { status: 'ready', agents, files, providers }
}

/** `/run`: `?agentId=` preselects an agent. */
export function RunAgentPage() {
  const [searchParams] = useSearchParams()
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })

  const reload = useCallback(() => {
    setLoaded({ status: 'loading' })
    load().then(setLoaded, () => setLoaded({ status: 'error' }))
  }, [])
  useEffect(reload, [reload])

  if (loaded.status === 'loading') return <div className="p-8"><DataListSkeleton columns="minmax(0,1fr)" shape={[{ w: 240, h: 4 }]} rows={6} /></div>
  if (loaded.status === 'error') return <EmptyState title="The agents could not be loaded" action={<Button variant="outline" onClick={reload}>Try again</Button>} />

  if (loaded.agents.length === 0) {
    return (
      <EmptyState
        title="No agents to run"
        description="A run needs an agent, so there has to be one first."
        action={
          <Button asChild variant="outline">
            <Link to={ROUTES.newAgent}>New agent</Link>
          </Button>
        }
      />
    )
  }

  return (
    <RunAgentForm
      // The palette and other pages link here with another agent while it is open.
      key={searchParams.get('agentId')}
      agents={loaded.agents}
      files={loaded.files}
      providers={loaded.providers}
      initialAgentId={searchParams.get('agentId') ?? undefined}
      onUploadFile={(file) => uploadFile('project', file)}
    />
  )
}
