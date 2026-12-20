import type { APIToken } from '@/api/users'
import { expiryLabel, TOKEN_STATE, tokenState, type TokenState } from '@/calc/api-token-draft'
import { countOf } from '@/calc/count-of'
import { absoluteAge, DataListActions, DataListCell, DataListHeader, DataListName, DataListRow, DataListSkeleton, EmptyState, relativeAge, type SkeletonBar } from '@/components/branded'
import { Button } from '@/components/ui/button'

export type APITokenListStatus = 'loading' | 'ready' | 'error'

const COLUMNS = 'minmax(180px,280px) 80px minmax(0,1fr) 96px 96px 80px'
const LABELS = ['Name', 'State', 'Scope', 'Created', 'Expires', '']

const STATE_TONE: Record<TokenState, string> = { active: 'text-success', expired: 'text-fg-muted', revoked: 'text-danger' }

const SKELETON_SHAPE: SkeletonBar[] = [[{ w: 120, h: 4 }, { w: 80, h: 3 }], { w: 48, h: 3 }, { w: 200, h: 3 }, { w: 60, h: 3 }, { w: 60, h: 3 }, null]

function scope(token: APIToken, projectNames: Map<string, string>): string {
  const projects = token.projectIds.map((id) => projectNames.get(id) ?? id)
  const parts = [
    token.projectGrants.length > 0 && `${countOf(token.projectGrants.length, 'project grant')} on ${projects.length === 1 ? projects[0] : countOf(projects.length, 'project')}`,
    token.organisationGrants.length > 0 && countOf(token.organisationGrants.length, 'organisation grant'),
  ].filter(Boolean)
  return parts.length ? parts.join(' · ') : 'No grants'
}

/** The account's API tokens in the current organisation, newest first, revoked and expired ones included. */
export function APITokenList({
  status,
  tokens,
  projectNames,
  now,
  onRevoke,
  onCreate,
  onReload,
}: {
  status: APITokenListStatus
  tokens: APIToken[]
  projectNames: Map<string, string>
  now: Date
  onRevoke: (token: APIToken) => void
  onCreate: () => void
  onReload: () => void
}) {
  if (status === 'error') {
    return <EmptyState title="API tokens could not be loaded" action={<Button variant="outline" onClick={onReload}>Try again</Button>} />
  }

  if (status === 'loading') {
    return (
      <div className="flex flex-col">
        <DataListHeader columns={COLUMNS} labels={LABELS} />
        <DataListSkeleton columns={COLUMNS} shape={SKELETON_SHAPE} rows={2} />
      </div>
    )
  }

  if (tokens.length === 0) {
    return (
      <EmptyState
        title="No API tokens yet"
        description="A token lets a script call the platform as you, limited to the projects and grants you choose."
        action={<Button variant="outline" onClick={onCreate}>New API token</Button>}
      />
    )
  }

  return (
    <div className="flex flex-col">
      <DataListHeader columns={COLUMNS} labels={LABELS} />
      {tokens.map((token) => {
        const state = tokenState(token, now)
        const grants = [...token.projectGrants, ...token.organisationGrants].join(', ')
        return (
          <DataListRow key={token.id} columns={COLUMNS}>
            <DataListName name={token.name} secondary={`${token.displayPrefix}…`} />
            <DataListCell className={STATE_TONE[state]}>{TOKEN_STATE[state]}</DataListCell>
            <DataListCell title={grants}>{scope(token, projectNames)}</DataListCell>
            <DataListCell title={absoluteAge(token.createdAt) ?? undefined}>{relativeAge(token.createdAt)}</DataListCell>
            <DataListCell title={token.expiresAt ? (absoluteAge(token.expiresAt) ?? undefined) : undefined}>
              {state === 'revoked' ? '-' : expiryLabel(token.expiresAt)}
            </DataListCell>
            <DataListActions className="opacity-100">
              {state !== 'revoked' && (
                <Button variant="ghost" size="sm" onClick={() => onRevoke(token)}>
                  Revoke
                </Button>
              )}
            </DataListActions>
          </DataListRow>
        )
      })}
    </div>
  )
}
