import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent } from 'storybook/test'
import { AuthFrame } from './auth-frame'
import { SignUpForm } from './sign-up-form'

const meta = {
  title: 'Features/Auth/SignUpForm',
  component: SignUpForm,
  tags: ['ai-generated'],
  parameters: { layout: 'fullscreen' },
  decorators: [
    (Story) => (
      <AuthFrame title="Create account">
        <Story />
      </AuthFrame>
    ),
  ],
  args: { onSubmit: async () => {} },
} satisfies Meta<typeof SignUpForm>

export default meta
type Story = StoryObj<typeof meta>

/** State 2: Sign up, blank. */
export const Blank: Story = {}

/** Creating an account creates an organisation, so it will not submit without one. */
export const OrganisationMissing: Story = {
  play: async ({ canvas }) => {
    await userEvent.type(canvas.getByLabelText(/^Name/), 'Ada Lovelace')
    await userEvent.type(canvas.getByLabelText(/^Email/), 'ada@example.com')
    await userEvent.type(canvas.getByLabelText(/^Password/), 'a long enough password')
    await userEvent.click(canvas.getByRole('button', { name: 'Create account' }))

    await expect(canvas.getByRole('alert')).toHaveTextContent('Enter an organisation name')
  },
}
