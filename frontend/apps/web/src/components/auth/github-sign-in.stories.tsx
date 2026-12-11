import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect } from 'storybook/test'
import { GithubSignIn } from './github-sign-in'

const meta = {
  title: 'Features/Auth/GithubSignIn',
  component: GithubSignIn,
  tags: ['ai-generated'],
  args: { offered: true },
  decorators: [(Story) => <div className="w-[352px]">{Story()}</div>],
} satisfies Meta<typeof GithubSignIn>

export default meta
type Story = StoryObj<typeof meta>

/** A link, not a request: the browser itself goes to the platform and on to GitHub. */
export const Offered: Story = {
  play: async ({ canvas }) => {
    await expect(canvas.getByRole('link', { name: 'Continue with GitHub' })).toHaveAttribute('href', '/api/v1/auth/github?return_to=%2Fauth%2Fcallback')
  },
}

export const NotOffered: Story = {
  args: { offered: false },
  play: async ({ canvas }) => {
    await expect(canvas.queryByRole('link')).not.toBeInTheDocument()
  },
}
