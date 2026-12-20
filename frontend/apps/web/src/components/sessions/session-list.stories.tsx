import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, within } from 'storybook/test'
import { previewSessions } from '@/preview/handlers/sessions'
import { SessionList } from './session-list'

const [session] = previewSessions()

const meta = {
  title: 'Features/Sessions/SessionList',
  component: SessionList,
  args: { agentNames: new Map([[session.agentId, 'Release notes writer']]) },
} satisfies Meta<typeof SessionList>

export default meta
type Story = StoryObj<typeof meta>

export const Populated: Story = {
  play: async ({ canvas }) => {
    await expect(await canvas.findByText('Release notes writer')).toBeVisible()
  },
}

/** One agent's sessions, out of the whole project's. */
export const ByAgent: Story = {
  args: { agentNames: new Map([[session.agentId, 'Release notes writer'], ['idle-agent', 'Never run']]) },
  play: async ({ canvas }) => {
    await userEvent.click(canvas.getByRole('combobox', { name: 'Agent' }))
    await userEvent.click(await within(document.body).findByRole('option', { name: 'Never run' }))
    await expect(await canvas.findByText('No sessions match')).toBeVisible()
  },
}

/** A view that finds nothing is a miss, not an empty project. */
export const NoMatch: Story = {
  play: async ({ canvas }) => {
    await userEvent.click(canvas.getByRole('radio', { name: 'Needs a reply' }))
    await expect(await canvas.findByText('No sessions match')).toBeVisible()
  },
}
