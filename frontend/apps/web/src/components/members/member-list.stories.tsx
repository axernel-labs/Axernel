import type { Meta, StoryObj } from '@storybook/react-vite'
import { fn } from 'storybook/test'
import type { OrganisationRole } from '@/api/contract'
import { ORGANISATION_ROLE_HINTS, ORGANISATION_ROLE_LABELS, roleOptions } from '@/calc/member-roles'
import { Button } from '@/components/ui/button'
import { previewOrganisationMembers } from '@/preview/handlers/organisations'
import { PREVIEW_USER_ID } from '@/preview/respond'
import { MemberList } from './member-list'

const meta = {
  title: 'Features/Members/MemberList',
  component: MemberList<OrganisationRole>,
  tags: ['ai-generated'],
  args: {
    status: 'ready',
    members: previewOrganisationMembers(),
    currentUserId: PREVIEW_USER_ID,
    roles: roleOptions(ORGANISATION_ROLE_LABELS, ORGANISATION_ROLE_HINTS),
    emptyAction: <Button variant="outline">Add member</Button>,
    onRoleChange: fn(),
    onRemove: fn(),
    onReload: fn(),
  },
} satisfies Meta<typeof MemberList<OrganisationRole>>

export default meta
type Story = StoryObj<typeof meta>

/** The signed-in account is marked, and every role changes in place. */
export const OrganisationMembers: Story = {}

export const Loading: Story = { args: { status: 'loading', members: [] } }

export const Empty: Story = { args: { members: [], emptyDescription: 'Organisation admins work in every project without a role here.' } }
