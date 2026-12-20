import type { Agent } from '@/api/agents'
import type { Secret } from '@/api/secrets'
import { absoluteAge, DataListCell, DataListHeader, DataListName, DataListSkeleton, EmptyState, DetailRow, relativeAge, SearchField, type SkeletonBar } from '@/components/branded'
import { ExpandableRow } from '@/components/shared/expandable-row'
import { Pagination } from '@/components/shared/pagination'
import { usedByLabel, UsedByLinks } from '@/components/shared/used-by'
import { Button } from '@/components/ui/button'
import { useFinder } from '@/hooks/use-finder'

export type SecretListStatus = 'loading' | 'ready' | 'error'

const COLUMNS = 'minmax(0,1.2fr) minmax(0,1.4fr) minmax(0,1fr) 110px'
const LABELS = ['Secret', 'Keys', 'Used by', 'Updated']

const SKELETON_SHAPE: SkeletonBar[] = [{ w: 160, h: 4 }, { w: 200, h: 3 }, { w: 60, h: 3 }, { w: 60, h: 3 }]

/** Key names are listed and a value never is: the platform does not return them. */
export function SecretList({
  status,
  secrets,
  agents,
  onOpen,
  onEdit,
  onDelete,
  onCreate,
  onReload,
}: {
  status: SecretListStatus
  secrets: Secret[]
  /** What the list is read against for "Used by". */
  agents: Agent[] | null
  onOpen: (secret: Secret) => void
  onEdit: (secret: Secret) => void
  onDelete: (secret: Secret) => void
  onCreate: () => void
  onReload: () => void
}) {
  const { rows, noMatch, search, pages } = useFinder(secrets, ({ name, description, currentVersion }) => `${name} ${description} ${currentVersion.keys.join(' ')}`)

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
      <SearchField {...search} placeholder="Find a secret" label="Find a secret" className="mb-4 max-w-[320px]" />
      <DataListHeader columns={COLUMNS} labels={LABELS} />
      {rows.map((secret) => {
        const { keys, version } = secret.currentVersion
        const using = agents && agents.filter(({ currentVersion }) => currentVersion.spec.environmentSecrets.some(({ secretId }) => secretId === secret.id))
        return (
          <ExpandableRow
            key={secret.id}
            columns={COLUMNS}
            label={secret.name}
            facts={
              <>
                <DetailRow label="Keys">
                  <span className="font-mono text-meta [overflow-wrap:anywhere]">{keys.join(', ')}</span>
                </DetailRow>
                <DetailRow label="Version">{`${version}`}</DetailRow>
                <DetailRow label="Updated">{absoluteAge(secret.updatedAt)}</DetailRow>
                {using && using.length > 0 && (
                  <DetailRow label="Used by">
                    <UsedByLinks agents={using} />
                  </DetailRow>
                )}
              </>
            }
            actions={
              <>
                <Button variant="ghost" onClick={() => onOpen(secret)}>
                  Versions
                </Button>
                <Button variant="outline" onClick={() => onDelete(secret)}>
                  Delete
                </Button>
                <Button onClick={() => onEdit(secret)}>Edit</Button>
              </>
            }
          >
            <DataListName name={secret.name} secondary={secret.description || undefined} mono={false} />
            <DataListCell mono title={keys.join(', ')}>
              {keys.join(', ')}
            </DataListCell>
            <DataListCell>{usedByLabel(using)}</DataListCell>
            <DataListCell title={absoluteAge(secret.updatedAt) ?? undefined}>{relativeAge(secret.updatedAt)}</DataListCell>
          </ExpandableRow>
        )
      })}
      {noMatch && <p className="py-6 text-body text-fg-muted">No matching secrets</p>}
      <Pagination {...pages} />
    </div>
  )
}
