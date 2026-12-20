import { useCallback, useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { OrganisationRole, type ProjectRole } from '@/api/contract'
import { listAllOrganisationMembers, type OrganisationMember } from '@/api/organisations'
import {
  addProjectMember,
  changeProjectMemberRole,
  listAllProjectMembers,
  removeProjectMember,
  type AddProjectMemberRequest,
  type ProjectMember,
} from '@/api/projects'
import { unlessForbidden } from '@/api/refusals'
import { listInWords } from '@/calc/list-in-words'
import { PROJECT_ROLE_HINTS, PROJECT_ROLE_LABELS, roleOptions } from '@/calc/member-roles'
import { EmptyState, SectionHeader, useConfirm } from '@/components/branded'
import { AddMemberForm } from '@/components/members/add-member-form'
import { MemberList } from '@/components/members/member-list'
import { ProjectRoles } from '@/components/members/project-roles'
import { Button } from '@/components/ui/button'
import { toast } from '@/components/ui/use-toast'
import { useCurrentAccount } from '@/contexts/current-account-context'
import { useCurrentOrganisation } from '@/contexts/current-organisation-context'
import { useCurrentProject } from '@/contexts/current-project-context'
import { organisationSettingsPath } from '@/lib/routes'

const ROLES = roleOptions(PROJECT_ROLE_LABELS, PROJECT_ROLE_HINTS)

type Loaded = { status: 'loading' } | { status: 'error' } | { status: 'ready'; members: ProjectMember[] }

/** Who has a role in the current project. */
export function ProjectMembersTab() {
  const project = useCurrentProject().project!
  const projectId = project.id
  const confirm = useConfirm()
  const { account } = useCurrentAccount()
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })
  const [adding, setAdding] = useState(false)
  const organisation = useCurrentOrganisation().organisation!
  // Null for anyone but an organisation admin, who then adds people by email.
  const [people, setPeople] = useState<OrganisationMember[] | null>(null)

  // Only the newest read may fill the page: moving to another project leaves the old read in flight.
  const latestRead = useRef(0)

  const reload = useCallback(() => {
    const read = ++latestRead.current
    listAllProjectMembers(projectId).then(
      (members) => {
        if (read === latestRead.current) setLoaded({ status: 'ready', members })
      },
      () => {
        if (read === latestRead.current) setLoaded({ status: 'error' })
      },
    )
  }, [projectId])

  useEffect(reload, [reload])

  useEffect(() => {
    // Without the list the form takes an email, so a failed read costs only the picker.
    unlessForbidden(listAllOrganisationMembers()).then(setPeople, () => {})
  }, [])

  if (loaded.status === 'error') {
    return <EmptyState title="This project's members could not be loaded" action={<Button variant="outline" onClick={reload}>Try again</Button>} />
  }

  const members = loaded.status === 'ready' ? loaded.members : []
  const canAdd = loaded.status === 'ready'
  const admins = (people ?? []).filter(({ role }) => role === OrganisationRole.ORGANISATION_ROLE_ADMIN).map(({ name }) => name)
  const outside = people && people.filter(({ userId, role }) => role !== OrganisationRole.ORGANISATION_ROLE_ADMIN && !members.some((member) => member.userId === userId))

  async function add(input: AddProjectMemberRequest) {
    const added = await addProjectMember(projectId, input)
    toast({ title: `${added.name} added as ${PROJECT_ROLE_LABELS[added.role]}`, variant: 'success' })
    setAdding(false)
    reload()
  }

  async function changeRole(member: ProjectMember, role: ProjectRole) {
    try {
      await changeProjectMemberRole(projectId, member.userId, { role })
      toast({ title: `${member.name} is now ${PROJECT_ROLE_LABELS[role]}`, variant: 'success' })
    } catch (error) {
      toast({ title: (error as Error).message, variant: 'destructive' })
    }
    reload()
  }

  async function remove(member: ProjectMember) {
    const removed = await confirm({
      title: `Remove ${member.name} from ${project.name}?`,
      description: `${member.name} loses their role in this project. They stay in the organisation and can be added again.`,
      confirmLabel: 'Remove member',
      variant: 'destructive',
      onConfirm: () =>
        removeProjectMember(projectId, member.userId).then(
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
      <SectionHeader title="Members" hint="Who can work in this project, and what they may do." actions={canAdd && <Button aria-expanded={adding} onClick={() => setAdding(!adding)}>Add member</Button>} />
      {adding && <AddMemberForm roles={ROLES} people={outside} personHint={`Anyone already in ${organisation.name}.`} onSubmit={add} onCancel={() => setAdding(false)} />}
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
      <p className="mb-10 mt-5 text-body text-fg-muted">
        {admins.length > 0 ? `${listInWords(admins)} can work here too, as organisation ${admins.length === 1 ? 'admin' : 'admins'}. ` : 'Organisation admins can work here too. '}
        <Link to={organisationSettingsPath('members')} className="text-foreground underline underline-offset-4">
          Organisation members
        </Link>
      </p>
      <ProjectRoles />
    </>
  )
}
