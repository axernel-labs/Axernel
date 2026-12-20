import type { Meta, StoryObj } from '@storybook/react-vite'
import { http, HttpResponse } from 'msw'
import { expect, fn, userEvent, within } from 'storybook/test'
import { APIErrorCode, MCPAuthorizationConditionStatus } from '@/api/contract'
import { createRun } from '@/api/runs'
import { resourceHandlers } from '@/preview/handlers'
import { previewMCPAuthorizations, previewMCPConnections } from '@/preview/handlers/mcp'
import { NOW, pageOf, PREVIEW_PROJECT_ID, refused } from '@/preview/respond'
import { RunComposer } from './run-composer'

const meta = {
  title: 'Features/Sessions/RunComposer',
  component: RunComposer,
  args: {
    files: [],
    timeoutMinutes: 15,
    footnote: 'Runs on release-notes version 1.',
    inputSchema: { type: 'object', properties: { topic: { type: 'string' } } },
    mcpConnections: [{ connectionName: 'linear', allowedTools: ['*'] }],
    mcpDefaults: [],
    onUploadFile: fn(),
    submit: fn(),
  },
} satisfies Meta<typeof RunComposer>

export default meta
type Story = StoryObj<typeof meta>

const [authorization] = previewMCPAuthorizations()
const authorizationsPath = '/api/v1/projects/:projectId/mcp-connections/:connectionId/authorizations'

type Canvas = ReturnType<typeof within>

/** The settings stay folded while the session's own credentials will do. */
const openSettings = async (canvas: Canvas) => userEvent.click(await canvas.findByRole('button', { name: 'Settings for this run' }))

export const RetryLookup: Story = {
  parameters: {
    msw: { handlers: [
      http.get(authorizationsPath, () => new HttpResponse(null, { status: 503 }), { once: true }),
      ...resourceHandlers(),
    ] },
  },
  play: async ({ canvas }) => {
    const retry = await canvas.findByRole('button', { name: 'Try again' })
    await expect(canvas.getByRole('button', { name: 'Send' })).toBeDisabled()
    await userEvent.type(canvas.getByLabelText('Topic'), 'Release notes')
    await userEvent.click(retry)
    await canvas.findByRole('combobox', { name: 'linear' })
    await expect(canvas.getByLabelText('Topic')).toHaveValue('Release notes')
  },
}

export const NoVerifiedAuthorizations: Story = {
  parameters: {
    msw: { handlers: [
      http.get(authorizationsPath, ({ request }) => pageOf([], request), { once: true }),
      ...resourceHandlers(),
    ] },
  },
  play: async ({ canvas }) => {
    const manage = await canvas.findByRole('button', { name: 'Manage authorizations for linear' })
    await expect(canvas.getByRole('button', { name: 'Send' })).toBeDisabled()
    await userEvent.type(canvas.getByLabelText('Topic'), 'Release notes')
    await userEvent.click(manage)
    const drawer = await within(document.body).findByRole('dialog')
    await within(drawer).findByText(authorization.name)
    await userEvent.click(within(drawer).getByRole('button', { name: 'Close' }))
    await canvas.findByRole('combobox', { name: 'linear' })
    await expect(canvas.getByLabelText('Topic')).toHaveValue('Release notes')
  },
}

export const PendingDeletion: Story = {
  args: { mcpDefaults: [{ connectionId: authorization.connectionId, authorizationId: authorization.id }] },
  parameters: {
    msw: { handlers: [
      http.get(authorizationsPath, ({ request }) => pageOf([{ ...authorization, deletionTimestamp: NOW }], request)),
      ...resourceHandlers(),
    ] },
  },
  play: async ({ canvas }) => {
    const manage = await canvas.findByRole('button', { name: 'Manage authorizations for linear' })
    await expect(canvas.getByRole('button', { name: 'Send' })).toBeDisabled()
    await userEvent.click(manage)
    const drawer = within(await within(document.body).findByRole('dialog'))
    await drawer.findByText('Deleting')
    await userEvent.click(drawer.getByRole('button', { name: `Actions for ${authorization.name}` }))
    const menu = within(await within(document.body).findByRole('menu'))
    await expect(menu.getAllByRole('menuitem')).toHaveLength(1)
    await expect(menu.getByRole('menuitem', { name: 'Delete' })).toBeEnabled()
  },
}

export const FailedRefreshAfterDeletion: Story = {
  args: { mcpDefaults: [{ connectionId: authorization.connectionId, authorizationId: authorization.id }] },
  parameters: {
    msw: { handlers: [
      http.get(authorizationsPath, ({ request }) => pageOf([{ ...authorization, deletionTimestamp: NOW }], request), { once: true }),
      http.get(authorizationsPath, () => new HttpResponse(null, { status: 503 }), { once: true }),
      ...resourceHandlers(),
    ] },
  },
  play: async ({ canvas }) => {
    await userEvent.click(await canvas.findByRole('button', { name: 'Refresh' }))
    const retry = await canvas.findByRole('button', { name: 'Try again' })
    await expect(canvas.getByRole('button', { name: 'Send' })).toBeDisabled()
    await expect(canvas.queryByText(/This run will use the session default/)).not.toBeInTheDocument()
    await userEvent.click(retry)
    await canvas.findByText(`${authorization.name} (session default)`)
    await expect(canvas.getByRole('button', { name: 'Send' })).toBeEnabled()
  },
}

export const SavedDefault: Story = {
  args: { mcpDefaults: [{ connectionId: authorization.connectionId, authorizationId: authorization.id }] },
  play: async ({ canvas, args }) => {
    await openSettings(canvas)
    await canvas.findByText(`${authorization.name} (session default)`)
    await userEvent.click(canvas.getByRole('button', { name: 'Send' }))
    await expect(args.submit).toHaveBeenCalledWith({ data: {}, attachments: [] })
  },
}

/** The next input can be written while a run works, and not sent. */
export const WhileRunning: Story = {
  args: { mcpConnections: [], blockedReason: 'A run is still working. Send this when it finishes.' },
  play: async ({ canvas }) => {
    await userEvent.type(canvas.getByLabelText('Topic'), 'Next')
    await expect(canvas.getByLabelText('Topic')).toHaveValue('Next')
    await expect(canvas.getByRole('button', { name: 'Send' })).toBeDisabled()
  },
}

export const NoDefault: Story = {
  args: { mcpDefaults: [] },
  play: async ({ canvas }) => {
    const picker = await canvas.findByRole('combobox', { name: 'linear' })
    const send = canvas.getByRole('button', { name: 'Send' })
    await expect(send).toBeDisabled()
    await expect(picker).toHaveAttribute('aria-required', 'true')
    await expect(canvas.getByRole('heading', { name: 'MCP authorizations' })).toBeVisible()
    await expect(picker).toHaveAccessibleDescription('Changes apply to this run only.')
    canvas.getByRole('button', { name: 'Upload a file' }).focus()
    await userEvent.tab()
    const tooltip = await within(document.body).findByRole('tooltip')
    await expect(tooltip).toHaveTextContent('Choose an authorization for linear.')
    await userEvent.click(picker)
    await within(document.body).findByRole('option', { name: authorization.name })
    await userEvent.keyboard('release{Enter}')
    await expect(await canvas.findByRole('button', { name: 'Send' })).toBeEnabled()
  },
}

export const SingleRunOverride: Story = {
  args: { mcpDefaults: [{ connectionId: authorization.connectionId }] },
  play: async ({ canvas, args }) => {
    await openSettings(canvas)
    const picker = await canvas.findByRole('combobox', { name: 'linear' })
    await userEvent.click(picker)
    await within(document.body).findByRole('option', { name: authorization.name })
    await userEvent.keyboard('release{Enter}')
    await canvas.findByRole('combobox', { name: 'linear' })
    const send = canvas.getByRole('button', { name: 'Send' })
    await userEvent.click(send)
    await expect(args.submit).toHaveBeenCalledWith({
      data: {}, attachments: [], mcpCredentials: [{ connectionName: 'linear', authorizationId: authorization.id }],
    })
    await expect(picker).toHaveTextContent('Session credentials')
    await userEvent.click(send)
    await expect(args.submit).toHaveBeenLastCalledWith({ data: {}, attachments: [] })
  },
}

export const UnavailableOverride: Story = {
  args: { mcpDefaults: [{ connectionId: authorization.connectionId }] },
  parameters: {
    msw: { handlers: [
      http.get(authorizationsPath, ({ request }) => pageOf([authorization], request), { once: true }),
      http.get(authorizationsPath, ({ request }) => pageOf([], request)),
      ...resourceHandlers(),
    ] },
  },
  play: async ({ canvas }) => {
    await openSettings(canvas)
    await userEvent.click(await canvas.findByRole('combobox', { name: 'linear' }))
    await within(document.body).findByRole('option', { name: authorization.name })
    await userEvent.keyboard('release{Enter}')
    await userEvent.click(await canvas.findByRole('button', { name: 'Refresh' }))
    await canvas.findByRole('alert')
    const picker = canvas.getByRole('combobox', { name: 'linear' })
    await expect(picker).toHaveAttribute('aria-invalid', 'true')
    await expect(picker).toHaveAccessibleDescription(/authorization for linear is no longer available/)
    await expect(canvas.getByRole('button', { name: 'Send' })).toBeDisabled()
  },
}

const savedDefault = [{ connectionId: authorization.connectionId, authorizationId: authorization.id }]
const connectionsPath = '/api/v1/organisations/:orgId/mcp-connections'

export const ConnectionLookupFailed: Story = {
  parameters: {
    msw: { handlers: [
      http.get(connectionsPath, () => new HttpResponse(null, { status: 503 })),
      ...resourceHandlers(),
    ] },
  },
  play: async ({ canvas, args }) => {
    await canvas.findByText(/Could not load MCP connections/)
    await userEvent.click(canvas.getByRole('button', { name: 'Send' }))
    await expect(args.submit).toHaveBeenCalledWith({ data: {}, attachments: [] })
  },
}

export const SavedDefaultLookupFailed: Story = {
  args: { mcpDefaults: savedDefault },
  parameters: {
    msw: { handlers: [
      http.get(authorizationsPath, () => new HttpResponse(null, { status: 503 })),
      ...resourceHandlers(),
    ] },
  },
  play: async ({ canvas, args }) => {
    await canvas.findByText(/This run will use the session default/)
    await userEvent.click(canvas.getByRole('button', { name: 'Send' }))
    await expect(args.submit).toHaveBeenCalledWith({ data: {}, attachments: [] })
  },
}

const [linear] = previewMCPConnections()
const github = { ...linear, id: 'github-connection', name: 'github' }

export const OverrideWithOtherLookupFailed: Story = {
  args: {
    mcpConnections: [{ connectionName: 'linear', allowedTools: ['*'] }, { connectionName: 'github', allowedTools: ['*'] }],
    mcpDefaults: [{ connectionId: linear.id }, { connectionId: github.id, authorizationId: 'github-authorization' }],
  },
  parameters: {
    msw: { handlers: [
      http.get(connectionsPath, ({ request }) => pageOf([linear, github], request)),
      http.get(authorizationsPath, ({ params, request }) =>
        params.connectionId === github.id ? new HttpResponse(null, { status: 503 }) : pageOf([authorization], request)),
      ...resourceHandlers(),
    ] },
  },
  play: async ({ canvas, args }) => {
    await userEvent.click(await canvas.findByRole('combobox', { name: 'linear' }))
    await within(document.body).findByRole('option', { name: authorization.name })
    await userEvent.keyboard('release{Enter}')
    await canvas.findByText(/Could not load authorizations for github.*This run will use the session default/)
    await userEvent.click(await canvas.findByRole('button', { name: 'Send' }))
    await expect(args.submit).toHaveBeenCalledWith({
      data: {}, attachments: [], mcpCredentials: [{ connectionName: 'linear', authorizationId: authorization.id }],
    })
  },
}

export const UnverifiedHeaderDefault: Story = {
  args: { mcpDefaults: savedDefault },
  parameters: {
    msw: { handlers: [
      http.get(authorizationsPath, ({ request }) => pageOf([{
        ...authorization,
        status: { conditions: [{
          type: 'Ready', reason: 'VerificationPending', status: MCPAuthorizationConditionStatus.False,
          message: 'Awaiting verification.', lastTransitionTime: NOW,
        }] },
      }], request)),
      ...resourceHandlers(),
    ] },
  },
  play: async ({ canvas, args }) => {
    await canvas.findByText(/authorization for linear is unverified/)
    await userEvent.click(canvas.getByRole('button', { name: 'Send' }))
    await expect(args.submit).toHaveBeenCalledWith({ data: {}, attachments: [] })
  },
}

const runsPath = '/api/v1/projects/:projectId/sessions/:sessionId/runs'
const submitRun = async () => {
  await createRun({ projectId: PREVIEW_PROJECT_ID, sessionId: 'session' }, { input: { data: {} } }, 'retry-key')
}

export const DeletedDefault: Story = {
  args: {
    mcpDefaults: savedDefault,
    submit: fn(submitRun),
  },
  parameters: {
    msw: { handlers: [
      http.post(runsPath, () => refused(404, APIErrorCode.not_found, 'Resource not found.')),
      http.get(authorizationsPath, ({ request }) => pageOf([authorization], request), { once: true }),
      http.get(authorizationsPath, ({ request }) => pageOf([], request)),
      ...resourceHandlers(),
    ] },
  },
  play: async ({ canvas, args }) => {
    await openSettings(canvas)
    await canvas.findByText(`${authorization.name} (session default)`)
    await userEvent.type(canvas.getByLabelText('Topic'), 'Keep my draft')
    await userEvent.click(canvas.getByRole('button', { name: 'Send' }))
    await canvas.findByText(/authorization for linear is no longer available/)
    await expect(canvas.getByLabelText('Topic')).toHaveValue('Keep my draft')
    await expect(canvas.getByRole('button', { name: 'Send' })).toBeDisabled()
    await expect(args.submit).toHaveBeenCalledTimes(1)
  },
}

export const UnrelatedNotFound: Story = {
  args: {
    mcpDefaults: savedDefault,
    submit: fn(submitRun),
  },
  parameters: {
    msw: { handlers: [
      http.post(runsPath, () => refused(404, APIErrorCode.not_found, 'File not found.')),
      ...resourceHandlers(),
    ] },
  },
  play: async ({ canvas }) => {
    await openSettings(canvas)
    await canvas.findByText(`${authorization.name} (session default)`)
    await userEvent.click(canvas.getByRole('button', { name: 'Send' }))
    await canvas.findByText('File not found.')
    await expect(canvas.getByRole('button', { name: 'Send' })).toBeEnabled()
  },
}

export const OverrideLookupFailed: Story = {
  args: { mcpDefaults: [{ connectionId: authorization.connectionId }] },
  parameters: {
    msw: { handlers: [
      http.get(connectionsPath, ({ request }) => pageOf(previewMCPConnections(), request), { once: true }),
      http.get(connectionsPath, () => new HttpResponse(null, { status: 503 }), { once: true }),
      ...resourceHandlers(),
    ] },
  },
  play: async ({ canvas, args }) => {
    await openSettings(canvas)
    await userEvent.click(await canvas.findByRole('combobox', { name: 'linear' }))
    await within(document.body).findByRole('option', { name: authorization.name })
    await userEvent.keyboard('release{Enter}')
    await userEvent.click(await canvas.findByRole('button', { name: 'Refresh' }))
    const retry = await canvas.findByRole('button', { name: 'Try again' })
    await expect(canvas.getByRole('button', { name: 'Send' })).toBeDisabled()
    await userEvent.click(retry)
    await expect(await canvas.findByRole('combobox', { name: 'linear' })).toHaveTextContent(authorization.name)
    await userEvent.click(canvas.getByRole('button', { name: 'Send' }))
    await expect(args.submit).toHaveBeenCalledWith({
      data: {}, attachments: [], mcpCredentials: [{ connectionName: 'linear', authorizationId: authorization.id }],
    })
  },
}
