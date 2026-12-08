import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent } from 'storybook/test'
import { AuthFrame } from './auth-frame'
import { SignInForm } from './sign-in-form'

const meta = {
  title: 'Features/Auth/SignInForm',
  component: SignInForm,
  tags: ['ai-generated'],
  parameters: { layout: 'fullscreen' },
  decorators: [
    (Story) => (
      <AuthFrame title="Sign in">
        <Story />
      </AuthFrame>
    ),
  ],
  args: { signupOffered: true, onSubmit: async () => {} },
} satisfies Meta<typeof SignInForm>

export default meta
type Story = StoryObj<typeof meta>

/** State 1: Sign in, blank. */
export const Blank: Story = {}

/** A platform that has turned sign-up off offers no way to it. */
export const SignupOff: Story = {
  args: { signupOffered: false },
}

/** State 3: one refusal above the primary, email kept, password cleared. */
export const SignInError: Story = {
  args: {
    onSubmit: async () => {
      throw new Error('The email or password is not right')
    },
  },
  play: async ({ canvas }) => {
    await userEvent.type(canvas.getByLabelText(/^Email/), 'ada@example.com')
    await userEvent.type(canvas.getByLabelText(/^Password/), 'not the password')
    await userEvent.click(canvas.getByRole('button', { name: 'Sign in' }))

    await expect(canvas.getByRole('alert')).toHaveTextContent('The email or password is not right')
    await expect(canvas.getByLabelText(/^Email/)).toHaveValue('ada@example.com')
    await expect(canvas.getByLabelText(/^Password/)).toHaveValue('')
  },
}
