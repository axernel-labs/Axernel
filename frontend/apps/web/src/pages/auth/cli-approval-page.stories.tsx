import type { Meta, StoryObj } from '@storybook/react-vite'
import { http, HttpResponse } from 'msw'
import { expect, screen, userEvent, waitFor } from 'storybook/test'
import { page } from 'vitest/browser'
import { OVERFLOWING_GRANTS } from '@/test-support/overflowing-grants'
import { inViewport, wheel } from '@/test-support/scroll'
import { baselineHandlers } from '../../../.storybook/msw-handlers'
import { CLIApprovalPage } from './cli-approval-page'

const meta = {
  title: 'Pages/Auth/CLIApprovalPage',
  component: CLIApprovalPage,
  parameters: {
    layout: 'fullscreen',
    msw: {
      handlers: [
        http.get('/api/v1/api-token-grants', () => HttpResponse.json(OVERFLOWING_GRANTS)),
        ...baselineHandlers,
      ],
    },
  },
} satisfies Meta<typeof CLIApprovalPage>

export default meta
type Story = StoryObj<typeof meta>

/** Both grant lists expanded on a screen shorter than they are. */
export const OverflowingGrants: Story = {
  play: async ({ canvas }) => {
    const { innerWidth, innerHeight } = window
    await page.viewport(420, 620)

    await userEvent.click(await canvas.findByLabelText(/^Organisation/))
    await userEvent.click(await screen.findByRole('option', { name: 'Analytical Engines' }))
    await waitFor(async () => expect(document.querySelector('[role="listbox"]')).toBeNull())
    await waitFor(async () => expect(canvas.getByText('Default')).toBeVisible())
    await userEvent.click(canvas.getByRole('button', { name: /Project grants/ }))
    await userEvent.click(canvas.getByRole('button', { name: /Organisation grants/ }))

    const frame = document.querySelector('[data-slot="auth-frame"]') as HTMLElement
    const last = document.getElementById('organisation-secrets:manage') as HTMLInputElement
    await expect(inViewport(last)).toBe(false)

    // A wheel over the card scrolls the frame down to the last grant.
    await wheel(frame, 900)
    await waitFor(async () => expect(inViewport(last)).toBe(true))

    // From the top again, keyboard focus brings the same grant into view.
    frame.scrollTop = 0
    await expect(inViewport(last)).toBe(false)
    last.focus()
    await waitFor(async () => expect(inViewport(last)).toBe(true))

    // And the buttons under both lists, once the frame is scrolled to its end.
    frame.scrollTop = frame.scrollHeight
    await waitFor(async () => expect(inViewport(canvas.getByRole('button', { name: 'Approve' }))).toBe(true))
    await expect(inViewport(canvas.getByRole('button', { name: 'Decline' }))).toBe(true)

    await page.viewport(innerWidth, innerHeight)
  },
}
