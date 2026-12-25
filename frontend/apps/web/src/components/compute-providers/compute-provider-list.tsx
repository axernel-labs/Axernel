import { DataListCell, DataListHeader, DataListName, DataListRow, DataListSkeleton, EmptyState, type SkeletonBar } from '@/components/branded'
import { Button } from '@/components/ui/button'
import type { ComputeProvider } from '@/api/compute-providers'
import { idleLabel, lifetimeLabel, OWNER_LABEL, TYPE_LABEL, whereItRuns } from './labels'

export type ListStatus = 'loading' | 'ready' | 'error'

const COLUMNS = 'minmax(0,1.3fr) 100px 80px minmax(0,1fr) 100px 150px'
const LABELS = [
  'Name', 'Owner', 'Type', 'Runs on', 'Max lifetime', 'Keep alive after run',
]

const SKELETON_SHAPE: SkeletonBar[] = [
  [{ w: 140, h: 4 }, { w: 220, h: 3 }],
  { w: 70, h: 3 },
  { w: 60, h: 3 },
  { w: 180, h: 3 },
  { w: 50, h: 3 },
  { w: 50, h: 3 },
]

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
        <DataListRow key={provider.id} columns={COLUMNS} onActivate={() => onOpen(provider)} label={`${provider.name}, ${OWNER_LABEL[provider.owner]}`}>
          <DataListName name={provider.name} secondary={provider.id} />
          <DataListCell className="text-fg-2">
            {OWNER_LABEL[provider.owner]}
          </DataListCell>
          <DataListCell>{TYPE_LABEL[provider.type]}</DataListCell>
          <DataListCell mono title={whereItRuns(provider)}>{whereItRuns(provider)}</DataListCell>
          <DataListCell numeric>{lifetimeLabel(provider.maxLifetimeMinutes)}</DataListCell>
          <DataListCell numeric>{idleLabel(provider.idleTimeoutMinutes)}</DataListCell>
        </DataListRow>
      ))}
    </div>
  )
}
