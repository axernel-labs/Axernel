import { useEffect, useState } from 'react'
import { getComputeProvider, type ComputeProvider } from '@/api/compute-providers'
import { absoluteAge, AlertBanner, DetailList, DetailRow } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Drawer, DrawerActions, DrawerBody, DrawerContent, DrawerFooter, DrawerHeader } from '@/components/ui/drawer'
import { Skeleton } from '@/components/ui/skeleton'
import { CREDENTIAL_FIELDS, idleLabel, isPlatformOwned, lifetimeLabel, ownerLabel, TYPE_LABEL } from './labels'

type Loaded = { status: 'loading' } | { status: 'ready'; provider: ComputeProvider } | { status: 'error'; message: string }

/** One compute provider, read afresh from the platform by id. `revision`
 *  reloads it after a rename. */
export function ComputeProviderDrawer({
  providerId,
  revision,
  onClose,
  onRename,
  onChangeCredentials,
}: {
  providerId: string | null
  revision: number
  onClose: () => void
  onRename: (provider: ComputeProvider) => void
  onChangeCredentials: (provider: ComputeProvider) => void
}) {
  return (
    <Drawer open={providerId !== null} onOpenChange={(open) => !open && onClose()}>
      <DrawerContent size="form">
        {providerId && (
          <ProviderDetail key={`${providerId}:${revision}`} providerId={providerId} onRename={onRename} onChangeCredentials={onChangeCredentials} />
        )}
      </DrawerContent>
    </Drawer>
  )
}

function ProviderDetail({
  providerId,
  onRename,
  onChangeCredentials,
}: {
  providerId: string
  onRename: (provider: ComputeProvider) => void
  onChangeCredentials: (provider: ComputeProvider) => void
}) {
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })

  useEffect(() => {
    getComputeProvider(providerId).then(
      (provider) => setLoaded({ status: 'ready', provider }),
      (error: Error) => setLoaded({ status: 'error', message: error.message }),
    )
  }, [providerId])

  if (loaded.status !== 'ready') {
    return (
      <>
        <DrawerHeader title="Compute provider" />
        <DrawerBody>
          {loaded.status === 'loading' ? <Skeleton className="h-40 w-full" /> : <AlertBanner tone="danger">{loaded.message}</AlertBanner>}
        </DrawerBody>
      </>
    )
  }

  const { provider } = loaded
  const { docker, modal, opensandbox } = provider.configuration
  const platform = isPlatformOwned(provider)
  return (
    <>
      <DrawerHeader title={provider.name} description={TYPE_LABEL[provider.type]} />
      <DrawerBody>
        {provider.deletionTimestamp && <AlertBanner tone="info">Being deleted since {absoluteAge(provider.deletionTimestamp)}.</AlertBanner>}
        <DetailList>
          <DetailRow label="Id">
            <span className="truncate font-mono text-fg-2">{provider.id}</span>
          </DetailRow>
          <DetailRow label="Type">{TYPE_LABEL[provider.type]}</DetailRow>
          <DetailRow label="Owner">{ownerLabel(provider)}</DetailRow>
          {docker && (
            <>
              <DetailRow label="Docker host">
                <span className="truncate font-mono">{docker.host}</span>
              </DetailRow>
              {docker.network && (
                <DetailRow label="Network">
                  <span className="truncate font-mono">{docker.network}</span>
                </DetailRow>
              )}
              <DetailRow label="Preloads images">{provider.preloadImages ? 'Yes' : 'No'}</DetailRow>
            </>
          )}
          {modal && (
            <>
              <DetailRow label="App name">
                <span className="truncate font-mono">{modal.appName}</span>
              </DetailRow>
              {modal.environment && (
                <DetailRow label="Environment">
                  <span className="truncate font-mono">{modal.environment}</span>
                </DetailRow>
              )}
            </>
          )}
          {opensandbox && (
            <DetailRow label="Base URL">
              <span className="truncate font-mono">{opensandbox.baseUrl}</span>
            </DetailRow>
          )}
          <DetailRow label="Max lifetime">{lifetimeLabel(provider.maxLifetimeMinutes)}</DetailRow>
          <DetailRow label="Idle timeout">{idleLabel(provider.idleTimeoutMinutes)}</DetailRow>
          <DetailRow label="Created">{absoluteAge(provider.createdAt)}</DetailRow>
          <DetailRow label="Updated">{absoluteAge(provider.updatedAt)}</DetailRow>
        </DetailList>
        <p className="text-meta text-fg-muted">Credentials are stored by the platform and never shown.</p>
        {platform && (
          <p className="text-meta text-fg-muted">
            The platform manages this compute provider, so it cannot be renamed and its credentials cannot be changed.
          </p>
        )}
      </DrawerBody>
      {!provider.deletionTimestamp && !platform && (
        <DrawerFooter>
          <DrawerActions>
            {CREDENTIAL_FIELDS[provider.type].length > 0 && (
              <Button variant="outline" onClick={() => onChangeCredentials(provider)}>
                Change credentials
              </Button>
            )}
            <Button variant="outline" onClick={() => onRename(provider)}>
              Rename
            </Button>
          </DrawerActions>
        </DrawerFooter>
      )}
    </>
  )
}
