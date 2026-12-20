import type { Meta, StoryObj } from '@storybook/react-vite'
import { http } from 'msw'
import { expect, userEvent, within } from 'storybook/test'
import { OrganisationRole } from '@/api/contract'
import { resourceHandlers } from '@/preview/handlers'
import { previewProjects } from '@/preview/handlers/projects'
import { previewMemberships } from '@/preview/handlers/users'
import { NOW, pageOf } from '@/preview/respond'
import { ScopeSwitcher } from './scope-switcher'
import { SidebarProvider } from './ui/sidebar'

const EMPTY_ORG_ID = '8c9d0e1f-2a3b-4c4d-9e5f-6a7b8c9d0e17'

/** A second organisation, with no projects, that the account has `role` in. */
function withEmptyOrganisation(role: OrganisationRole) {
  const memberships = [...previewMemberships(), { organisation: { id: EMPTY_ORG_ID, name: 'Difference Engines', createdAt: NOW, updatedAt: NOW }, role }]
  return [
    http.get('/api/v1/users/current/organisations', ({ request }) => pageOf(memberships, request)),
    http.get('/api/v1/organisations/:orgId/projects', ({ params, request }) => pageOf(params.orgId === EMPTY_ORG_ID ? [] : previewProjects(), request)),
    ...resourceHandlers(),
  ]
}

const meta = {
  title: 'Features/ScopeSwitcher',
  component: ScopeSwitcher,
  tags: ['ai-generated'],
  decorators: [
    (Story) => (
      <SidebarProvider>
        <Story />
      </SidebarProvider>
    ),
  ],
} satisfies Meta<typeof ScopeSwitcher>

export default meta
type Story = StoryObj<typeof meta>

async function showEmptyOrganisation(canvas: ReturnType<typeof within>) {
  // The app shows the switcher once the organisation and project have loaded.
  await userEvent.click(await canvas.findByRole('button', { name: /project Default\. Switch$/ }))
  const panel = within(document.body)
  await userEvent.click(await panel.findByRole('button', { name: /Difference Engines/ }))
  return panel
}

/** An admin can open the settings of an organisation that has no projects yet. */
export const EmptyOrganisationAsAdmin: Story = {
  parameters: { msw: { handlers: withEmptyOrganisation(OrganisationRole.ORGANISATION_ROLE_ADMIN) } },
  play: async ({ canvas }) => {
    const panel = await showEmptyOrganisation(canvas)
    await expect(await panel.findByRole('button', { name: 'Settings for Difference Engines' })).toBeVisible()
  },
}

/** A member is told to ask an admin, and gets no settings link. */
export const EmptyOrganisationAsMember: Story = {
  parameters: { msw: { handlers: withEmptyOrganisation(OrganisationRole.ORGANISATION_ROLE_MEMBER) } },
  play: async ({ canvas }) => {
    const panel = await showEmptyOrganisation(canvas)
    await expect(await panel.findByText(/Ask an organisation admin/)).toBeVisible()
    await expect(panel.queryByRole('button', { name: 'Settings for Difference Engines' })).toBeNull()
  },
}
