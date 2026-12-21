import { useEffect, useState } from 'react'
import { useParams, useSearchParams } from 'react-router-dom'
import { getAgent, getAgentVersion, listAllAgentVersions, type Agent, type AgentVersion } from '@/api/agents'
import { listAllConfiguredModels, type ConfiguredModel } from '@/api/configured-models'
import { listAllEnvironmentsWithVersions } from '@/api/environments'
import { isNotFound } from '@/api/refusals'
import { listAllSecrets, type Secret } from '@/api/secrets'
import { pinnedEnvironment, type EnvironmentChoice } from '@/calc/environment-choices'
import { AgentDetail } from '@/components/agents/agent-detail'
import { DataListSkeleton, EmptyState } from '@/components/branded'

type Loaded =
  | { status: 'loading' }
  | { status: 'error'; missing: boolean }
  | { status: 'ready'; agent: Agent; versions: AgentVersion[]; models: ConfiguredModel[]; environments: EnvironmentChoice[]; secrets: Secret[] }

type Shown = { status: 'loading' } | { status: 'error' } | { status: 'ready'; version: AgentVersion }

async function load(agentId: string): Promise<Loaded> {
  const [agent, versions, models, environments, secrets] = await Promise.all([
    getAgent(agentId),
    listAllAgentVersions(agentId),
    listAllConfiguredModels(),
    listAllEnvironmentsWithVersions(),
    listAllSecrets(),
  ])
  return { status: 'ready', agent, versions, models, environments, secrets }
}

export function AgentDetailPage() {
  const { agentId } = useParams<{ agentId: string }>()
  const [searchParams] = useSearchParams()
  const versionId = searchParams.get('version')
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })
  const [older, setOlder] = useState<Shown>({ status: 'loading' })

  useEffect(() => {
    let cancelled = false
    setLoaded({ status: 'loading' })
    load(agentId!).then(
      (result) => {
        if (cancelled) return
        setLoaded(result)
      },
      (error: unknown) => {
        if (!cancelled) setLoaded({ status: 'error', missing: isNotFound(error) })
      },
    )
    return () => {
      cancelled = true
    }
  }, [agentId])

  useEffect(() => {
    if (!versionId) return
    let cancelled = false
    setOlder({ status: 'loading' })
    getAgentVersion(agentId!, versionId).then(
      (version) => {
        if (!cancelled) setOlder({ status: 'ready', version })
      },
      () => {
        if (!cancelled) setOlder({ status: 'error' })
      },
    )
    return () => {
      cancelled = true
    }
  }, [agentId, versionId])

  if (loaded.status === 'loading') return <DataListSkeleton columns="minmax(0,1fr)" shape={[{ w: 240, h: 4 }]} rows={6} />
  if (loaded.status === 'error') return <EmptyState title="The agent could not be loaded" description={loaded.missing ? 'It may not exist, or you may not have access to it.' : 'Try again in a moment.'} />

  const { agent } = loaded
  const shown: Shown = versionId && versionId !== agent.currentVersion.id ? older : { status: 'ready', version: agent.currentVersion }
  if (shown.status === 'loading') return <DataListSkeleton columns="minmax(0,1fr)" shape={[{ w: 240, h: 4 }]} rows={6} />
  if (shown.status === 'error') return <EmptyState title="This version could not be loaded" description="It may not belong to this agent." />

  const model = loaded.models.find((item) => item.id === shown.version.configuredModelId)
  return (
    <AgentDetail
      agent={agent}
      shown={shown.version}
      versions={loaded.versions}
      modelName={model?.name}
      defaultMaxOutputTokens={model?.spec.defaultMaxOutputTokens}
      environment={pinnedEnvironment(loaded.environments, shown.version.environmentVersionId)}
      secretNames={Object.fromEntries(loaded.secrets.map((secret) => [secret.id, secret.name]))}
    />
  )
}
