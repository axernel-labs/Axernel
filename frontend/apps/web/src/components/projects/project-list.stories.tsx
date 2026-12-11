import type { Meta, StoryObj } from '@storybook/react-vite'
import { fn } from 'storybook/test'
import { previewProjects } from '@/preview/handlers/projects'
import { ProjectList } from './project-list'

const PROJECTS = previewProjects()

const meta = {
  title: 'Features/Projects/ProjectList',
  component: ProjectList,
  tags: ['ai-generated'],
  args: { status: 'ready', projects: PROJECTS, currentId: PROJECTS[0].id, onOpen: fn(), onSelect: fn(), onRename: fn(), onCreate: fn(), onReload: fn() },
} satisfies Meta<typeof ProjectList>

export default meta
type Story = StoryObj<typeof meta>

/** The current project says so and offers no Use. */
export const Populated: Story = {}

export const Loading: Story = { args: { status: 'loading', projects: [] } }

export const Empty: Story = { args: { projects: [] } }
