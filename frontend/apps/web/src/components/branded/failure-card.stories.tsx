import type { Meta, StoryObj } from '@storybook/react-vite'
import { FailureCard } from './failure-card'
import { LogSnapshot } from './log-snapshot'

const meta = {
  title: 'Branded/FailureCard',
  component: FailureCard,
  tags: ['ai-generated'],
  decorators: [
    (Story) => (
      <div className="max-w-[720px]">
        <Story />
      </div>
    ),
  ],
} satisfies Meta<typeof FailureCard>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {
  args: {
    resourceName: 'run-14',
    stage: { label: 'Running', tone: 'warn' },
    reason: 'ToolCallFailed',
    message: 'read_file failed after 3 attempts: file not found in the sandbox.',
    conditions: [
      { type: 'Answer', reason: 'ValidationFailed', message: 'The answer did not satisfy the output schema: missing required field "summary".' },
      { type: 'Checkpoint', reason: 'PublicationFailed', message: 'The checkpoint could not be published; the answer still stands.' },
    ],
    hint: 'The agent raised an error while executing a tool call.',
  },
}

export const WithLogSnapshot: Story = {
  args: {
    resourceName: 'run-9',
    stage: { label: 'Preparing', tone: 'info' },
    reason: 'PreparationTimedOut',
    children: (
      <div className="mt-3">
        <LogSnapshot
          label="Last live activity"
          lines={[
            '2026-07-30T11:59:01Z queued',
            '2026-07-30T11:59:02Z preparing sandbox',
            '2026-07-30T11:59:14Z tool.activity search_repo "release notes" in apps/web/src',
            '2026-07-30T11:59:15Z preparation deadline exceeded',
          ]}
        />
      </div>
    ),
  },
}
