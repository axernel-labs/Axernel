import type { Meta, StoryObj } from '@storybook/react-vite'
import { StageTracker, type Stage } from './stage-tracker'

const meta = {
  title: 'Branded/StageTracker',
  component: StageTracker,
  tags: ['ai-generated'],
} satisfies Meta<typeof StageTracker>

export default meta
type Story = StoryObj<typeof meta>

const RUN: Stage[] = [
  { key: 'queued', label: 'Queued', status: 'done' },
  { key: 'preparing', label: 'Preparing sandbox', status: 'done' },
  { key: 'completed', label: 'Completed', status: 'done' },
]

export const AllStages: Story = {
  args: { stages: RUN },
}

export const FailedMidway: Story = {
  args: {
    stages: [
      { key: 'queued', label: 'Queued', status: 'done' },
      { key: 'preparing', label: 'Preparing sandbox', status: 'failed' },
      { key: 'completed', label: 'Completed', status: 'todo' },
    ],
  },
}

// Continuation: no preparation needed because the kept sandbox is reused,
// solid muted "skipped" fill, not a hollow todo ring.
export const BuildSkipped: Story = {
  args: {
    stages: [
      { key: 'preparing', label: 'Preparing sandbox', status: 'skipped' },
      { key: 'working', label: 'Working', status: 'active' },
      { key: 'completed', label: 'Completed', status: 'todo' },
    ],
  },
}

export const PausedOnImplementing: Story = {
  args: {
    stages: [
      { key: 'queued', label: 'Queued', status: 'done' },
      { key: 'preparing', label: 'Preparing sandbox', status: 'done' },
      { key: 'working', label: 'Working', status: 'paused' },
      { key: 'finishing', label: 'Finishing', status: 'todo' },
      { key: 'completed', label: 'Completed', status: 'todo' },
    ],
  },
}
