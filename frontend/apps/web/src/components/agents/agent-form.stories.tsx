import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, within } from 'storybook/test'
import { AgentBuiltinTools as BuiltinTool, APIErrorCode } from '@/api/contract'
import { draftFromAgent, newAgentDraft } from '@/calc/agent-draft'
import { ConfirmProvider } from '@/components/branded'
import { ProjectGate } from '@/components/project-gate'
import { previewAgents } from '@/preview/handlers/agents'
import { previewConfiguredModels } from '@/preview/handlers/configured-models'
import { previewEnvironments } from '@/preview/handlers/environments'
import { previewMCPConnections } from '@/preview/handlers/mcp'
import { previewSecrets } from '@/preview/handlers/secrets'
import { previewSkillBundles } from '@/preview/handlers/skill-bundles'
import { AgentForm } from './agent-form'

const [AGENT] = previewAgents()
const ENVIRONMENTS = previewEnvironments().map((environment) => ({ environment, versions: [environment.currentVersion] }))

const refusal = (code: string, message: string) => Object.assign(new Error(message), { code })

const meta = {
  title: 'Features/Agents/AgentForm',
  component: AgentForm,
  tags: ['ai-generated'],
  decorators: [
    (Story) => (
      <div className="h-[900px]">
        <ProjectGate>
          <ConfirmProvider>
            <Story />
          </ConfirmProvider>
        </ProjectGate>
      </div>
    ),
  ],
  args: {
    initialDraft: newAgentDraft(previewConfiguredModels(), ENVIRONMENTS),
    agents: [AGENT],
    models: previewConfiguredModels(),
    environments: ENVIRONMENTS,
    skillBundles: previewSkillBundles(),
    connections: previewMCPConnections(),
    secrets: previewSecrets(),
    create: async () => AGENT,
    update: async () => AGENT,
    reload: async () => AGENT,
    onCreated: () => {},
    onSaved: () => {},
    onDiscard: () => {},
  },
} satisfies Meta<typeof AgentForm>

export default meta
type Story = StoryObj<typeof meta>

export const DynamicArtifacts: Story = {
  play: async ({ canvas }) => {
    await userEvent.click(await canvas.findByRole('radio', { name: 'Dynamic' }))
    await userEvent.type(canvas.getByLabelText('Minimum files'), '2')
    const maximum = canvas.getByLabelText('Maximum files')
    await userEvent.type(maximum, '1')
    await expect(canvas.getByText('Maximum must be at least the minimum.')).toBeInTheDocument()
    await userEvent.clear(maximum)
    await userEvent.type(maximum, '5')
    await userEvent.click(canvas.getByRole('radio', { name: 'Declared' }))
    await userEvent.click(canvas.getByRole('radio', { name: 'Advanced' }))
    await userEvent.click(canvas.getByRole('radio', { name: 'Dynamic' }))
    await expect(canvas.getByLabelText('Maximum files')).toHaveValue('5')
    await userEvent.click(canvas.getByRole('radio', { name: 'View YAML' }))
    await expect(canvas.getByText(/dynamicArtifacts: minFiles: 2 maxFiles: 5/)).toBeInTheDocument()
  },
}

export const EditBuiltinTools: Story = {
  args: {
    agentId: AGENT.id,
    baseVersion: 1,
    initialDraft: { ...draftFromAgent(AGENT, ENVIRONMENTS[0].environment.id), builtinTools: [BuiltinTool.read] },
  },
  play: async ({ canvas }) => {
    await userEvent.click(await canvas.findByRole('radio', { name: 'Advanced' }))
    await expect(canvas.getByRole('checkbox', { name: 'Read files' })).toBeChecked()
    await expect(canvas.getByRole('checkbox', { name: 'Run shell commands' })).not.toBeChecked()
    await userEvent.click(canvas.getByRole('checkbox', { name: 'Update tasks' }))
    await userEvent.click(canvas.getByRole('radio', { name: 'View YAML' }))
    await expect(canvas.getByText(/builtinTools: - read - update_tasks/)).toBeInTheDocument()
  },
}

export const BuiltinTools: Story = {
  play: async ({ canvas }) => {
    await userEvent.click(await canvas.findByRole('radio', { name: 'Advanced' }))
    const tools = within(canvas.getByRole('group', { name: 'Built-in tools' }))
    for (const checkbox of tools.getAllByRole('checkbox')) {
      await expect(checkbox).toBeChecked()
      await userEvent.click(checkbox)
    }
    await userEvent.click(canvas.getByRole('radio', { name: 'View YAML' }))
    await expect(canvas.getByText(/builtinTools: \[\]/)).toBeInTheDocument()
  },
}

/** A template fills the rows, and the try panel asks for the same fields. */
export const Create: Story = {
  play: async ({ canvas }) => {
    await userEvent.click(await canvas.findByRole('button', { name: /Research a topic/ }))
    await expect(canvas.getByLabelText('Name of topic')).toHaveValue('topic')
    await expect(canvas.getByLabelText(/^Topic/)).toHaveValue('Durable execution engines')
  },
}

/** A starting point never replaces typing without asking. */
export const StartOverAsks: Story = {
  play: async ({ canvas }) => {
    const job = await canvas.findByRole('textbox', { name: /Instructions/ })
    await userEvent.type(job, 'Summarise the week')
    await userEvent.click(canvas.getByRole('button', { name: /Research a topic/ }))
    const dialog = within(await within(document.body).findByRole('alertdialog'))
    await userEvent.click(dialog.getByRole('button', { name: 'Cancel' }))
    await expect(job).toHaveValue('Summarise the week')
  },
}

/** Changing the schema keeps what was written to try it with. */
export const SchemaChangeKeepsInput: Story = {
  play: async ({ canvas }) => {
    await userEvent.click(await canvas.findByRole('button', { name: /Research a topic/ }))
    const topic = canvas.getByLabelText(/^Topic/)
    await userEvent.clear(topic)
    await userEvent.type(topic, 'Queues')
    await userEvent.type(canvas.getByLabelText('Name of summary'), 's')
    await userEvent.type(canvas.getByDisplayValue('What to look into'), ' today')
    await expect(canvas.getByLabelText(/^Topic/)).toHaveValue('Queues')
  },
}

/** A schema with more than rows can say is left to Advanced. */
export const RichSchema: Story = {
  args: { initialDraft: { ...newAgentDraft(previewConfiguredModels(), ENVIRONMENTS), inputSchemaText: '{"type":"object","properties":{"a":{"type":"object"}}}' } },
  play: async ({ canvas }) => {
    await userEvent.click(await canvas.findByRole('button', { name: 'Open in Advanced' }))
    await expect(canvas.getByLabelText('Input schema')).toBeVisible()
  },
}

/** An existing agent, its whole spec loaded into the fields. */
export const Edit: Story = {
  args: { agentId: AGENT.id, baseVersion: 1, initialDraft: draftFromAgent(AGENT, ENVIRONMENTS[0].environment.id) },
  play: async ({ canvas }) => {
    await expect(await canvas.findByRole('textbox', { name: 'Name' })).toHaveValue(AGENT.name)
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
    await userEvent.click(await canvas.findByRole('button', { name: 'Save version 2' }))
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
    await userEvent.click(await canvas.findByRole('button', { name: 'Save version 2' }))
    await expect(await canvas.findByRole('button', { name: 'Keep my draft' })).toBeVisible()
  },
}

/** Two output fields with one name block saving, and the form says why. */
export const DuplicateFieldBlocksSave: Story = {
  play: async ({ canvas }) => {
    await userEvent.click(await canvas.findByRole('button', { name: /Research a topic/ }))
    const sources = canvas.getByLabelText('Name of sources')
    await userEvent.clear(sources)
    await userEvent.type(sources, 'summary')
    await expect(canvas.getByText('Two fields are called summary. Rename one.')).toBeVisible()
    await expect(canvas.getByRole('button', { name: 'Create agent' })).toBeDisabled()
  },
}
