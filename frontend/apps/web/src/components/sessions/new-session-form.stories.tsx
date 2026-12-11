import type { Meta, StoryObj } from '@storybook/react-vite'
import { previewAgents } from '@/preview/handlers/agents'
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
    start: async () => {},
  },
} satisfies Meta<typeof NewSessionForm>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {}

export const Refused: Story = {
  args: {
    start: async () => {
      throw new Error('The agent version belongs to another project.')
    },
  },
}
