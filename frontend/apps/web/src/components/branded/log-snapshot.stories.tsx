import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect } from 'storybook/test'
import { LogSnapshot } from './log-snapshot'

const meta = {
  title: 'Branded/LogSnapshot',
  component: LogSnapshot,
  args: {
    lines: [
      '2026-07-30T11:59:01Z queued',
      '2026-07-30T11:59:02Z preparing sandbox',
      '2026-07-30T11:59:15Z preparation deadline exceeded',
    ],
  },
} satisfies Meta<typeof LogSnapshot>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {}

/** A custom label replaces the default line-count summary. */
export const CustomLabel: Story = {
  args: { label: 'Last live activity' },
}

/** No lines: nothing renders, not an empty box. */
export const Empty: Story = {
  args: { lines: [] },
  play: async ({ canvasElement }) => {
    await expect(canvasElement.querySelector('pre')).toBeNull()
  },
}
