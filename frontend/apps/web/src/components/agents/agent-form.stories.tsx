import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent } from 'storybook/test'
import { APIErrorCode } from '@/api/contract'
import { blankAgentDraft, draftFromAgent } from '@/calc/agent-draft'
import { previewAgents } from '@/preview/handlers/agents'
import { previewConfiguredModels } from '@/preview/handlers/configured-models'
import { previewEnvironments } from '@/preview/handlers/environments'
import { previewMCPConnections } from '@/preview/handlers/mcp'
import { previewSecrets } from '@/preview/handlers/secrets'
import { previewSkillBundles } from '@/preview/handlers/skill-bundles'
import { AgentForm } from './agent-form'
import { SheetHost } from '@/test-support/sheet-host'

const [AGENT] = previewAgents()
const ENVIRONMENTS = previewEnvironments().map((environment) => ({ environment, versions: [environment.currentVersion] }))

const refusal = (code: string, message: string) => Object.assign(new Error(message), { code })

const meta = {
  title: 'Features/Agents/AgentForm',
  component: AgentForm,
  tags: ['ai-generated'],
  decorators: [
    (Story) => (
      <SheetHost>
        <Story />
      </SheetHost>
    ),
  ],
  args: {
    mode: 'create',
    initialDraft: blankAgentDraft(),
    models: previewConfiguredModels(),
    environments: ENVIRONMENTS,
    skillBundles: previewSkillBundles(),
    connections: previewMCPConnections(),
    secrets: previewSecrets(),
    create: async () => AGENT,
    update: async () => AGENT,
    reload: async () => AGENT,
    onSaved: () => {},
    onDiscard: () => {},
  },
} satisfies Meta<typeof AgentForm>

export default meta
type Story = StoryObj<typeof meta>

/** A blank draft: every required field is still to be filled in. */
export const Create: Story = {}

/** An existing agent, its whole spec loaded into the fields. */
export const Edit: Story = {
  args: { mode: 'edit', agentId: AGENT.id, baseVersion: 1, initialDraft: draftFromAgent(AGENT, ENVIRONMENTS[0].environment.id) },
  play: async ({ canvas }) => {
    await expect(canvas.getByLabelText(/^Name/)).toHaveValue(AGENT.name)
  },
}

/** The platform's own message, shown above the form where the save landed. */
export const Refused: Story = {
  args: {
    ...Edit.args,
    update: async () => {
      throw refusal(APIErrorCode.invalid_request, 'Output schema is invalid.')
    },
  },
  play: async ({ canvas }) => {
    await userEvent.click(canvas.getByRole('button', { name: 'Save' }))
    await expect(await canvas.findByText('Output schema is invalid.')).toBeVisible()
  },
}

/** Someone else saved first: the typed values stay and the save can be retried on top. */
export const Conflict: Story = {
  args: {
    ...Edit.args,
    update: async () => {
      throw refusal(APIErrorCode.conflict, 'It has been modified.')
    },
  },
  play: async ({ canvas }) => {
    await userEvent.click(canvas.getByRole('button', { name: 'Save' }))
    await expect(await canvas.findByRole('button', { name: 'Use the latest version' })).toBeVisible()
  },
}
