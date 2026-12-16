import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, fn, screen, waitFor } from 'storybook/test'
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
