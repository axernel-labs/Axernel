import type { Meta, StoryObj } from '@storybook/react-vite'
import { fn } from 'storybook/test'
import { ConfiguredModelOwner } from '@/api/contract'
import { previewConfiguredModels } from '@/preview/handlers/configured-models'
import { previewModelProviders } from '@/preview/handlers/model-providers'
import { ConfiguredModelList } from './configured-model-list'

const [OWN] = previewConfiguredModels()
const PLATFORM = { ...OWN, id: 'platform-model', owner: ConfiguredModelOwner.CONFIGURED_MODEL_OWNER_PLATFORM, name: 'deepseek-v4.1-flash', modelId: 'deepseek/deepseek-v4.1-flash' }

const meta = {
  title: 'Features/ModelProviders/ConfiguredModelList',
  component: ConfiguredModelList,
  tags: ['ai-generated'],
  args: {
    status: 'ready', models: [PLATFORM, OWN], providers: previewModelProviders(), onSetPricing: fn(), onRetire: fn(), onCreate: fn(), onReload: fn(),
  },
} satisfies Meta<typeof ConfiguredModelList>

export default meta
type Story = StoryObj<typeof meta>

export const Populated: Story = {}

export const Loading: Story = { args: { status: 'loading', models: [] } }

export const Empty: Story = { args: { models: [] } }
