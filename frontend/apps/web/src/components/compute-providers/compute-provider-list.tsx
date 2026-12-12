import { absoluteAge, DataListCell, DataListHeader, DataListName, DataListRow, DataListSkeleton, EmptyState, relativeAge, type SkeletonBar } from '@/components/branded'
import { Button } from '@/components/ui/button'
import type { ComputeProvider } from '@/api/compute-providers'
import { idleLabel, lifetimeLabel, ownerLabel, TYPE_LABEL, whereItRuns } from './labels'

export type ListStatus = 'loading' | 'ready' | 'error'

const COLUMNS = 'minmax(200px,320px) 110px 110px minmax(160px,1fr) 110px 110px 100px'
const LABELS = ['Name', 'Owner', 'Type', 'Runs on', 'Max lifetime', 'Idle timeout', 'Created']

const SKELETON_SHAPE: SkeletonBar[] = [[{ w: 140, h: 4 }, { w: 220, h: 3 }], { w: 70, h: 3 }, { w: 60, h: 3 }, { w: 180, h: 3 }, { w: 50, h: 3 }, { w: 50, h: 3 }, { w: 60, h: 3 }]

export function ComputeProviderList({
  status,
  providers,
  onOpen,
  onCreate,
  onReload,
}: {
  status: ListStatus
  providers: ComputeProvider[]
  onOpen: (provider: ComputeProvider) => void
  onCreate: () => void
  onReload: () => void
}) {
  if (status === 'error') {
    return <EmptyState title="Compute providers could not be loaded" action={<Button variant="outline" onClick={onReload}>Try again</Button>} />
  }

  if (status === 'loading') {
    return (
      <div className="flex flex-col">
        <DataListHeader columns={COLUMNS} labels={LABELS} />
        <DataListSkeleton columns={COLUMNS} shape={SKELETON_SHAPE} rows={2} />
      </div>
    )
  }

  if (providers.length === 0) {
    return (
      <EmptyState
        title="No compute providers here yet"
        action={<Button variant="outline" onClick={onCreate}>New compute provider</Button>}
      />
    )
  }

  return (
    <div className="flex flex-col">
      <DataListHeader columns={COLUMNS} labels={LABELS} />
      {providers.map((provider) => (
        <DataListRow key={provider.id} columns={COLUMNS} onActivate={() => onOpen(provider)} label={provider.name}>
          <DataListName name={provider.name} secondary={provider.id} />
          {/* A platform provider is shared and not this organisation's to change, so it says so here. */}
          <DataListCell className="text-fg-2">{ownerLabel(provider)}</DataListCell>
          <DataListCell>{TYPE_LABEL[provider.type]}</DataListCell>
          <DataListCell mono title={whereItRuns(provider)}>{whereItRuns(provider)}</DataListCell>
          <DataListCell numeric>{lifetimeLabel(provider.maxLifetimeMinutes)}</DataListCell>
          <DataListCell numeric>{idleLabel(provider.idleTimeoutMinutes)}</DataListCell>
          <DataListCell title={absoluteAge(provider.createdAt) ?? undefined}>{relativeAge(provider.createdAt)}</DataListCell>
        </DataListRow>
      ))}
    </div>
  )
}
