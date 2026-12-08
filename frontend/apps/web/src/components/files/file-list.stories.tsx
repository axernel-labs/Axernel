import type { Meta, StoryObj } from '@storybook/react-vite'
import { fn } from 'storybook/test'
import { previewOrganisationFiles, previewProjectFiles } from '@/preview/handlers/files'
import { FileList } from './file-list'

const meta = {
  title: 'Features/Files/FileList',
  component: FileList,
  tags: ['ai-generated'],
  args: { owner: 'project', status: 'ready', files: previewProjectFiles(), onOpen: fn(), onUpload: fn(), onReload: fn() },
} satisfies Meta<typeof FileList>

export default meta
type Story = StoryObj<typeof meta>

export const ProjectFiles: Story = {}

export const OrganisationFiles: Story = { args: { owner: 'organisation', files: previewOrganisationFiles() } }

export const Loading: Story = { args: { status: 'loading', files: [] } }

export const EmptyOrganisation: Story = { args: { owner: 'organisation', files: [] } }
