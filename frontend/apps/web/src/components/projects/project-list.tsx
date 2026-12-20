import type { Project } from '@/api/projects'
import { absoluteAge, DataListActions, DataListCell, DataListHeader, DataListName, DataListRow, DataListSkeleton, EmptyState, relativeAge, SearchField, type SkeletonBar } from '@/components/branded'
import { Pagination } from '@/components/shared/pagination'
import { Button } from '@/components/ui/button'
import { useFinder } from '@/hooks/use-finder'

export type ProjectListStatus = 'loading' | 'ready' | 'error'

const COLUMNS = 'minmax(0,1fr) 130px auto'
const LABELS = ['Project', 'Created', '']

const SKELETON_SHAPE: SkeletonBar[] = [[{ w: 160, h: 4 }, { w: 220, h: 3 }], { w: 60, h: 3 }, null]

/** The organisation's projects, with their ids for the API and the CLI. */
export function ProjectList({
  status,
  projects,
  currentId,
  onOpen,
  onSettings,
  onCreate,
  onReload,
}: {
  status: ProjectListStatus
  projects: Project[]
  currentId: string | null
  onOpen: (project: Project) => void
  onSettings: (project: Project) => void
  onCreate: () => void
  onReload: () => void
}) {
  const { rows, noMatch, search, pages } = useFinder(projects, ({ name, id }) => `${name} ${id}`)

  if (status === 'error') {
    return <EmptyState title="Projects could not be loaded" action={<Button variant="outline" onClick={onReload}>Try again</Button>} />
  }

  if (status === 'loading') {
    return (
      <div className="flex flex-col">
        <DataListHeader columns={COLUMNS} labels={LABELS} />
        <DataListSkeleton columns={COLUMNS} shape={SKELETON_SHAPE} rows={3} />
      </div>
    )
  }

  if (projects.length === 0) {
    return (
      <EmptyState
        title="No projects yet"
        description="Every agent, session, secret and project file belongs to a project."
        action={<Button variant="outline" onClick={onCreate}>New project</Button>}
      />
    )
  }

  return (
    <div className="flex flex-col">
      <SearchField {...search} placeholder="Find a project" label="Find a project" className="mb-4 max-w-[320px]" />
      {rows.map((project) => (
        <DataListRow key={project.id} columns={COLUMNS}>
          <DataListName name={project.id === currentId ? `${project.name} (current)` : project.name} secondary={project.id} />
          <DataListCell title={absoluteAge(project.createdAt) ?? undefined}>{relativeAge(project.createdAt)}</DataListCell>
          <DataListActions className="opacity-100">
            <Button variant="ghost" size="sm" aria-label={`Settings of ${project.name}`} onClick={() => onSettings(project)}>
              Settings
            </Button>
            <Button variant="outline" size="sm" aria-label={`Open ${project.name}`} onClick={() => onOpen(project)}>
              Open
            </Button>
          </DataListActions>
        </DataListRow>
      ))}
      {noMatch && <p className="py-6 text-body text-fg-muted">No matching projects</p>}
      <Pagination {...pages} />
    </div>
  )
}
