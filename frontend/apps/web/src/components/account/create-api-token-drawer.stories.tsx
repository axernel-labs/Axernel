import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, fn, screen, userEvent, waitFor } from 'storybook/test'
import { previewProjects } from '@/preview/handlers/projects'
import { CreateAPITokenDrawer } from './create-api-token-drawer'

const meta = {
  title: 'Features/Account/CreateAPITokenDrawer',
  component: CreateAPITokenDrawer,
  args: {
    open: true,
    organisationName: 'Analytical Engines',
    projects: previewProjects(),
    grants: {
      projectGrants: ['agents:read', 'sessions:create', 'sessions:read', 'runs:create', 'runs:read'],
      organisationGrants: ['projects:read'],
    },
    onOpenChange: fn(),
    onSubmit: fn(),
  },
} satisfies Meta<typeof CreateAPITokenDrawer>

export default meta
type Story = StoryObj<typeof meta>

/** Both lists are named with their counts before any scrolling, and one resource opens to its single actions. */
export const BothScopes: Story = {
  play: async () => {
    await userEvent.click(await screen.findByRole('checkbox', { name: 'All permissions for sessions' }))
    await userEvent.click(screen.getByRole('button', { name: /^Runs/ }))
    await userEvent.click(screen.getByRole('checkbox', { name: 'read' }))
    await expect(screen.getByRole('button', { name: /^Runs/ })).toHaveTextContent('1 of 2')
    await userEvent.click(screen.getByRole('radio', { name: 'Organisation · 0' }))
    await userEvent.click(screen.getByRole('checkbox', { name: 'All permissions for projects' }))
    await expect(screen.getByText('3 project, 1 organisation permissions')).toBeVisible()
    await expect(screen.getByRole('radio', { name: 'Project · 3' })).toBeVisible()
  },
}

/** With many projects the list is searched and scrolls on its own; a search keeps what was already selected. */
export const ManyProjects: Story = {
  args: { projects: Array.from({ length: 20 }, (_, index) => ({ ...previewProjects()[0], id: `project-${index + 1}`, name: `Project ${index + 1}` })) },
  play: async () => {
    await userEvent.click(await screen.findByRole('checkbox', { name: 'Project 1' }))
    await userEvent.type(screen.getByRole('searchbox', { name: 'Find a project' }), '20{Enter}')
    await expect(screen.queryByRole('checkbox', { name: 'Project 1' })).toBeNull()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Project 20' }))
    await expect(screen.getByText('2 of 20 selected')).toBeVisible()
    await expect(screen.queryByText(/To create the token/)).toBeNull()
  },
}

/** The grants scroll inside the drawer while Create token stays in view. */
export const GrantsTallerThanScreen: Story = {
  globals: { viewport: { value: 'mobile1' } },
  play: async () => {
    const lastGrant = (await screen.findAllByRole('checkbox')).at(-1)!
    const create = screen.getByRole('button', { name: 'Create token' })
    await expect(lastGrant.getBoundingClientRect().top).toBeGreaterThan(create.getBoundingClientRect().top)

    const { userEvent: browser } = await import('vitest/browser')
    await browser.wheel(lastGrant.closest('[data-slot="drawer-body"]')!, { delta: { y: 2000 } })
    await waitFor(() => expect(lastGrant.getBoundingClientRect().bottom).toBeLessThanOrEqual(create.getBoundingClientRect().top))
    await expect(create.getBoundingClientRect().bottom).toBeLessThanOrEqual(window.innerHeight)
  },
}
