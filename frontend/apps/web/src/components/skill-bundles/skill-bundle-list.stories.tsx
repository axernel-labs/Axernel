import type { Meta, StoryObj } from '@storybook/react-vite'
import { fn } from 'storybook/test'
import { SkillBundleSourceType } from '@/api/contract'
import { previewAgents } from '@/preview/handlers/agents'
import { previewSkillBundles } from '@/preview/handlers/skill-bundles'
import { SkillBundleList } from './skill-bundle-list'

const [GITHUB] = previewSkillBundles()
const ARCHIVE = {
  ...GITHUB, id: 'archive-bundle', name: 'support-triage', description: 'Sorts incoming tickets',
  currentVersion: { ...GITHUB.currentVersion, version: 3, source: { type: SkillBundleSourceType.archive, archive: { fileId: 'a2024641-a47a-47e3-8a8e-92f8220e00e1' } } },
}

const meta = {
  title: 'Features/SkillBundles/SkillBundleList',
  component: SkillBundleList,
  tags: ['ai-generated'],
  args: { status: 'ready', bundles: [GITHUB, ARCHIVE], agents: previewAgents(), onVersions: fn(), onNewVersion: fn(), onCreate: fn(), onReload: fn() },
} satisfies Meta<typeof SkillBundleList>

export default meta
type Story = StoryObj<typeof meta>

export const Populated: Story = {}

export const Loading: Story = { args: { status: 'loading', bundles: [] } }

export const Empty: Story = { args: { bundles: [] } }
