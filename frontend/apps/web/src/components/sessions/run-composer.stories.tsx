import type { Meta, StoryObj } from '@storybook/react-vite'
import { http, HttpResponse } from 'msw'
import { expect, fn, userEvent, within } from 'storybook/test'
import { resourceHandlers } from '@/preview/handlers'
import { previewMCPAuthorizations } from '@/preview/handlers/mcp'
import { NOW, pageOf } from '@/preview/respond'
import { RunComposer } from './run-composer'

const meta = {
  title: 'Features/Sessions/RunComposer',
  component: RunComposer,
  args: {
    files: [],
    locked: false,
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

export const SavedDefault: Story = {
  args: { mcpDefaults: [{ connectionId: authorization.connectionId, authorizationId: authorization.id }] },
  play: async ({ canvas, args }) => {
    await canvas.findByText(`${authorization.name} (session default)`)
    await userEvent.click(canvas.getByRole('button', { name: 'Send' }))
    await expect(args.submit).toHaveBeenCalledWith({ data: {}, attachments: [] })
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
    await userEvent.click(await canvas.findByRole('combobox', { name: 'linear' }))
    await within(document.body).findByRole('option', { name: authorization.name })
    await userEvent.keyboard('release{Enter}')
    await userEvent.click(await canvas.findByRole('button', { name: 'Refresh' }))
    await canvas.findByRole('alert')
    const picker = canvas.getByRole('combobox', { name: 'linear' })
    await expect(picker).toHaveAttribute('aria-invalid', 'true')
    await expect(picker).toHaveAccessibleDescription('The selected authorization is no longer available.')
    await expect(canvas.getByRole('button', { name: 'Send' })).toBeDisabled()
  },
}
