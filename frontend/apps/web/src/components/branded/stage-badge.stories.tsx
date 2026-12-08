import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect } from 'storybook/test'
import { StageBadge, type FailureStage } from './stage-badge'

const meta = {
  title: 'Branded/StageBadge',
  component: StageBadge,
} satisfies Meta<typeof StageBadge>

export default meta
type Story = StoryObj<typeof meta>

const PREPARING: FailureStage = { label: 'Preparing', tone: 'info' }
const RUNNING: FailureStage = { label: 'Running', tone: 'warn' }
const PUBLISHING: FailureStage = { label: 'Publishing', tone: 'danger' }

export const Info: Story = { args: { stage: PREPARING } }
export const Warn: Story = { args: { stage: RUNNING } }
export const Danger: Story = { args: { stage: PUBLISHING } }

export const AllTones: Story = {
  args: { stage: PREPARING },
  render: () => (
    <div className="flex gap-2">
      {[PREPARING, RUNNING, PUBLISHING].map((stage) => (
        <StageBadge key={stage.label} stage={stage} />
      ))}
    </div>
  ),
  play: async ({ canvas }) => {
    await expect(canvas.getByText('Publishing')).toHaveClass('text-danger')
  },
}
