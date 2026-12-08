import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent } from 'storybook/test'
import { APIErrorCode, EnvironmentOwner } from '@/api/contract'
import { blankEnvironmentDraft, draftFromEnvironment } from '@/calc/environment-draft'
import { previewEnvironments } from '@/preview/handlers/environments'
import { EnvironmentForm } from './environment-form'
import { SheetHost } from '@/test-support/sheet-host'

const [PLATFORM] = previewEnvironments()
const PROJECT = { ...PLATFORM, owner: EnvironmentOwner.ENVIRONMENT_OWNER_PROJECT, name: 'python-data' }

const meta = {
  title: 'Features/Environments/EnvironmentForm',
  component: EnvironmentForm,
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
    initialDraft: blankEnvironmentDraft(),
    create: async () => PROJECT,
    update: async () => PROJECT,
    reload: async () => PROJECT,
    onSaved: () => {},
    onDiscard: () => {},
  },
} satisfies Meta<typeof EnvironmentForm>

export default meta
type Story = StoryObj<typeof meta>

export const Create: Story = {}

export const Edit: Story = {
  args: { mode: 'edit', environmentId: PROJECT.id, baseVersion: 1, initialDraft: draftFromEnvironment(PROJECT) },
}

/** A taken name is shown under the name field, not as a generic failure. */
export const NameTaken: Story = {
  args: {
    ...Edit.args,
    update: async () => {
      throw Object.assign(new Error('Resource already exists.'), { code: APIErrorCode.already_exists })
    },
  },
  play: async ({ canvas }) => {
    await userEvent.click(canvas.getByRole('button', { name: 'Save' }))
    await expect(await canvas.findByText('That name is taken in this project. Choose another.')).toBeVisible()
  },
}
