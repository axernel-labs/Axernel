import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect } from 'storybook/test'
import { previewAgents } from '@/preview/handlers/agents'
import { previewConfiguredModels } from '@/preview/handlers/configured-models'
import { previewEnvironments } from '@/preview/handlers/environments'
import { AgentList } from './agent-list'
import { AGENT_LIST_LABELS } from './agent-list-columns'

const AGENTS = previewAgents()
const MODEL_NAMES = Object.fromEntries(previewConfiguredModels().map((model) => [model.id, model.name]))
const ENVIRONMENT_NAMES = Object.fromEntries(previewEnvironments().map((environment) => [environment.currentVersion.id, `${environment.name}, version ${environment.currentVersion.version}`]))

const meta = {
  title: 'Features/Agents/AgentList',
  component: AgentList,
  tags: ['ai-generated'],
  args: {
    status: 'ready',
    agents: AGENTS,
    searching: false,
    modelNames: MODEL_NAMES,
    environmentNames: ENVIRONMENT_NAMES,
    page: 1,
    totalPages: 1,
    onPageChange: () => {},
    onRowClick: () => {},
    onReload: () => {},
  },
} satisfies Meta<typeof AgentList>

export default meta
type Story = StoryObj<typeof meta>

/** 64px rows, one track per labelled column, the model and environment by name. */
export const Populated: Story = {
  play: async ({ canvas, canvasElement }) => {
    await expect(canvas.getByText(AGENTS[0].name)).toBeVisible()
    await expect(canvas.getByText('python, version 1')).toBeVisible()
    const row = canvasElement.querySelector('[data-slot="data-list-row"]')!
    expect(getComputedStyle(row).gridTemplateColumns.split(' ')).toHaveLength(AGENT_LIST_LABELS.length)
  },
}

export const Loading: Story = { args: { status: 'loading' } }

/** A project with no agents offers to create one. */
export const Empty: Story = {
  args: { agents: [] },
  play: async ({ canvas }) => {
    await expect(canvas.getByRole('link', { name: 'New agent' })).toBeVisible()
  },
}

/** A search that matches nothing says so, and does not offer to create. */
export const NoMatches: Story = {
  args: { agents: [], searching: true },
  play: async ({ canvas }) => {
    await expect(canvas.getByText('No agents match')).toBeVisible()
    await expect(canvas.queryByRole('link', { name: 'New agent' })).not.toBeInTheDocument()
  },
}

export const Failed: Story = { args: { status: 'error' } }
