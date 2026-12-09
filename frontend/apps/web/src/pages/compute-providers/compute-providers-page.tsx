import { useCallback, useEffect, useState } from 'react'
import {
  createComputeProvider, listAllComputeProviders, type ComputeProvider, type CreateComputeProviderRequest,
} from '@/api/compute-providers'
import { PageHeader } from '@/components/branded'
import { ComputeProviderDialog } from '@/components/compute-providers/compute-provider-dialog'
import { ComputeProviderDrawer } from '@/components/compute-providers/compute-provider-drawer'
import { ComputeProviderList, type ListStatus } from '@/components/compute-providers/compute-provider-list'
import { Button } from '@/components/ui/button'
import { toast } from '@/components/ui/use-toast'

export function ComputeProvidersPage() {
  const [status, setStatus] = useState<ListStatus>('loading')
  const [providers, setProviders] = useState<ComputeProvider[]>([])
  const [creating, setCreating] = useState(false)
  const [openId, setOpenId] = useState<string | null>(null)

  const reload = useCallback(() => {
    setStatus('loading')
    listAllComputeProviders().then(
      (list) => {
        setProviders([...list].reverse())
        setStatus('ready')
      },
      () => setStatus('error'),
    )
  }, [])

  // `OrganisationGate` remounts this page when the organisation changes.
  useEffect(reload, [reload])

  async function create(input: CreateComputeProviderRequest) {
    const provider = await createComputeProvider(input)
    toast({ title: `Created ${provider.name}`, variant: 'success' })
    setCreating(false)
    setOpenId(provider.id)
    reload()
  }

  return (
    <>
      <PageHeader actions={<Button onClick={() => setCreating(true)}>New compute provider</Button>} />
      <ComputeProviderList
        status={status}
        providers={providers}
        onOpen={(provider) => setOpenId(provider.id)}
        onCreate={() => setCreating(true)}
        onReload={reload}
      />
      <ComputeProviderDialog open={creating} onOpenChange={setCreating} onSubmit={create} />
      <ComputeProviderDrawer providerId={openId} onClose={() => setOpenId(null)} />
    </>
  )
}
