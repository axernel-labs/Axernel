import type { Meta, StoryObj } from '@storybook/react-vite'
import { previewSessions, previewSessionUsage } from '@/preview/handlers/sessions'
import { SessionFacts } from './session-facts'

const [session] = previewSessions()

const meta = {
  title: 'Features/Sessions/SessionFacts',
  component: SessionFacts,
  args: {
    session: { ...session, metadata: { userId: 'alice' }, attachments: [{ fileId: 'f1', name: 'changelog.md', mediaType: 'text/markdown', description: 'What shipped' }] },
    agentName: 'Release notes writer',
    pinnedVersion: 2,
    latestVersion: 3,
    modelName: 'deepseek-v4.1-flash',
    environmentName: 'default, version 1',
    computeName: 'Local Docker (docker)',
    usage: previewSessionUsage(),
  },
  decorators: [
    (Story) => (
      <div className="w-[320px]">
        <Story />
      </div>
    ),
  ],
} satisfies Meta<typeof SessionFacts>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {}

/** No run has been measured yet: the totals wait rather than read zero. */
export const StillMeasuring: Story = { args: { usage: { ...previewSessionUsage(), recordedRuns: 0, pendingRuns: 1 } } }
