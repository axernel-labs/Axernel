import type { Meta, StoryObj } from '@storybook/react-vite'
import { NeedsAttention } from './needs-attention'

const meta = {
  title: 'Features/Overview/NeedsAttention',
  component: NeedsAttention,
  tags: ['ai-generated'],
  decorators: [(Story) => <div className="w-[420px]"><Story /></div>],
  args: {
    sessionsCovered: 25,
    items: [
      { kind: 'input', key: 'input-1', sessionId: 's1', sessionName: 'Release notes for 2.4', questions: 2, at: '2026-12-08T09:00:00Z' },
      { kind: 'failed', key: 'failed-1', sessionId: 's2', sessionName: 'Triage inbox', message: 'The run exceeded its 30 minute limit.', at: '2026-12-08T08:00:00Z' },
    ],
  },
} satisfies Meta<typeof NeedsAttention>

export default meta
type Story = StoryObj<typeof meta>

export const WaitingAndFailed: Story = {}

export const Nothing: Story = { args: { items: [] } }
