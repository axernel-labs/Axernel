import { useEffect, useRef, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { getAgent, listAllAgents, type Agent } from '@/api/agents'
import { listAllConfiguredModels, type ConfiguredModel } from '@/api/configured-models'
import { listAllEnvironmentsWithVersions } from '@/api/environments'
import { listAllMCPConnections, type MCPConnection } from '@/api/mcp-connections'
import { isNotFound } from '@/api/refusals'
import { listAllSecrets, type Secret } from '@/api/secrets'
import { listAllSkillBundles, type SkillBundle } from '@/api/skill-bundles'
import { draftFromAgent, newAgentDraft } from '@/calc/agent-draft'
import { pinnedEnvironment, type EnvironmentChoice } from '@/calc/environment-choices'
import { AgentForm } from '@/components/agents/agent-form'
import { DataListSkeleton, EmptyState } from '@/components/branded'
import { agentPath, editAgentPath, ROUTES } from '@/lib/routes'

type Loaded =
  | { status: 'loading' }
  | { status: 'error'; missing: boolean }
  | {
      status: 'ready'
      models: ConfiguredModel[]
      environments: EnvironmentChoice[]
      skillBundles: SkillBundle[]
      connections: MCPConnection[]
      secrets: Secret[]
      agents: Agent[]
      existing?: Agent
    }

async function load(agentId: string | undefined): Promise<Loaded> {
  const [models, environments, skillBundles, connections, secrets, agents, existing] = await Promise.all([
    listAllConfiguredModels(),
    listAllEnvironmentsWithVersions(),
    listAllSkillBundles(),
    listAllMCPConnections(),
    listAllSecrets(),
    agentId ? [] : listAllAgents(),
    agentId ? getAgent(agentId) : undefined,
  ])
  return { status: 'ready', models, environments, skillBundles, connections, secrets, agents, existing }
}

/** `/agents/new` and `/agents/:agentId/edit`: loads what `AgentForm` needs
 *  and says where to go once it is done. The form owns every field and error. */
export function AgentEditorPage() {
  const { agentId } = useParams<{ agentId: string }>()
  const navigate = useNavigate()
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })

  // Trying a new agent creates it, and the form stays open on it under its
  // own address; reading it back would throw away the run being watched.
  const createdHere = useRef<string | undefined>(undefined)

  useEffect(() => {
    if (agentId && agentId === createdHere.current) return
    // Back to it later is a visit like any other: read it.
    createdHere.current = undefined
    setLoaded({ status: 'loading' })
    load(agentId).then(
      setLoaded,
      (error: unknown) => setLoaded({ status: 'error', missing: isNotFound(error) }),
    )
  }, [agentId])

  switch (loaded.status) {
    case 'loading':
      return <DataListSkeleton columns="minmax(0,1fr)" shape={[{ w: 240, h: 4 }]} rows={6} />
    case 'error':
      return <EmptyState title={agentId ? 'The agent could not be loaded' : 'The agent editor could not be loaded'} description={loaded.missing ? 'It may not exist, or you may not have access to it.' : 'The platform did not answer. Try again in a moment.'} />
    case 'ready': {
      const { existing, environments } = loaded
      const pinned = existing && pinnedEnvironment(environments, existing.currentVersion.environmentVersionId)
      return (
        <AgentForm
          agentId={agentId}
          baseVersion={existing?.currentVersion.version}
          initialDraft={existing ? draftFromAgent(existing, pinned?.environment.id ?? '') : newAgentDraft(loaded.models, environments)}
          models={loaded.models}
          environments={environments}
          skillBundles={loaded.skillBundles}
          connections={loaded.connections}
          secrets={loaded.secrets}
          agents={loaded.agents}
          onCreated={(created) => {
            createdHere.current = created.id
            navigate(editAgentPath(created.id), { replace: true })
          }}
          onSaved={(saved) => navigate(agentPath(saved.id))}
          onDiscard={() => navigate(agentId ? agentPath(agentId) : ROUTES.agents)}
        />
      )
    }
  }
}
