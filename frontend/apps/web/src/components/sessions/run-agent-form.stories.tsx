import type { Meta, StoryObj } from '@storybook/react-vite'
import { http, HttpResponse } from 'msw'
import { expect, userEvent, within } from 'storybook/test'
import { APIErrorCode } from '@/api/contract'
import { ProjectGate } from '@/components/project-gate'
import { resourceHandlers } from '@/preview/handlers'
import { previewAgents } from '@/preview/handlers/agents'
import { previewMCPAuthorizations } from '@/preview/handlers/mcp'
import { NOW, pageOf, refused } from '@/preview/respond'
import { RunAgentForm } from './run-agent-form'

const meta = {
  title: 'Features/Sessions/RunAgentForm',
  component: RunAgentForm,
  decorators: [
    (Story) => (
      <div className="h-[900px]">
        <ProjectGate>
          <Story />
        </ProjectGate>
      </div>
    ),
  ],
  args: {
    agents: previewAgents(),
    files: [],
    providers: [],
    onUploadFile: async () => {
      throw new Error('Uploads are off in this story.')
    },
  },
} satisfies Meta<typeof RunAgentForm>

export default meta
type Story = StoryObj<typeof meta>

/** The result lands beside the input, with the way into its session. */
export const RunsInPlace: Story = {
  play: async ({ canvas }) => {
    await userEvent.click(await canvas.findByRole('button', { name: 'Run' }))
    await expect(await canvas.findByRole('link', { name: 'Open session' })).toBeVisible()
  },
}

export const Refused: Story = {
  parameters: {
    msw: { handlers: [http.post('/api/v1/projects/:projectId/sessions', () => refused(404, APIErrorCode.not_found, 'The agent version belongs to another project.')), ...resourceHandlers()] },
  },
  play: async ({ canvas }) => {
    await userEvent.click(await canvas.findByRole('button', { name: 'Run' }))
    await expect(await canvas.findByText('The agent version belongs to another project.')).toBeVisible()
  },
}

/** The code follows the form as it is changed. */
export const AsCode: Story = {
  play: async ({ canvas }) => {
    await userEvent.click(await canvas.findByRole('button', { name: 'Session settings' }))
    await userEvent.type(canvas.getByLabelText('Session name'), 'Q3 review')
    await userEvent.click(canvas.getByRole('tab', { name: 'Code' }))
    await expect(canvas.getByRole('region', { name: 'Code for this run' })).toHaveTextContent('Name: "Q3 review"')
  },
}

const agents = previewAgents()
agents[0].currentVersion.spec.mcpConnections = [{ connectionName: 'linear', allowedTools: ['*'] }]
agents[0].currentVersion.spec.inputSchema = { type: 'object', properties: { topic: { type: 'string' } } }

export const NeedsAuthorization: Story = {
  args: { agents },
  play: async ({ canvas }) => {
    const picker = await canvas.findByRole('combobox', { name: 'linear' })
    const start = canvas.getByRole('button', { name: 'Run' })
    await expect(start).toBeDisabled()
    await userEvent.hover(start)
    const tooltip = await within(document.body).findByRole('tooltip')
    await expect(tooltip).toHaveTextContent('Choose an authorization for linear.')
    await userEvent.unhover(start)
    await userEvent.click(picker)
    await within(document.body).findByRole('option', { name: previewMCPAuthorizations()[0].name })
    await userEvent.keyboard('release{Enter}')
    await expect(await canvas.findByRole('button', { name: 'Run' })).toBeEnabled()
  },
}

const [otherAgent] = previewAgents()
otherAgent.id = 'other-agent'
otherAgent.name = 'other-agent'
otherAgent.currentVersion.id = 'other-version'

/** Another agent brings its own connections, and starts with none chosen. */
export const SwitchAgent: Story = {
  args: { agents: [...agents, otherAgent] },
  play: async ({ canvas }) => {
    const body = within(document.body)
    await userEvent.click(await canvas.findByRole('combobox', { name: 'linear' }))
    await body.findByRole('option', { name: previewMCPAuthorizations()[0].name })
    await userEvent.keyboard('release{Enter}')
    await userEvent.click(await canvas.findByRole('combobox', { name: 'Agent' }))
    await body.findByRole('option', { name: 'other-agent' })
    await userEvent.keyboard('other{Enter}')
    await expect(canvas.queryByRole('combobox', { name: 'linear' })).not.toBeInTheDocument()
    await userEvent.click(canvas.getByRole('combobox', { name: 'Agent' }))
    await body.findByRole('option', { name: agents[0].name })
    await userEvent.keyboard('release{Enter}')
    await expect(await canvas.findByRole('combobox', { name: 'linear' })).toHaveTextContent('Choose an authorization')
  },
}

export const ConnectionLookupFailed: Story = {
  args: { agents },
  parameters: {
    msw: { handlers: [http.get('/api/v1/organisations/:orgId/mcp-connections', () => new HttpResponse(null, { status: 503 })), ...resourceHandlers()] },
  },
  play: async ({ canvas }) => {
    await canvas.findByText(/Could not load MCP connections/)
    await expect(canvas.getByRole('button', { name: 'Run' })).toBeDisabled()
  },
}

/** An authorization deleted under the form: said about the connection, with what was typed kept. */
export const DeletionDuringCreation: Story = {
  args: { agents },
  parameters: {
    msw: {
      handlers: [
        http.post('/api/v1/projects/:projectId/sessions', () => refused(409, APIErrorCode.mcp_authorization_deleting, 'Internal authorization ID')),
        // The session's fields and the run's each read the list once as the form opens.
        ...[1, 2].map(() => http.get('/api/v1/projects/:projectId/mcp-connections/:connectionId/authorizations', ({ request }) => pageOf(previewMCPAuthorizations(), request), { once: true })),
        http.get('/api/v1/projects/:projectId/mcp-connections/:connectionId/authorizations', ({ request }) => pageOf([{ ...previewMCPAuthorizations()[0], deletionTimestamp: NOW }], request)),
        ...resourceHandlers(),
      ],
    },
  },
  play: async ({ canvas }) => {
    await userEvent.click(await canvas.findByRole('button', { name: 'Session settings' }))
    await userEvent.type(canvas.getByLabelText('Session name'), 'Draft')
    await userEvent.click(await canvas.findByRole('combobox', { name: 'linear' }))
    await within(document.body).findByRole('option', { name: 'release bot' })
    await userEvent.keyboard('release{Enter}')
    await userEvent.click(await canvas.findByRole('button', { name: 'Run' }))
    await canvas.findByText(/authorization for linear is no longer available/)
    await expect(canvas.queryByText('Internal authorization ID')).not.toBeInTheDocument()
    await expect(canvas.getByLabelText('Session name')).toHaveValue('Draft')
  },
}
