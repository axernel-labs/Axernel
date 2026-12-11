import { useCallback, useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { listAllEnvironments, type Environment } from '@/api/environments'
import { PageHeader } from '@/components/branded'
import { EnvironmentList, type EnvironmentListStatus } from '@/components/environments/environment-list'
import { Button } from '@/components/ui/button'
import { environmentPath, ROUTES } from '@/lib/routes'

export function EnvironmentsListPage() {
  const navigate = useNavigate()
  const [status, setStatus] = useState<EnvironmentListStatus>('loading')
  const [environments, setEnvironments] = useState<Environment[]>([])

  const load = useCallback(() => {
    setStatus('loading')
    listAllEnvironments().then(
      (all) => {
        setEnvironments(all)
        setStatus('ready')
      },
      () => setStatus('error'),
    )
  }, [])

  useEffect(load, [load])

  return (
    <>
      <PageHeader
        actions={
          <Button asChild>
            <Link to={ROUTES.newEnvironment}>New environment</Link>
          </Button>
        }
      />
      <EnvironmentList status={status} environments={environments} onRowClick={(id) => navigate(environmentPath(id))} onReload={load} />
    </>
  )
}
