import { useEffect, useState } from 'react'
import { useLocation, useNavigate, useParams } from 'react-router-dom'
import { EnvironmentOwner } from '@/api/contract'
import { getEnvironment, type Environment } from '@/api/environments'
import { isNotFound } from '@/api/refusals'
import { blankEnvironmentDraft, draftFromEnvironment } from '@/calc/environment-draft'
import { DataListSkeleton, EmptyState } from '@/components/branded'
import { EnvironmentForm } from '@/components/environments/environment-form'
import { useBreadcrumb } from '@/hooks/use-breadcrumb'
import { environmentPath, ROUTES } from '@/lib/routes'

type Loaded = { status: 'loading' } | { status: 'error'; missing: boolean } | { status: 'ready'; existing?: Environment }

/** `/environments/new` and `/environments/:environmentId/edit`. */
export function EnvironmentEditorPage() {
  const { environmentId } = useParams<{ environmentId: string }>()
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const { setCustomLabel } = useBreadcrumb()
  const [loaded, setLoaded] = useState<Loaded>(environmentId ? { status: 'loading' } : { status: 'ready' })

  useEffect(() => {
    if (!environmentId) {
      setCustomLabel(pathname, 'New environment')
      return
    }
    setLoaded({ status: 'loading' })
    getEnvironment(environmentId).then(
      (existing) => {
        setCustomLabel(environmentPath(existing.id), existing.name)
        setLoaded({ status: 'ready', existing })
      },
      (error: unknown) => setLoaded({ status: 'error', missing: isNotFound(error) }),
    )
  }, [environmentId, pathname, setCustomLabel])

  switch (loaded.status) {
    case 'loading':
      return <DataListSkeleton columns="minmax(0,1fr)" shape={[{ w: 240, h: 4 }]} rows={6} />
    case 'error':
      return <EmptyState title="The environment could not be loaded" description={loaded.missing ? 'It may not exist, or you may not have access to it.' : 'The platform did not answer. Try again in a moment.'} />
    case 'ready': {
      const { existing } = loaded
      if (existing?.owner === EnvironmentOwner.ENVIRONMENT_OWNER_PLATFORM) {
        return <EmptyState title="Platform environments cannot be edited" description="Create a project environment to change the image, resources or variables." />
      }
      return (
        <EnvironmentForm
          mode={existing ? 'edit' : 'create'}
          environmentId={environmentId}
          baseVersion={existing?.currentVersion.version}
          initialDraft={existing ? draftFromEnvironment(existing) : blankEnvironmentDraft()}
          onSaved={(saved) => navigate(environmentPath(saved.id))}
          onDiscard={() => navigate(environmentId ? environmentPath(environmentId) : ROUTES.environments)}
        />
      )
    }
  }
}
