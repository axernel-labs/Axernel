import type { Meta, StoryObj } from '@storybook/react-vite'
import { fn } from 'storybook/test'
import { previewAPITokens } from '@/preview/handlers/users'
import { NOW, PREVIEW_PROJECT_ID } from '@/preview/respond'
import { APITokenList } from './api-token-list'

const [ACTIVE] = previewAPITokens()

const meta = {
  title: 'Features/Account/APITokenList',
  component: APITokenList,
  tags: ['ai-generated'],
  args: {
    status: 'ready',
    tokens: [
      ACTIVE,
      { ...ACTIVE, id: 'revoked', name: 'Old laptop', revokedAt: NOW },
      { ...ACTIVE, id: 'expired', name: 'Release script', expiresAt: '2026-11-01T00:00:00Z', organisationGrants: ['projects:read'] },
    ],
    projectNames: new Map([[PREVIEW_PROJECT_ID, 'Default']]),
    now: new Date('2026-12-08T00:00:00Z'),
    onRevoke: fn(),
    onCreate: fn(),
    onReload: fn(),
  },
} satisfies Meta<typeof APITokenList>

export default meta
type Story = StoryObj<typeof meta>

/** Active, revoked and expired tokens; only one not yet revoked offers Revoke. */
export const States: Story = {}

export const Empty: Story = { args: { tokens: [] } }
