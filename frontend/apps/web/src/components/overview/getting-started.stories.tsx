import type { Meta, StoryObj } from '@storybook/react-vite'
import { gettingStartedSteps } from '@/calc/getting-started'
import { GettingStarted } from './getting-started'

const meta = {
  title: 'Features/Overview/GettingStarted',
  component: GettingStarted,
  tags: ['ai-generated'],
  decorators: [(Story) => <div className="w-[640px]"><Story /></div>],
  args: { steps: gettingStartedSteps({ configuredModels: 1, environments: 1, agents: 0, sessions: 0 }) },
} satisfies Meta<typeof GettingStarted>

export default meta
type Story = StoryObj<typeof meta>

/** Only the next step carries a button. */
export const NextIsAnAgent: Story = {}
