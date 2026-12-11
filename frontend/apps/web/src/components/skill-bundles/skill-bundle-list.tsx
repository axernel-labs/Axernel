import { absoluteAge, DataListCell, DataListHeader, DataListName, DataListRow, DataListSkeleton, EmptyState, relativeAge, type SkeletonBar } from '@/components/branded'
import { Button } from '@/components/ui/button'
import type { SkillBundle } from '@/api/skill-bundles'
import { SOURCE_LABEL, sourceAddress } from './labels'

export type ListStatus = 'loading' | 'ready' | 'error'

const COLUMNS = 'minmax(200px,320px) 90px 120px minmax(160px,1fr) 100px'
const LABELS = ['Name', 'Version', 'Source', 'From', 'Updated']

const SKELETON_SHAPE: SkeletonBar[] = [[{ w: 140, h: 4 }, { w: 200, h: 3 }], { w: 60, h: 3 }, { w: 80, h: 3 }, { w: 220, h: 3 }, { w: 60, h: 3 }]

export function SkillBundleList({
  status,
  bundles,
  onOpen,
  onCreate,
  onReload,
}: {
  status: ListStatus
  bundles: SkillBundle[]
  onOpen: (bundle: SkillBundle) => void
  onCreate: () => void
  onReload: () => void
}) {
  if (status === 'error') {
    return <EmptyState title="Skill bundles could not be loaded" action={<Button variant="outline" onClick={onReload}>Try again</Button>} />
  }

  if (status === 'loading') {
    return (
      <div className="flex flex-col">
        <DataListHeader columns={COLUMNS} labels={LABELS} />
        <DataListSkeleton columns={COLUMNS} shape={SKELETON_SHAPE} rows={3} />
      </div>
    )
  }

  if (bundles.length === 0) {
    return (
      <EmptyState
        title="No skill bundles yet"
        description="A skill bundle is a versioned set of skills, each a SKILL.md, that agents pin by name and version."
        action={<Button variant="outline" onClick={onCreate}>New skill bundle</Button>}
      />
    )
  }

  return (
    <div className="flex flex-col">
      <DataListHeader columns={COLUMNS} labels={LABELS} />
      {bundles.map((bundle) => {
        const { source, version } = bundle.currentVersion
        return (
          <DataListRow key={bundle.id} columns={COLUMNS} onActivate={() => onOpen(bundle)} label={bundle.name}>
            <DataListName name={bundle.name} secondary={bundle.description || undefined} mono={false} />
            <DataListCell numeric>{`Version ${version}`}</DataListCell>
            <DataListCell>{SOURCE_LABEL[source.type]}</DataListCell>
            <DataListCell mono className="text-fg-2" title={sourceAddress(source)}>{sourceAddress(source)}</DataListCell>
            <DataListCell title={absoluteAge(bundle.updatedAt) ?? undefined}>{relativeAge(bundle.updatedAt)}</DataListCell>
          </DataListRow>
        )
      })}
    </div>
  )
}
