import { absoluteAge, DataListActions, DataListCell, DataListHeader, DataListName, DataListRow, DataListSkeleton, EmptyState, relativeAge, type SkeletonBar } from '@/components/branded'
import { Button } from '@/components/ui/button'
import type { ConfiguredModel } from '@/api/configured-models'
import type { ModelProvider } from '@/api/model-providers'
import { priceInOut } from '@/calc/pricing-draft'
import { isPlatformOwned, ownerLabel } from './labels'
import type { ListStatus } from './model-provider-list'

const COLUMNS = 'minmax(200px,320px) 100px minmax(120px,1fr) 130px 130px 100px 180px'
const LABELS = ['Name', 'Owner', 'Model provider', 'Context window', 'Price in / out', 'Updated', '']

const SKELETON_SHAPE: SkeletonBar[] = [[{ w: 140, h: 4 }, { w: 180, h: 3 }], { w: 70, h: 3 }, { w: 110, h: 3 }, { w: 80, h: 3 }, { w: 90, h: 3 }, { w: 60, h: 3 }, null]

export function ConfiguredModelList({
  status,
  models,
  providers,
  onSetPricing,
  onRetire,
  onCreate,
  onReload,
}: {
  status: ListStatus
  models: ConfiguredModel[]
  /** Names the provider of each model. */
  providers: ModelProvider[]
  onSetPricing: (model: ConfiguredModel) => void
  onRetire: (model: ConfiguredModel) => void
  /** Absent when this account may not create one. */
  onCreate?: () => void
  onReload: () => void
}) {
  if (status === 'error') {
    return <EmptyState title="Configured models could not be loaded" action={<Button variant="outline" onClick={onReload}>Try again</Button>} />
  }

  if (status === 'loading') {
    return (
      <div className="flex flex-col">
        <DataListHeader columns={COLUMNS} labels={LABELS} />
        <DataListSkeleton columns={COLUMNS} shape={SKELETON_SHAPE} rows={3} />
      </div>
    )
  }

  if (models.length === 0) {
    return (
      <EmptyState
        title="No configured models yet"
        description="A configured model is one model on a provider, with its limits and prices. Agents run on one."
        action={onCreate && <Button variant="outline" onClick={onCreate}>New configured model</Button>}
      />
    )
  }

  const providerName = new Map(providers.map((provider) => [provider.id, provider.name]))

  return (
    <div className="flex flex-col">
      <DataListHeader columns={COLUMNS} labels={LABELS} />
      {models.map((model) => (
        <DataListRow key={model.id} columns={COLUMNS}>
          <DataListName name={model.name} secondary={model.modelId} />
          <DataListCell className="text-fg-2">{ownerLabel(model)}</DataListCell>
          <DataListCell>{providerName.get(model.providerId) ?? <span className="font-mono text-fg-muted">{model.providerId}</span>}</DataListCell>
          <DataListCell numeric>{`${model.spec.contextWindowLimit.toLocaleString('en-US')} tokens`}</DataListCell>
          <DataListCell numeric title="US dollars per million tokens">{priceInOut(model.spec.pricing)}</DataListCell>
          <DataListCell title={absoluteAge(model.updatedAt) ?? undefined}>{relativeAge(model.updatedAt)}</DataListCell>
          {/* A platform model is shared and not this organisation's to change, so it offers nothing. */}
          <DataListActions className="opacity-100">
            {!isPlatformOwned(model) && (
              <>
                <Button variant="ghost" size="sm" onClick={() => onSetPricing(model)}>
                  Set pricing
                </Button>
                <Button variant="ghost" size="sm" onClick={() => onRetire(model)}>
                  Retire
                </Button>
              </>
            )}
          </DataListActions>
        </DataListRow>
      ))}
    </div>
  )
}
