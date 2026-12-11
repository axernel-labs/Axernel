import { useEffect, useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { listAllAgents, type Agent } from '@/api/agents'
import { listAllComputeProviders, type ComputeProvider } from '@/api/compute-providers'
import { listAllFiles, uploadFile, type PlatformFile } from '@/api/files'
import { createRun, type CreateRunRequest } from '@/api/runs'
import { createSession, isInCurrentProject, type CreateSessionRequest } from '@/api/sessions'
import { DataListSkeleton, EmptyState } from '@/components/branded'
import { NewSessionForm } from '@/components/sessions/new-session-form'
import { Button } from '@/components/ui/button'
import { toast } from '@/components/ui/use-toast'
import { useBreadcrumb } from '@/hooks/use-breadcrumb'
import { useIdempotentSend } from '@/hooks/use-idempotent-send'
import { ROUTES, sessionPath } from '@/lib/routes'

type Loaded = { status: 'loading' } | { status: 'error' } | { status: 'ready'; agents: Agent[]; files: PlatformFile[]; providers: ComputeProvider[] }

async function load(): Promise<Loaded> {
  const [agents, files, providers] = await Promise.all([
    listAllAgents(),
    listAllFiles('project'),
    listAllComputeProviders().catch(() => []),
  ])
  return { status: 'ready', agents, files, providers }
}

/** `/sessions/new`: `?agentId=` preselects an agent. Creates the session,
 *  then its first run, and opens the session. */
export function NewSessionPage() {
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const { setCustomLabel, registerJourney } = useBreadcrumb()
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })
  const sendFirstRun = useIdempotentSend((request: { projectId: string; sessionId: string; input: CreateRunRequest['input'] }, idempotencyKey: string) =>
    createRun({ projectId: request.projectId, sessionId: request.sessionId }, { input: request.input }, idempotencyKey),
  )

  // Launched from Sessions or from an agent: the header shows "New session"
  // with a back arrow, not the route's trail.
  useEffect(() => {
    setCustomLabel(ROUTES.newSession, 'New session')
    return registerJourney(ROUTES.sessions)
  }, [setCustomLabel, registerJourney])

  useEffect(() => {
    load().then(setLoaded, () => setLoaded({ status: 'error' }))
  }, [])

  if (loaded.status === 'loading') return <DataListSkeleton columns="minmax(0,1fr)" shape={[{ w: 240, h: 4 }]} rows={6} />
  if (loaded.status === 'error') return <EmptyState title="The agents could not be loaded" action={<Button variant="outline" onClick={() => window.location.reload()}>Try again</Button>} />

  if (loaded.agents.length === 0) {
    return (
      <EmptyState
        title="No agents to start a session with"
        description="A session runs one agent, so there has to be an agent first."
        action={
          <Button asChild variant="outline">
            <Link to={ROUTES.newAgent}>New agent</Link>
          </Button>
        }
      />
    )
  }

  // A refused session stays on the form with its reason. A refused first run
  // does not: the session exists by then, so it opens, idle, where the next
  // input can be sent.
  async function start(request: CreateSessionRequest, input: CreateRunRequest['input']) {
    const session = await createSession(request)
    try {
      await sendFirstRun({ projectId: session.projectId, sessionId: session.id, input })
    } catch (error) {
      toast({ title: 'The session was created, but its first run was refused', description: (error as Error).message, variant: 'destructive' })
    }
    if (isInCurrentProject(session)) navigate(sessionPath(session.id))
    else toast({ title: 'The session was started in the project you switched away from' })
  }

  return (
    <NewSessionForm
      agents={loaded.agents}
      files={loaded.files}
      providers={loaded.providers}
      initialAgentId={searchParams.get('agentId') ?? undefined}
      onUploadFile={(file) => uploadFile('project', file)}
      start={start}
    />
  )
}
