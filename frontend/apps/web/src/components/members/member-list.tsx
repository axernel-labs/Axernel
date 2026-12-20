import type { ReactNode } from 'react'
import type { RoleOption } from '@/calc/member-roles'
import { absoluteAge, DataListActions, DataListCell, DataListHeader, DataListName, DataListRow, DataListSkeleton, EmptyState, relativeAge, SearchField, type SkeletonBar } from '@/components/branded'
import { Pagination } from '@/components/shared/pagination'
import { Button } from '@/components/ui/button'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useFinder } from '@/hooks/use-finder'

export type MemberListStatus = 'loading' | 'ready' | 'error'

/** What an organisation member and a project member share. */
export type Member<R extends string> = { userId: string; name: string; email: string; role: R; joinedAt: string }

const COLUMNS = 'minmax(200px,360px) 168px minmax(0,1fr) 88px'
const LABELS = ['Member', 'Role', '', '']

const SKELETON_SHAPE: SkeletonBar[] = [[{ w: 140, h: 4 }, { w: 180, h: 3 }], { w: 120, h: 3 }, { w: 60, h: 3 }, null]

/** Members with their role, changed in place, and the way to remove one. */
export function MemberList<R extends string>({
  status,
  members,
  currentUserId,
  roles,
  emptyAction,
  emptyDescription,
  onRoleChange,
  onRemove,
  onReload,
}: {
  status: MemberListStatus
  members: Member<R>[]
  currentUserId: string | null
  roles: RoleOption<R>[]
  emptyAction: ReactNode
  emptyDescription?: string
  onRoleChange: (member: Member<R>, role: R) => void
  onRemove: (member: Member<R>) => void
  onReload: () => void
}) {
  const { rows, noMatch, search, pages } = useFinder(members, ({ name, email }) => `${name} ${email}`)

  if (status === 'error') {
    return <EmptyState title="Members could not be loaded" action={<Button variant="outline" onClick={onReload}>Try again</Button>} />
  }

  if (status === 'loading') {
    return (
      <div className="flex flex-col">
        <DataListHeader columns={COLUMNS} labels={LABELS} />
        <DataListSkeleton columns={COLUMNS} shape={SKELETON_SHAPE} rows={3} />
      </div>
    )
  }

  if (members.length === 0) return <EmptyState title="No members yet" description={emptyDescription} action={emptyAction} />

  return (
    <div className="flex flex-col">
      <SearchField {...search} placeholder="Find someone" label="Find someone" className="mb-4 max-w-[320px]" />
      <DataListHeader columns={COLUMNS} labels={LABELS} />
      {rows.map((member) => (
        <DataListRow key={member.userId} columns={COLUMNS}>
          <DataListName name={member.userId === currentUserId ? `${member.name} (you)` : member.name} secondary={member.email} mono={false} />
          <Select value={member.role} onValueChange={(role) => role !== member.role && onRoleChange(member, role as R)}>
            <SelectTrigger aria-label={`Role of ${member.name}`} className="w-[152px]">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {roles.map((option) => (
                <SelectItem key={option.value} value={option.value}>
                  {option.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <DataListCell title={absoluteAge(member.joinedAt) ?? undefined}>{`Joined ${relativeAge(member.joinedAt)}`}</DataListCell>
          <DataListActions className="opacity-100">
            <Button variant="ghost" size="sm" onClick={() => onRemove(member)}>
              Remove
            </Button>
          </DataListActions>
        </DataListRow>
      ))}
      {noMatch && <p className="py-6 text-body text-fg-muted">No matching members</p>}
      <Pagination {...pages} />
    </div>
  )
}
