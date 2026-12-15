import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, waitFor } from 'storybook/test'
import { page } from 'vitest/browser'
import { previewProjects } from '@/preview/handlers/projects'
import { OVERFLOWING_GRANTS } from '@/test-support/overflowing-grants'
import { inViewport, wheel } from '@/test-support/scroll'
import { CreateAPITokenDrawer } from './create-api-token-drawer'

const meta = {
  title: 'Features/Account/CreateAPITokenDrawer',
  component: CreateAPITokenDrawer,
  parameters: { layout: 'fullscreen' },
  args: {
    open: true,
    organisationName: 'Analytical Engines',
    projects: previewProjects(),
    grants: OVERFLOWING_GRANTS,
    onOpenChange: () => {},
    onSubmit: async () => {
      throw new Error('The drawer under test never submits')
    },
  },
} satisfies Meta<typeof CreateAPITokenDrawer>

export default meta
type Story = StoryObj<typeof meta>

/** The grant lists are taller than the body they sit in. */
export const OverflowingGrants: Story = {
  play: async () => {
    const { innerWidth, innerHeight } = window
    await page.viewport(480, 620)

    const last = document.getElementById('organisation-secrets:manage') as HTMLInputElement
    await expect(inViewport(last)).toBe(false)

    // A wheel over the body walks down to the last grant, once the drawer has
    // finished sliding in and sits under the pointer.
    const body = document.querySelector('[data-slot="drawer-body"]') as HTMLElement
    await waitFor(async () =>
      expect(Math.round(body.getBoundingClientRect().right)).toBe(window.innerWidth),
    )
    await wheel(body, 1200)
    await waitFor(async () => expect(inViewport(last)).toBe(true))
    await userEvent.click(last)
    await expect(last).toBeChecked()

    // The footer never scrolls: the button that creates the token stays put.
    await expect(inViewport(document.querySelector('[data-slot="drawer-actions"]') as HTMLElement)).toBe(true)

    await page.viewport(innerWidth, innerHeight)
  },
}
