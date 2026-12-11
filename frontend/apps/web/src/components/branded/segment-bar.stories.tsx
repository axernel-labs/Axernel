import type { Meta, StoryObj } from '@storybook/react-vite'
import { SegmentBar } from './segment-bar'

const meta = {
  title: 'Branded/SegmentBar',
  component: SegmentBar,
  tags: ['ai-generated'],
  args: {
    segments: [
      { key: 'completed', label: 'Completed', value: 42, tone: 'success' },
      { key: 'failed', label: 'Could not complete', value: 5, tone: 'danger' },
      { key: 'timed-out', label: 'Time limit reached', value: 2, tone: 'warn' },
      { key: 'active', label: 'Still going', value: 1, tone: 'info' },
    ],
  },
  decorators: [(Story) => <div className="w-[420px]">{Story()}</div>],
} satisfies Meta<typeof SegmentBar>

export default meta
type Story = StoryObj<typeof meta>

export const Populated: Story = {}

/** Nothing to split: the track stays an empty well and the legend reads zeros. */
export const Empty: Story = {
  args: { segments: [{ key: 'completed', label: 'Completed', value: 0, tone: 'success' }] },
}
