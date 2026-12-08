import type { Secret } from '@/api/secrets'
import { absoluteAge, DataListActions, DataListCell, DataListHeader, DataListName, DataListRow, DataListSkeleton, EmptyState, relativeAge, type SkeletonBar } from '@/components/branded'
import { Button } from '@/components/ui/button'

export type SecretListStatus = 'loading' | 'ready' | 'error'

const COLUMNS = 'minmax(180px,280px) minmax(0,1fr) 72px 100px 132px'
const LABELS = ['Name', 'Keys', 'Version', 'Updated', '']

const SKELETON_SHAPE: SkeletonBar[] = [{ w: 160, h: 4 }, { w: 200, h: 3 }, { w: 24, h: 3 }, { w: 60, h: 3 }, null]

/** Key names are listed and a value never is: the platform does not return them. */
export function SecretList({
  status,
  secrets,
  onOpen,
  onEdit,
  onDelete,
  onCreate,
  onReload,
}: {
  status: SecretListStatus
  secrets: Secret[]
  onOpen: (secret: Secret) => void
  onEdit: (secret: Secret) => void
  onDelete: (secret: Secret) => void
  onCreate: () => void
  onReload: () => void
}) {
  if (status === 'error') {
    return <EmptyState title="Secrets could not be loaded" action={<Button variant="outline" onClick={onReload}>Try again</Button>} />
  }

  if (status === 'loading') {
    return (
      <div className="flex flex-col">
        <DataListHeader columns={COLUMNS} labels={LABELS} />
        <DataListSkeleton columns={COLUMNS} shape={SKELETON_SHAPE} rows={3} />
      </div>
    )
  }

  if (secrets.length === 0) {
    return (
      <EmptyState
        title="No secrets yet"
        description="A secret holds the values an agent's tools need, such as an API token. Values are written once and never shown again."
        action={<Button variant="outline" onClick={onCreate}>New secret</Button>}
      />
    )
  }

  return (
    <div className="flex flex-col">
      <DataListHeader columns={COLUMNS} labels={LABELS} />
      {secrets.map((secret) => {
        const keys = secret.currentVersion.keys.join(', ')
        return (
          <DataListRow key={secret.id} columns={COLUMNS} onActivate={() => onOpen(secret)} label={`${secret.name} versions`}>
            <DataListName name={secret.name} secondary={secret.description || undefined} mono={false} />
            <DataListCell mono title={keys}>{keys}</DataListCell>
            <DataListCell numeric>{secret.currentVersion.version}</DataListCell>
            <DataListCell title={absoluteAge(secret.updatedAt) ?? undefined}>{relativeAge(secret.updatedAt)}</DataListCell>
            <DataListActions className="opacity-100">
              <Button variant="ghost" size="sm" onClick={() => onEdit(secret)}>
                Edit
              </Button>
              <Button variant="ghost" size="sm" onClick={() => onDelete(secret)}>
                Delete
              </Button>
            </DataListActions>
          </DataListRow>
        )
      })}
    </div>
  )
}
