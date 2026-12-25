import { Link, useNavigate } from 'react-router-dom'
import { EnvironmentOwner } from '@/api/contract'
import type { Agent } from '@/api/agents'
import type { Environment } from '@/api/environments'
import { resourcesLabel } from '@/calc/environment-draft'
import {
  absoluteAge,
  DataListActions,
  DataListCell,
  DataListHeader,
  DataListName,
  DataListRow,
  DataListSkeleton,
  EmptyState,
  relativeAge,
  SearchField,
  type SkeletonBar,
} from '@/components/branded'
import { Pagination } from '@/components/shared/pagination'
import { usedByLabel } from '@/components/shared/used-by'
import { Button } from '@/components/ui/button'
import { useFinder } from '@/hooks/use-finder'
import { editEnvironmentPath, environmentPath, ROUTES } from '@/lib/routes'

export type EnvironmentListStatus = 'loading' | 'ready' | 'error'

/** Shared by the header, every row and the skeleton. */
const COLUMNS = 'minmax(0,1.6fr) minmax(0,1fr) 110px 150px 60px'
const LABELS = ['Environment', 'Size', 'Used by', 'Version', '']

const SKELETON_SHAPE: SkeletonBar[] = [
  [
    { w: 120, h: 4 },
    { w: 200, h: 3 },
  ],
  { w: 80, h: 3 },
  { w: 60, h: 3 },
  { w: 100, h: 3 },
  { w: 0, h: 3 },
]

/** Platform environments and the project's own, in the order the platform
 *  lists them. */
export function EnvironmentList({
  status,
  environments,
  agentsUsing,
  onReload,
}: {
  status: EnvironmentListStatus
  environments: Environment[]
  /** The agents that pin any version of an environment, by its id. */
  /** null for an environment while the agents are not read. */
  agentsUsing: Record<string, Agent[] | null>
  onReload: () => void
}) {
  const navigate = useNavigate()
  const { rows, noMatch, search, pages } = useFinder(environments, ({ name, description, currentVersion }) => `${name} ${description} ${currentVersion.spec.image}`)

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
      <SearchField {...search} placeholder="Find an environment" label="Find an environment" className="mb-4 max-w-[320px]" />
      <DataListHeader columns={COLUMNS} labels={LABELS} />
      {rows.map((environment) => {
        const { version, spec } = environment.currentVersion
        const platform = environment.owner === EnvironmentOwner.ENVIRONMENT_OWNER_PLATFORM
        return (
          <DataListRow key={environment.id} columns={COLUMNS} label={environment.name} onActivate={() => navigate(environmentPath(environment.id))}>
            <DataListName name={environment.name} secondary={environment.description || spec.image} mono={false} />
            <DataListCell>{resourcesLabel(spec.resources)}</DataListCell>
            <DataListCell>{usedByLabel(agentsUsing[environment.id])}</DataListCell>
            <DataListCell title={absoluteAge(environment.updatedAt) ?? undefined}>{platform ? `Version ${version}, built in` : `Version ${version}, ${relativeAge(environment.updatedAt)}`}</DataListCell>
            <DataListActions className="opacity-100">
              {!platform && (
                <Button asChild variant="ghost" size="sm">
                  <Link to={editEnvironmentPath(environment.id)} aria-label={`Edit ${environment.name}`}>Edit</Link>
                </Button>
              )}
            </DataListActions>
          </DataListRow>
        )
      })}
      {noMatch && <p className="py-6 text-body text-fg-muted">No matching environments</p>}
      <Pagination {...pages} />
    </div>
  )
}
