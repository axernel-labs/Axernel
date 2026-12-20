import { useCallback, useEffect, useState } from 'react'
import {
  createComputeProvider, listAllComputeProviders, renameComputeProvider, rotateComputeProviderCredentials, type ComputeProvider,
  type CreateComputeProviderRequest,
} from '@/api/compute-providers'
import { SectionHeader } from '@/components/branded'
import { ChangeCredentialsDialog } from '@/components/compute-providers/change-credentials-dialog'
import { ComputeProviderDialog } from '@/components/compute-providers/compute-provider-dialog'
import { ComputeProviderDrawer } from '@/components/compute-providers/compute-provider-drawer'
import { ComputeProviderList, type ListStatus } from '@/components/compute-providers/compute-provider-list'
import { RenameComputeProviderDialog } from '@/components/compute-providers/rename-compute-provider-dialog'
import { Button } from '@/components/ui/button'
import { toast } from '@/components/ui/use-toast'

export function ComputeTab() {
  const [status, setStatus] = useState<ListStatus>('loading')
  const [providers, setProviders] = useState<ComputeProvider[]>([])
  const [creating, setCreating] = useState(false)
  const [openId, setOpenId] = useState<string | null>(null)
  const [renaming, setRenaming] = useState<ComputeProvider | null>(null)
  const [changingCredentials, setChangingCredentials] = useState<ComputeProvider | null>(null)
  const [revision, setRevision] = useState(0)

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

  async function rename(provider: ComputeProvider, name: string) {
    const renamed = await renameComputeProvider(provider.id, name)
    toast({ title: `Renamed to ${renamed.name}`, variant: 'success' })
    setRenaming(null)
    setRevision((current) => current + 1)
    reload()
  }

  async function changeCredentials(provider: ComputeProvider, credentials: Record<string, string>) {
    await rotateComputeProviderCredentials(provider.id, credentials)
    toast({ title: `Changed the credentials of ${provider.name}`, variant: 'success' })
    setChangingCredentials(null)
  }

  return (
    <>
      <SectionHeader title="Compute" hint="Where sandboxes run. A session uses the default unless it names another." actions={<Button onClick={() => setCreating(true)}>New compute provider</Button>} />
      <ComputeProviderList
        status={status}
        providers={providers}
        onOpen={(provider) => setOpenId(provider.id)}
        onCreate={() => setCreating(true)}
        onReload={reload}
      />
      <ComputeProviderDialog open={creating} onOpenChange={setCreating} onSubmit={create} />
      <ComputeProviderDrawer
        providerId={openId}
        revision={revision}
        onClose={() => setOpenId(null)}
        onRename={setRenaming}
        onChangeCredentials={setChangingCredentials}
      />
      <RenameComputeProviderDialog provider={renaming} onOpenChange={(open) => !open && setRenaming(null)} onSubmit={rename} />
      <ChangeCredentialsDialog
        provider={changingCredentials}
        onOpenChange={(open) => !open && setChangingCredentials(null)}
        onSubmit={changeCredentials}
      />
    </>
  )
}
