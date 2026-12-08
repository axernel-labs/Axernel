import { Link } from 'react-router-dom'
import type { Environment } from '@/api/environments'
import { ENVIRONMENT_OWNER_LABEL, resourcesLabel } from '@/calc/environment-draft'
import {
  absoluteAge,
  DataListCell,
  DataListHeader,
  DataListName,
  DataListRow,
  DataListSkeleton,
  EmptyState,
  relativeAge,
  type SkeletonBar,
} from '@/components/branded'
import { Button } from '@/components/ui/button'
import { ROUTES } from '@/lib/routes'

export type EnvironmentListStatus = 'loading' | 'ready' | 'error'

/** Shared by the header, every row and the skeleton. */
const COLUMNS = 'minmax(200px,300px) 90px minmax(0,1fr) 130px 80px 100px'
const LABELS = ['Name', 'Owner', 'Image', 'Resources', 'Version', 'Updated']

const SKELETON_SHAPE: SkeletonBar[] = [
  [
    { w: 120, h: 4 },
    { w: 200, h: 3 },
  ],
  { w: 50, h: 3 },
  { w: 220, h: 3 },
  { w: 80, h: 3 },
  { w: 24, h: 3 },
  { w: 60, h: 3 },
]

/** Platform environments and the project's own, in the order the platform
 *  lists them. Owner is its own column, so the two read apart at a glance. */
export function EnvironmentList({
  status,
  environments,
  onRowClick,
  onReload,
}: {
  status: EnvironmentListStatus
  environments: Environment[]
  onRowClick: (environmentId: string) => void
  onReload: () => void
}) {
  if (status === 'error') {
    return (
      <EmptyState
        title="Environments could not be loaded"
        action={
          <Button variant="outline" onClick={onReload}>
            Try again
          </Button>
        }
      />
    )
  }

  if (status === 'loading') {
    return (
      <div className="flex flex-col">
        <DataListHeader columns={COLUMNS} labels={LABELS} />
        <DataListSkeleton columns={COLUMNS} shape={SKELETON_SHAPE} rows={3} />
      </div>
    )
  }

  if (environments.length === 0) {
    return (
      <EmptyState
        title="No environments yet"
        description="An environment is the sandbox image, resources and variables an agent runs in."
        action={
          <Button asChild variant="outline">
            <Link to={ROUTES.newEnvironment}>New environment</Link>
          </Button>
        }
      />
    )
  }

  return (
    <div className="flex flex-col">
      <DataListHeader columns={COLUMNS} labels={LABELS} />
      {environments.map((environment) => {
        const { spec, version } = environment.currentVersion
        return (
          <DataListRow key={environment.id} columns={COLUMNS} label={environment.name} onActivate={() => onRowClick(environment.id)}>
            <DataListName name={environment.name} secondary={environment.description || undefined} mono={false} />
            <DataListCell className="text-fg-2">{ENVIRONMENT_OWNER_LABEL[environment.owner]}</DataListCell>
            <DataListCell mono title={spec.image}>
              {spec.image}
            </DataListCell>
            <DataListCell>{resourcesLabel(spec.resources)}</DataListCell>
            <DataListCell numeric>{version}</DataListCell>
            <DataListCell title={absoluteAge(environment.updatedAt) ?? undefined}>{relativeAge(environment.updatedAt)}</DataListCell>
          </DataListRow>
        )
      })}
    </div>
  )
}
