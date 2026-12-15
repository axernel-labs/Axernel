import type { Meta, StoryObj } from '@storybook/react-vite'
import { http, HttpResponse } from 'msw'
import { expect, fn, userEvent, within } from 'storybook/test'
import { APIErrorCode } from '@/api/contract'
import { createSession } from '@/api/sessions'
import { resourceHandlers } from '@/preview/handlers'
import { previewAgents } from '@/preview/handlers/agents'
import { previewMCPAuthorizations } from '@/preview/handlers/mcp'
import { NOW, pageOf, refused } from '@/preview/respond'
import { NewSessionForm } from './new-session-form'

const meta = {
  title: 'Features/Sessions/NewSessionForm',
  component: NewSessionForm,
  args: {
    agents: previewAgents(),
    files: [],
    providers: [],
    onUploadFile: async () => {
      throw new Error('Uploads are off in this story.')
    },
    start: fn(),
  },
} satisfies Meta<typeof NewSessionForm>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {}

export const Refused: Story = {
  args: {
    start: fn(async () => {
      throw new Error('The agent version belongs to another project.')
    }),
  },
}

const agents = previewAgents()
agents[0].currentVersion.spec.mcpConnections = [{ connectionName: 'linear', allowedTools: ['*'] }]
agents[0].currentVersion.spec.inputSchema = { type: 'object', properties: { topic: { type: 'string' } } }

export const SessionDefault: Story = {
  args: { agents, start: fn() },
  play: async ({ canvas, args }) => {
    const picker = await canvas.findByRole('combobox', { name: 'linear' })
    const sections = canvas.getAllByRole('heading', { level: 3 })
    await expect(sections.map((section) => section.textContent)).toEqual([
      'Session', 'Compute', 'MCP authorizations', 'Files', expect.stringContaining('First run'),
    ])
    const start = canvas.getByRole('button', { name: 'Start session' })
    await expect(start).toBeDisabled()
    await expect(picker).toHaveAccessibleDescription('These authorizations apply to every run in this session. You can override them for individual runs.')
    await userEvent.hover(start)
    const tooltip = await within(document.body).findByRole('tooltip')
    await expect(tooltip).toHaveTextContent('Choose an authorization for linear.')
    await userEvent.unhover(start)
    await userEvent.click(picker)
    const authorization = previewMCPAuthorizations()[0]
    await within(document.body).findByRole('option', { name: authorization.name })
    await userEvent.keyboard('release{Enter}')
    await canvas.findByRole('combobox', { name: 'linear' })
    await userEvent.click(canvas.getByRole('button', { name: 'Start session' }))
    await expect(args.start).toHaveBeenCalledWith(expect.objectContaining({
      mcpCredentials: [{ connectionName: 'linear', authorizationId: authorization.id }],
    }), { data: {} })
  },
}

const [otherAgent] = previewAgents()
otherAgent.id = 'other-agent'
otherAgent.name = 'other-agent'
otherAgent.currentVersion.id = 'other-version'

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
    await canvas.findByRole('heading', { name: /First run.*other-agent/ })
    await expect(canvas.queryByRole('heading', { name: 'MCP authorizations' })).not.toBeInTheDocument()
    await userEvent.click(canvas.getByRole('combobox', { name: 'Agent' }))
    await body.findByRole('option', { name: agents[0].name })
    await userEvent.keyboard('release{Enter}')
    await expect(await canvas.findByRole('combobox', { name: 'linear' })).toHaveTextContent('Choose an authorization')
  },
}

export const ConnectionLookupFailed: Story = {
  args: { agents },
  parameters: {
    msw: { handlers: [
      http.get('/api/v1/organisations/:orgId/mcp-connections', () => new HttpResponse(null, { status: 503 })),
      ...resourceHandlers(),
    ] },
  },
  play: async ({ canvas }) => {
    await canvas.findByText(/Could not load MCP connections/)
    await expect(canvas.getByRole('button', { name: 'Start session' })).toBeDisabled()
  },
}

export const DeletionDuringCreation: Story = {
  args: { agents, start: fn(async (session) => { await createSession(session) }) },
  parameters: {
    msw: { handlers: [
      http.post('/api/v1/projects/:projectId/sessions', () => refused(409, APIErrorCode.mcp_authorization_deleting, 'Internal authorization ID')),
      http.get('/api/v1/projects/:projectId/mcp-connections/:connectionId/authorizations',
        ({ request }) => pageOf(previewMCPAuthorizations(), request), { once: true }),
      http.get('/api/v1/projects/:projectId/mcp-connections/:connectionId/authorizations',
        ({ request }) => pageOf([{ ...previewMCPAuthorizations()[0], deletionTimestamp: NOW }], request)),
      ...resourceHandlers(),
    ] },
  },
  play: async ({ canvas }) => {
    await userEvent.type(canvas.getByLabelText('Name'), 'Draft')
    await userEvent.click(await canvas.findByRole('combobox', { name: 'linear' }))
    await within(document.body).findByRole('option', { name: 'release bot' })
    await userEvent.keyboard('release{Enter}')
    await userEvent.click(await canvas.findByRole('button', { name: 'Start session' }))
    await canvas.findByText(/authorization for linear is no longer available/)
    await expect(canvas.queryByText('Internal authorization ID')).not.toBeInTheDocument()
    await expect(canvas.getByLabelText('Name')).toHaveValue('Draft')
    await expect(canvas.getByRole('button', { name: 'Start session' })).toBeDisabled()
  },
}
