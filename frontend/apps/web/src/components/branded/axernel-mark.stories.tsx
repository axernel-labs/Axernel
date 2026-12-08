import type { Meta, StoryObj } from '@storybook/react-vite'
import { AxernelMark } from './axernel-mark'

const meta = {
  title: 'Branded/AxernelMark',
  component: AxernelMark,
} satisfies Meta<typeof AxernelMark>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {}
