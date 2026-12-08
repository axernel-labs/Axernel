import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, within } from 'storybook/test'
import { RunEventType } from '@/api/contract'
import { previewRuns } from '@/preview/handlers/runs'
import { RunDetailsDrawer } from './run-details-drawer'

const [run] = previewRuns()

const meta = {
  title: 'Features/Sessions/RunDetailsDrawer',
  component: RunDetailsDrawer,
  args: {
    run,
    number: 1,
    open: true,
    onClose: () => {},
    rawEvents: [
      { runId: run.id, runAttempt: 1, sequence: 1, timestamp: run.createdAt, type: RunEventType.session_ready },
      { runId: run.id, runAttempt: 1, sequence: 2, timestamp: run.createdAt, type: RunEventType.tool_started, toolCallId: 'call-1', toolName: 'write' },
    ],
  },
} satisfies Meta<typeof RunDetailsDrawer>

export default meta
type Story = StoryObj<typeof meta>

export const Events: Story = {}

/** The audit stream is read only once its tab shows. */
export const Audit: Story = {
  play: async () => {
    const drawer = within(document.body)
    await userEvent.click(drawer.getByRole('tab', { name: 'Audit' }))
    await expect(await drawer.findByText('Audit records (2)')).toBeVisible()
  },
}
