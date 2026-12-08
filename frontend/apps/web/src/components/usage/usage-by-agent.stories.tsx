import type { Meta, StoryObj } from '@storybook/react-vite'
import type { UsageRow } from '@/calc/usage-totals'
import { UsageByAgent } from './usage-by-agent'

const row = (key: string, label: string, inputTokens: number, unpricedSessions = 0): UsageRow => ({
  key, label, sessions: 3, recordedRuns: 5, pendingRuns: 0, unavailableRuns: 0, inputTokens, cacheReadInputTokens: 0, outputTokens: 400, requests: 9, failedRequests: 0, costUsd: 0.0123, unpricedSessions,
})

const meta = {
  title: 'Features/Usage/UsageByAgent',
  component: UsageByAgent,
  tags: ['ai-generated'],
  decorators: [(Story) => <div className="w-[280px]"><Story /></div>],
  args: { rows: [row('a', 'Release notes', 42_000), row('b', 'Triage', 9_000, 1)], totalTokens: 51_800 },
} satisfies Meta<typeof UsageByAgent>

export default meta
type Story = StoryObj<typeof meta>

/** An agent with an unpriced run shows its cost as a floor. */
export const TwoAgents: Story = {}
