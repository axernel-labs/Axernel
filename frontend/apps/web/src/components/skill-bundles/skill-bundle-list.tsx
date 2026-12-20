import { absoluteAge, DataListCell, DataListHeader, DataListName, DataListSkeleton, EmptyState, DetailRow, relativeAge, SearchField, type SkeletonBar } from '@/components/branded'
import { ExpandableRow } from '@/components/shared/expandable-row'
import { Pagination } from '@/components/shared/pagination'
import { usedByLabel, UsedByLinks } from '@/components/shared/used-by'
import { Button } from '@/components/ui/button'
import { useFinder } from '@/hooks/use-finder'
import type { Agent } from '@/api/agents'
import type { SkillBundle } from '@/api/skill-bundles'
import { SOURCE_LABEL, sourceAddress } from './labels'

export type ListStatus = 'loading' | 'ready' | 'error'

const COLUMNS = 'minmax(0,1.8fr) minmax(0,1fr) 110px 150px'
const LABELS = ['Skill', 'Source', 'Used by', 'Version']

const SKELETON_SHAPE: SkeletonBar[] = [[{ w: 140, h: 4 }, { w: 200, h: 3 }], { w: 80, h: 3 }, { w: 60, h: 3 }, { w: 80, h: 3 }]

export function SkillBundleList({
  status,
  bundles,
  agents,
  onVersions,
  onNewVersion,
  onCreate,
  onReload,
}: {
  status: ListStatus
  bundles: SkillBundle[]
  /** The current project's, for "Used by": a skill belongs to the organisation. */
  agents: Agent[] | null
  onVersions: (bundle: SkillBundle) => void
  onNewVersion: (bundle: SkillBundle) => void
  onCreate: () => void
  onReload: () => void
}) {
  const { rows, noMatch, search, pages } = useFinder(bundles, ({ name, description }) => `${name} ${description}`)

  if (status === 'error') {
    return <EmptyState title="Skills could not be loaded" action={<Button variant="outline" onClick={onReload}>Try again</Button>} />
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
        title="No skills yet"
        description="A skill is a SKILL.md with any files it needs. Agents pin one by name and version."
        action={<Button variant="outline" onClick={onCreate}>New skill</Button>}
      />
    )
  }

  return (
    <div className="flex flex-col">
      <SearchField {...search} placeholder="Find a skill" label="Find a skill" className="mb-4 max-w-[320px]" />
      <DataListHeader columns={COLUMNS} labels={LABELS} />
      {rows.map((bundle) => {
        const { source, version } = bundle.currentVersion
        const using = agents && agents.filter(({ currentVersion }) => currentVersion.spec.skillBundles.some(({ name }) => name === bundle.name))
        return (
          <ExpandableRow
            key={bundle.id}
            columns={COLUMNS}
            label={bundle.name}
            facts={
              <>
                {!source.inline && (
                  <DetailRow label="From">
                    <span className="font-mono text-meta [overflow-wrap:anywhere]">{sourceAddress(source)}</span>
                  </DetailRow>
                )}
                <DetailRow label="Saved">{absoluteAge(bundle.updatedAt)}</DetailRow>
                {using && using.length > 0 && (
                  <DetailRow label="Used by">
                    <UsedByLinks agents={using} />
                  </DetailRow>
                )}
              </>
            }
            actions={
              <>
                <Button variant="outline" onClick={() => onVersions(bundle)}>
                  Versions
                </Button>
                <Button onClick={() => onNewVersion(bundle)}>New version</Button>
              </>
            }
          >
            <DataListName name={bundle.name} secondary={bundle.description || undefined} mono={false} />
            <DataListCell>{SOURCE_LABEL[source.type]}</DataListCell>
            <DataListCell>{usedByLabel(using)}</DataListCell>
            <DataListCell title={absoluteAge(bundle.updatedAt) ?? undefined}>{`Version ${version}, ${relativeAge(bundle.updatedAt)}`}</DataListCell>
          </ExpandableRow>
        )
      })}
      {noMatch && <p className="py-6 text-body text-fg-muted">No skill matches.</p>}
      <Pagination {...pages} />
    </div>
  )
}
