import { useCallback, useEffect, useState, type FormEvent } from 'react'
import {
  createComputeProvider, forgetComputeProvider, listRememberedComputeProviders, lookUpComputeProvider, type ComputeProvider,
  type CreateComputeProviderRequest,
} from '@/api/compute-providers'
import { AlertBanner, PageHeader } from '@/components/branded'
import { ComputeProviderDialog } from '@/components/compute-providers/compute-provider-dialog'
import { ComputeProviderDrawer } from '@/components/compute-providers/compute-provider-drawer'
import { ComputeProviderList, type ListStatus } from '@/components/compute-providers/compute-provider-list'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { toast } from '@/components/ui/use-toast'

export function ComputeProvidersPage() {
  const [status, setStatus] = useState<ListStatus>('loading')
  const [providers, setProviders] = useState<ComputeProvider[]>([])
  const [creating, setCreating] = useState(false)
  const [openId, setOpenId] = useState<string | null>(null)
  const [lookupId, setLookupId] = useState('')
  const [lookingUp, setLookingUp] = useState(false)
  const [lookupRefusal, setLookupRefusal] = useState<string | null>(null)

  const reload = useCallback(() => {
    setStatus('loading')
    listRememberedComputeProviders().then(
      (list) => {
        setProviders(list)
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

  async function lookUp(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const id = lookupId.trim()
    if (!id) {
      setLookupRefusal('Paste the id of a compute provider in this organisation to look it up')
      return
    }
    setLookupRefusal(null)
    setLookingUp(true)
    try {
      const provider = await lookUpComputeProvider(id)
      setLookupId('')
      setOpenId(provider.id)
      reload()
    } catch (error) {
      setLookupRefusal((error as Error).message)
    } finally {
      setLookingUp(false)
    }
  }

  function forget(provider: ComputeProvider) {
    forgetComputeProvider(provider.id)
    setOpenId(null)
    toast({ title: `Removed ${provider.name} from this list. The provider itself is unchanged.` })
    reload()
  }

  return (
    <>
      <PageHeader
        actions={<Button onClick={() => setCreating(true)}>New compute provider</Button>}
        toolbar={
          <form className="flex items-center gap-1.5" onSubmit={(event) => void lookUp(event)}>
            <Input
              aria-label="Compute provider id"
              className="w-[300px] font-mono"
              placeholder="9c0d1e2f-3a4b-4c5d-8e7f-8a9b0c1d2e18"
              value={lookupId}
              onChange={(event) => setLookupId(event.target.value)}
            />
            <Button type="submit" variant="outline" loading={lookingUp}>
              Look up by id
            </Button>
          </form>
        }
      />
      {lookupRefusal && (
        <div className="pb-4">
          <AlertBanner>{lookupRefusal}</AlertBanner>
        </div>
      )}
      <ComputeProviderList
        status={status}
        providers={providers}
        onOpen={(provider) => setOpenId(provider.id)}
        onForget={forget}
        onCreate={() => setCreating(true)}
        onReload={reload}
      />
      <ComputeProviderDialog open={creating} onOpenChange={setCreating} onSubmit={create} />
      <ComputeProviderDrawer providerId={openId} onClose={() => setOpenId(null)} onForget={forget} />
    </>
  )
}
