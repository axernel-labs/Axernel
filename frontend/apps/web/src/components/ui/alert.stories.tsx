import type { Meta, StoryObj } from '@storybook/react-vite'
import { Alert, AlertDescription, AlertTitle } from './alert'

const meta = {
  title: 'Primitives/Alert',
  component: Alert,
  tags: ['ai-generated'],
} satisfies Meta<typeof Alert>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {
  render: () => (
    <Alert className="w-96">
      <AlertTitle>Time limit lowered</AlertTitle>
      <AlertDescription>This session's idle timeout is capped at 60 minutes by the compute provider; the 120 you asked for will not apply.</AlertDescription>
    </Alert>
  ),
}

export const Destructive: Story = {
  render: () => (
    <Alert variant="destructive" className="w-96">
      <AlertTitle>Execution disabled</AlertTitle>
      <AlertDescription>The platform has disabled execution for this org. Sessions can be viewed but runs will not start.</AlertDescription>
    </Alert>
  ),
}
