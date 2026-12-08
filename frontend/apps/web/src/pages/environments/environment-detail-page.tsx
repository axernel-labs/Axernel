import { useEffect, useState } from 'react'
import { useLocation, useParams, useSearchParams } from 'react-router-dom'
import { isNotFound } from '@/api/refusals'
import { getEnvironment, getEnvironmentVersion, listAllEnvironmentVersions, type Environment, type EnvironmentVersion } from '@/api/environments'
import { DataListSkeleton, EmptyState } from '@/components/branded'
import { EnvironmentDetail } from '@/components/environments/environment-detail'
import { useBreadcrumb } from '@/hooks/use-breadcrumb'

type Loaded = { status: 'loading' } | { status: 'error'; missing: boolean } | { status: 'ready'; environment: Environment; versions: EnvironmentVersion[] }
type Shown = { status: 'loading' } | { status: 'error' } | { status: 'ready'; version: EnvironmentVersion }

export function EnvironmentDetailPage() {
  const { environmentId } = useParams<{ environmentId: string }>()
  const { pathname } = useLocation()
  const [searchParams, setSearchParams] = useSearchParams()
  const versionId = searchParams.get('version')
  const { setCustomLabel } = useBreadcrumb()
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })
  const [older, setOlder] = useState<Shown>({ status: 'loading' })

  useEffect(() => {
    let cancelled = false
    setLoaded({ status: 'loading' })
    Promise.all([getEnvironment(environmentId!), listAllEnvironmentVersions(environmentId!)]).then(
      ([environment, versions]) => {
        if (cancelled) return
        // The header names the page from the address, which holds only an id.
        setCustomLabel(pathname, environment.name)
        setLoaded({ status: 'ready', environment, versions })
      },
      (error: unknown) => {
        if (!cancelled) setLoaded({ status: 'error', missing: isNotFound(error) })
      },
    )
    return () => {
      cancelled = true
    }
  }, [environmentId, pathname, setCustomLabel])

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
  if (loaded.status === 'error') return <EmptyState title="The environment could not be loaded" description={loaded.missing ? 'It may not exist, or you may not have access to it.' : 'The platform did not answer. Try again in a moment.'} />

  const { environment } = loaded
  const shown: Shown = versionId && versionId !== environment.currentVersion.id ? older : { status: 'ready', version: environment.currentVersion }
  if (shown.status === 'loading') return <DataListSkeleton columns="minmax(0,1fr)" shape={[{ w: 240, h: 4 }]} rows={6} />
  if (shown.status === 'error') return <EmptyState title="This version could not be loaded" description="It may not belong to this environment." />

  return <EnvironmentDetail environment={environment} shown={shown.version} versions={loaded.versions} onShowCurrent={() => setSearchParams({})} />
}
