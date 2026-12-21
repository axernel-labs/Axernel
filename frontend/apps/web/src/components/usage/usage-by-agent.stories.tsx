import type { Meta, StoryObj } from '@storybook/react-vite'
import type { ProjectUsage } from '@/api/usage'
import { usageMeasure } from '@/calc/usage-totals'
import { UsageByAgent } from './usage-by-agent'

const agent = (agentId: string, inputTokens: number, unpricedRuns = 0): ProjectUsage['byAgent'][number] => ({
  agentId,
  usage: {
    sessions: 3, recordedRuns: 5, pendingRuns: 0, unavailableRuns: 0, unpricedRuns, inputTokens, cacheReadInputTokens: 0, cacheWriteInputTokens: 0,
    outputTokens: 400, reasoningOutputTokens: 0, requests: 9, failedRequests: 0, costUsd: '0.0123',
  },
})

const meta = {
  title: 'Features/Usage/UsageByAgent',
  component: UsageByAgent,
  tags: ['ai-generated'],
  args: {
    agents: [agent('a', 42_000), agent('b', 9_000, 1)],
    agentNames: new Map([['a', 'Release notes'], ['b', 'Triage']]),
    measure: usageMeasure(agent('a', 42_000).usage),
  },
} satisfies Meta<typeof UsageByAgent>

export default meta
type Story = StoryObj<typeof meta>

/** An agent with an unpriced run shows its cost as a floor. */
export const TwoAgents: Story = {}
