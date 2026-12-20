import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect } from 'storybook/test'
import { previewAgents } from '@/preview/handlers/agents'
import { previewRuns } from '@/preview/handlers/runs'
import { previewSessions } from '@/preview/handlers/sessions'
import { AgentList } from './agent-list'

const [agent] = previewAgents()
const [session] = previewSessions()
const [run] = previewRuns()

const meta = {
  title: 'Features/Agents/AgentList',
  component: AgentList,
  tags: ['ai-generated'],
  args: { agents: [agent, { ...agent, id: 'other', name: 'contract-review' }], lastRuns: new Map([[agent.id, { session, run }]]) },
} satisfies Meta<typeof AgentList>

export default meta
type Story = StoryObj<typeof meta>

export const Populated: Story = {
  play: async ({ canvas }) => {
    await expect(canvas.getByText('Never run')).toBeVisible()
    await expect(canvas.getByRole('link', { name: `Run ${agent.name}` })).toBeVisible()
  },
}

/** Before the runs are read, a row does not claim the agent never ran. */
export const RunsLoading: Story = {
  args: { lastRuns: null },
  play: async ({ canvas }) => {
    await expect(canvas.queryByText('Never run')).not.toBeInTheDocument()
  },
}
