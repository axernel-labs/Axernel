import { absoluteAge, DataListActions, DataListCell, DataListHeader, DataListName, DataListRow, DataListSkeleton, EmptyState, relativeAge, StatusText, type SkeletonBar } from '@/components/branded'
import { Button } from '@/components/ui/button'
import type { ModelProvider } from '@/api/model-providers'
import { modelProviderCredentials, modelProviderSync, SYNCED } from '@/calc/resource-condition'
import { API_FORMAT_LABEL, isPlatformOwned, ownerLabel } from './labels'

export type ListStatus = 'loading' | 'ready' | 'error'

const COLUMNS = 'minmax(180px,260px) 110px 190px 100px 170px minmax(160px,1fr) 100px 130px'
const LABELS = ['Name', 'Status', 'API key', 'Owner', 'API format', 'Base URL', 'Updated', '']

const SKELETON_SHAPE: SkeletonBar[] = [{ w: 140, h: 4 }, { w: 60, h: 3 }, { w: 120, h: 3 }, { w: 70, h: 3 }, { w: 120, h: 3 }, { w: 180, h: 3 }, { w: 60, h: 3 }, null]

export function ModelProviderList({
  status,
  providers,
  onEdit,
  onRetire,
  onCreate,
  onReload,
}: {
  status: ListStatus
  providers: ModelProvider[]
  onEdit: (provider: ModelProvider) => void
  onRetire: (provider: ModelProvider) => void
  onCreate: () => void
  onReload: () => void
}) {
  if (status === 'error') {
    return <EmptyState title="Model providers could not be loaded" action={<Button variant="outline" onClick={onReload}>Try again</Button>} />
  }

  if (status === 'loading') {
    return (
      <div className="flex flex-col">
        <DataListHeader columns={COLUMNS} labels={LABELS} />
        <DataListSkeleton columns={COLUMNS} shape={SKELETON_SHAPE} rows={3} />
      </div>
    )
  }

  if (providers.length === 0) {
    return (
      <EmptyState
        title="No model providers yet"
        description="A model provider is an endpoint that serves models, reached with this organisation's own API key."
        action={<Button variant="outline" onClick={onCreate}>New model provider</Button>}
      />
    )
  }

  return (
    <div className="flex flex-col">
      <DataListHeader columns={COLUMNS} labels={LABELS} />
      {providers.map((provider) => {
        const sync = modelProviderSync(provider)
        const credentials = modelProviderCredentials(provider)
        return (
          <DataListRow key={provider.id} columns={COLUMNS}>
            <DataListName name={provider.name} />
            <DataListCell title={sync.message}>
              <StatusText domain="modelProvider" state={sync.reason} />
            </DataListCell>
            {sync.reason === SYNCED ? (
              <DataListCell title={credentials.message}>
                <StatusText domain="modelProviderCredentials" state={credentials.reason} />
              </DataListCell>
            ) : (
              <DataListCell>{null}</DataListCell>
            )}
            <DataListCell className="text-fg-2">{ownerLabel(provider)}</DataListCell>
            <DataListCell>{API_FORMAT_LABEL[provider.apiFormat]}</DataListCell>
            <DataListCell mono title={provider.baseUrl}>{provider.baseUrl}</DataListCell>
            <DataListCell title={absoluteAge(provider.updatedAt) ?? undefined}>{relativeAge(provider.updatedAt)}</DataListCell>
            {/* A platform provider is shared and not this organisation's to change, so it offers nothing. */}
            <DataListActions className="opacity-100">
              {!isPlatformOwned(provider) && (
                <>
                  <Button variant="ghost" size="sm" onClick={() => onEdit(provider)}>
                    Edit
                  </Button>
                  <Button variant="ghost" size="sm" onClick={() => onRetire(provider)}>
                    Retire
                  </Button>
                </>
              )}
            </DataListActions>
          </DataListRow>
        )
      })}
    </div>
  )
}
