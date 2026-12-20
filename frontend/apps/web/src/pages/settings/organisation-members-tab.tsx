import { useCallback, useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import type { OrganisationRole } from '@/api/contract'
import {
  addOrganisationMember,
  changeOrganisationMemberRole,
  listAllOrganisationMembers,
  removeOrganisationMember,
  type AddOrganisationMemberRequest,
  type OrganisationMember,
} from '@/api/organisations'
import { ORGANISATION_ROLE_HINTS, ORGANISATION_ROLE_LABELS, roleOptions } from '@/calc/member-roles'
import { SectionHeader, useConfirm } from '@/components/branded'
import { AddMemberForm } from '@/components/members/add-member-form'
import { MemberList, type MemberListStatus } from '@/components/members/member-list'
import { Button } from '@/components/ui/button'
import { toast } from '@/components/ui/use-toast'
import { useCurrentAccount } from '@/contexts/current-account-context'
import { useCurrentOrganisation } from '@/contexts/current-organisation-context'
import { ROUTES } from '@/lib/routes'

const ROLES = roleOptions(ORGANISATION_ROLE_LABELS, ORGANISATION_ROLE_HINTS)

/** Who belongs to the current organisation, and as what. */
export function OrganisationMembersTab() {
  const confirm = useConfirm()
  const navigate = useNavigate()
  const { account } = useCurrentAccount()
  const { organisation, reload: reloadOrganisations } = useCurrentOrganisation()
  const [status, setStatus] = useState<MemberListStatus>('loading')
  const [members, setMembers] = useState<OrganisationMember[]>([])
  const [adding, setAdding] = useState(false)

  const reload = useCallback(() => {
    listAllOrganisationMembers().then(
      (list) => {
        setMembers(list)
        setStatus('ready')
      },
      () => setStatus('error'),
    )
  }, [])

  // `OrganisationGate` remounts this page when the organisation changes.
  useEffect(reload, [reload])

  async function add(input: AddOrganisationMemberRequest) {
    const added = await addOrganisationMember(input)
    toast({ title: `${added.name} added as ${ORGANISATION_ROLE_LABELS[added.role]}`, variant: 'success' })
    setAdding(false)
    reload()
  }

  async function changeRole(member: OrganisationMember, role: OrganisationRole) {
    try {
      await changeOrganisationMemberRole(member.userId, { role })
      toast({ title: `${member.name} is now ${ORGANISATION_ROLE_LABELS[role]}`, variant: 'success' })
    } catch (error) {
      toast({ title: (error as Error).message, variant: 'destructive' })
    }
    reload()
  }

  async function remove(member: OrganisationMember) {
    const yourself = member.userId === account?.id
    const removed = await confirm({
      title: yourself ? 'Leave the organisation?' : `Remove ${member.name}?`,
      description: yourself
        ? `You lose access to ${organisation?.name ?? 'this organisation'} and every project in it. Your account stays.`
        : `${member.name} loses access to ${organisation?.name ?? 'this organisation'} and every role in its projects. Their account stays, and they can be added again.`,
      confirmLabel: yourself ? 'Leave' : 'Remove member',
      variant: 'destructive',
      onConfirm: () =>
        removeOrganisationMember(member.userId).then(
          () => null,
          (error: Error) => error.message,
        ),
    })
    if (!removed) return
    if (yourself) {
      // This organisation is gone from the account's list, so the screens move to the next one, or to none.
      toast({ title: `You left ${organisation?.name ?? 'the organisation'}`, variant: 'success' })
      navigate(ROUTES.home)
      reloadOrganisations()
      return
    }
    toast({ title: `${member.name} removed`, variant: 'success' })
    reload()
  }

  return (
    <>
      <SectionHeader title="Members" hint="People are added by email once they have an account." actions={<Button aria-expanded={adding} onClick={() => setAdding(!adding)}>Add member</Button>} />
      {adding && <AddMemberForm roles={ROLES} people={null} personHint="They need an Axernel account first." onSubmit={add} onCancel={() => setAdding(false)} />}
      <MemberList
        status={status}
        members={members}
        currentUserId={account?.id ?? null}
        roles={ROLES}
        emptyAction={<Button variant="outline" onClick={() => setAdding(true)}>Add member</Button>}
        onRoleChange={(member, role) => void changeRole(member as OrganisationMember, role)}
        onRemove={(member) => void remove(member as OrganisationMember)}
        onReload={reload}
      />
    </>
  )
}
