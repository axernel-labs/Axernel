import type { Project } from '@/api/projects'
import { absoluteAge, DataListActions, DataListCell, DataListHeader, DataListName, DataListRow, DataListSkeleton, EmptyState, relativeAge, type SkeletonBar } from '@/components/branded'
import { Button } from '@/components/ui/button'

export type ProjectListStatus = 'loading' | 'ready' | 'error'

const COLUMNS = 'minmax(200px,320px) minmax(0,1fr) 100px 100px 136px'
const LABELS = ['Name', 'Id', 'Created', 'Updated', '']

const SKELETON_SHAPE: SkeletonBar[] = [{ w: 160, h: 4 }, { w: 220, h: 3 }, { w: 60, h: 3 }, { w: 60, h: 3 }, null]

/** The organisation's projects. A row opens its members; the current one says so. */
export function ProjectList({
  status,
  projects,
  currentId,
  onOpen,
  onSelect,
  onRename,
  onCreate,
  onReload,
}: {
  status: ProjectListStatus
  projects: Project[]
  currentId: string | null
  onOpen: (project: Project) => void
  onSelect: (id: string) => void
  onRename: (project: Project) => void
  onCreate: () => void
  onReload: () => void
}) {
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
      <DataListHeader columns={COLUMNS} labels={LABELS} />
      {projects.map((project) => (
        <DataListRow key={project.id} columns={COLUMNS} onActivate={() => onOpen(project)} label={`${project.name} members`}>
          <DataListName name={project.name} secondary={project.id === currentId ? 'Current project' : undefined} mono={false} />
          <DataListCell mono className="text-fg-2" title={project.id}>
            {project.id}
          </DataListCell>
          <DataListCell title={absoluteAge(project.createdAt) ?? undefined}>{relativeAge(project.createdAt)}</DataListCell>
          <DataListCell title={absoluteAge(project.updatedAt) ?? undefined}>{relativeAge(project.updatedAt)}</DataListCell>
          <DataListActions className="opacity-100">
            {project.id !== currentId && (
              <Button variant="ghost" size="sm" onClick={() => onSelect(project.id)}>
                Use
              </Button>
            )}
            <Button variant="ghost" size="sm" onClick={() => onRename(project)}>
              Rename
            </Button>
          </DataListActions>
        </DataListRow>
      ))}
    </div>
  )
}
