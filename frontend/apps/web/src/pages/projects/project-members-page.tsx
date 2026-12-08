import { useCallback, useEffect, useRef, useState } from 'react'
import { useParams } from 'react-router-dom'
import type { ProjectRole } from '@/api/contract'
import { listAllOrganisationMembers, type OrganisationMember } from '@/api/organisations'
import { unlessForbidden } from '@/api/refusals'
import {
  addProjectMember,
  changeProjectMemberRole,
  getProject,
  listAllProjectMembers,
  removeProjectMember,
  type AddProjectMemberRequest,
  type Project,
  type ProjectMember,
} from '@/api/projects'
import { PROJECT_ROLE_HINTS, PROJECT_ROLE_LABELS, roleOptions } from '@/calc/member-roles'
import { EmptyState, PageHeader, useConfirm } from '@/components/branded'
import { AddProjectMemberDialog } from '@/components/members/add-project-member-dialog'
import { MemberList } from '@/components/members/member-list'
import { Button } from '@/components/ui/button'
import { toast } from '@/components/ui/use-toast'
import { useCurrentAccount } from '@/contexts/current-account-context'
import { useBreadcrumb } from '@/hooks/use-breadcrumb'
import { projectPath } from '@/lib/routes'

const ROLES = roleOptions(PROJECT_ROLE_LABELS, PROJECT_ROLE_HINTS)

// `organisationMembers` is null when this account may not list the organisation's members, so it has no one to pick.
type Loaded = { status: 'loading' } | { status: 'error' } | { status: 'ready'; project: Project; members: ProjectMember[]; organisationMembers: OrganisationMember[] | null }

/** `/projects/:projectId/members`: who has a role in one project of the
 *  organisation, which need not be the current project. */
export function ProjectMembersPage() {
  const { projectId } = useParams<{ projectId: string }>()
  const confirm = useConfirm()
  const { account } = useCurrentAccount()
  const { setCustomLabel } = useBreadcrumb()
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })
  const [adding, setAdding] = useState(false)

  // Only the newest read may fill the page: moving to another project leaves the old read in flight.
  const latestRead = useRef(0)

  const reload = useCallback(() => {
    const read = ++latestRead.current
    Promise.all([getProject(projectId!), listAllProjectMembers(projectId!), unlessForbidden(listAllOrganisationMembers())]).then(
      ([project, members, organisationMembers]) => {
        if (read === latestRead.current) setLoaded({ status: 'ready', project, members, organisationMembers })
      },
      () => {
        if (read === latestRead.current) setLoaded({ status: 'error' })
      },
    )
  }, [projectId])

  useEffect(reload, [reload])

  const projectName = loaded.status === 'ready' ? loaded.project.name : null
  useEffect(() => {
    if (projectName) setCustomLabel(projectPath(projectId!), projectName)
  }, [projectId, projectName, setCustomLabel])

  if (loaded.status === 'error') {
    return <EmptyState title="This project's members could not be loaded" action={<Button variant="outline" onClick={reload}>Try again</Button>} />
  }

  const project = loaded.status === 'ready' ? loaded.project : null
  const members = loaded.status === 'ready' ? loaded.members : []
  const candidates = loaded.status === 'ready' ? (loaded.organisationMembers ?? []).filter((candidate) => !members.some((member) => member.userId === candidate.userId)) : []
  const canAdd = loaded.status === 'ready' && loaded.organisationMembers !== null

  async function add(input: AddProjectMemberRequest) {
    const added = await addProjectMember(projectId!, input)
    toast({ title: `${added.name} added as ${PROJECT_ROLE_LABELS[added.role]}`, variant: 'success' })
    setAdding(false)
    reload()
  }

  async function changeRole(member: ProjectMember, role: ProjectRole) {
    try {
      await changeProjectMemberRole(projectId!, member.userId, { role })
      toast({ title: `${member.name} is now ${PROJECT_ROLE_LABELS[role]}`, variant: 'success' })
    } catch (error) {
      toast({ title: (error as Error).message, variant: 'destructive' })
    }
    reload()
  }

  async function remove(member: ProjectMember) {
    const removed = await confirm({
      title: `Remove ${member.name} from ${project?.name ?? 'this project'}?`,
      description: `${member.name} loses their role in this project. They stay in the organisation and can be added again.`,
      confirmLabel: 'Remove member',
      variant: 'destructive',
      onConfirm: () =>
        removeProjectMember(projectId!, member.userId).then(
          () => null,
          (error: Error) => error.message,
        ),
    })
    if (removed) {
      toast({ title: `${member.name} removed from the project`, variant: 'success' })
      reload()
    }
  }

  return (
    <>
      <PageHeader actions={canAdd && <Button onClick={() => setAdding(true)}>Add member</Button>} />
      <MemberList
        status={loaded.status}
        members={members}
        currentUserId={account?.id ?? null}
        roles={ROLES}
        emptyAction={canAdd && <Button variant="outline" onClick={() => setAdding(true)}>Add member</Button>}
        emptyDescription="Organisation admins work in every project without a role here. Give other organisation members a role to let them in."
        onRoleChange={(member, role) => void changeRole(member as ProjectMember, role)}
        onRemove={(member) => void remove(member as ProjectMember)}
        onReload={reload}
      />
      <AddProjectMemberDialog open={adding} candidates={candidates} onOpenChange={setAdding} onSubmit={add} />
    </>
  )
}
