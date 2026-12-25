import { useEffect, useState } from 'react'
import { useParams, useSearchParams } from 'react-router-dom'
import { isNotFound } from '@/api/refusals'
import { getEnvironment, getEnvironmentVersion, listAllEnvironmentVersions, type Environment, type EnvironmentVersion } from '@/api/environments'
import { DataListSkeleton, EmptyState } from '@/components/branded'
import { EnvironmentDetail } from '@/components/environments/environment-detail'
import { useProjectAgents } from '@/hooks/use-project-agents'

type Loaded = { status: 'loading' } | { status: 'error'; missing: boolean } | { status: 'ready'; environment: Environment; versions: EnvironmentVersion[] }
type Shown = { status: 'loading' } | { status: 'error' } | { status: 'ready'; version: EnvironmentVersion }

export function EnvironmentDetailPage() {
  const { environmentId } = useParams<{ environmentId: string }>()
  const [searchParams, setSearchParams] = useSearchParams()
  const versionId = searchParams.get('version')
  const agents = useProjectAgents()
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })
  const [older, setOlder] = useState<Shown>({ status: 'loading' })

  useEffect(() => {
    let cancelled = false
    setLoaded({ status: 'loading' })
    Promise.all([getEnvironment(environmentId!), listAllEnvironmentVersions(environmentId!)]).then(
      ([environment, versions]) => {
        if (cancelled) return
        setLoaded({ status: 'ready', environment, versions })
      },
      (error: unknown) => {
        if (!cancelled) setLoaded({ status: 'error', missing: isNotFound(error) })
      },
    )
    return () => {
      cancelled = true
    }
  }, [environmentId])

  useEffect(() => {
    if (!versionId) return
    let cancelled = false
    setOlder({ status: 'loading' })
    getEnvironmentVersion(environmentId!, versionId).then(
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
  }, [environmentId, versionId])

  if (loaded.status === 'loading') return <DataListSkeleton columns="minmax(0,1fr)" shape={[{ w: 240, h: 4 }]} rows={6} />
  if (loaded.status === 'error') return <EmptyState title="The environment could not be loaded" description={loaded.missing ? 'It may not exist, or you may not have access to it.' : 'Try again in a moment.'} />

  const { environment, versions } = loaded
  const agentsUsing = agents && agents.filter((agent) => versions.some(({ id }) => id === agent.currentVersion.environmentVersionId))
  const shown: Shown = versionId && versionId !== environment.currentVersion.id ? older : { status: 'ready', version: environment.currentVersion }
  if (shown.status === 'loading') return <DataListSkeleton columns="minmax(0,1fr)" shape={[{ w: 240, h: 4 }]} rows={6} />
  if (shown.status === 'error') return <EmptyState title="This version could not be loaded" description="It may not belong to this environment." />

  return <EnvironmentDetail environment={environment} shown={shown.version} versions={versions} agentsUsing={agentsUsing} onShowCurrent={() => setSearchParams({})} />
}
