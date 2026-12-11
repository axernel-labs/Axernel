import type { Meta, StoryObj } from '@storybook/react-vite'
import { delay, http, HttpResponse } from 'msw'
import { expect, userEvent, waitFor, within } from 'storybook/test'
import { clearCurrentAccount, setCurrentAccount } from '@/api/account-store'
import { setCurrentProjectId } from '@/api/scope'
import { previewProjects } from '@/preview/handlers/projects'
import { SidebarProvider } from '@/components/ui/sidebar'
import { ProjectSwitcher } from './project-switcher'

const [RELEASE_NOTES, SUPPORT_TRIAGE] = previewProjects()

const signedIn = () =>
  setCurrentAccount({ id: 'user-ada', name: 'Ada Lovelace', email: 'ada@example.com' })

const meta = {
  title: 'Features/Projects/ProjectSwitcher',
  component: ProjectSwitcher,
  tags: ['ai-generated'],
  // The switcher reads the project context, which loads for the stored
  // account: each story sets the account and selection it wants to see.
  beforeEach: () => {
    signedIn()
    setCurrentProjectId(SUPPORT_TRIAGE.id)
    return clearCurrentAccount
  },
  decorators: [
    (Story) => (
      <SidebarProvider>
        <div className="w-60">
          <Story />
        </div>
      </SidebarProvider>
    ),
  ],
} satisfies Meta<typeof ProjectSwitcher>

export default meta
type Story = StoryObj<typeof meta>

/** The list has not answered: a bar stands where the name will be. */
export const Loading: Story = {
  parameters: { msw: { handlers: [http.get('/api/v1/organisations/:orgId/projects', async () => { await delay('infinite') })] } },
  play: async ({ canvas }) => {
    await expect(canvas.getByRole('button', { name: 'Choose a project' })).toBeVisible()
  },
}

export const NoProjects: Story = {
  parameters: {
    msw: {
      handlers: [http.get('/api/v1/organisations/:orgId/projects', () => HttpResponse.json({ items: [], total: 0, page: 1, pageSize: 100, totalPages: 0 }))],
    },
  },
  play: async ({ canvas }) => {
    await userEvent.click(canvas.getByRole('button', { name: 'Choose a project' }))
    await waitFor(async () => {
      await expect(within(document.body).getByRole('menuitem', { name: 'Manage projects' })).toBeVisible()
    })
    await expect(within(document.body).queryByRole('menuitem', { name: RELEASE_NOTES.name })).not.toBeInTheDocument()
  },
}

/** The stored project is the one named on the trigger, and the one ticked. */
export const Populated: Story = {
  play: async ({ canvas }) => {
    await waitFor(async () => {
      await expect(canvas.getByRole('button', { name: `Project: ${SUPPORT_TRIAGE.name}. Change project` })).toBeVisible()
    })
    await userEvent.click(canvas.getByRole('button', { name: /Change project/ }))
    await waitFor(async () => {
      await expect(within(document.body).getByRole('menuitem', { name: SUPPORT_TRIAGE.name }).querySelector('svg')).not.toBeNull()
    })
    await expect(within(document.body).getByRole('menuitem', { name: RELEASE_NOTES.name }).querySelector('svg')).toBeNull()
  },
}

/** The icon-only rail keeps the menu, and the name and its entity move to the
 *  accessible label, which is the one place the word "Project" earns pixels. */
export const Collapsed: Story = {
  decorators: [
    (Story) => (
      <SidebarProvider defaultOpen={false}>
        <div className="w-14">
          <Story />
        </div>
      </SidebarProvider>
    ),
  ],
  play: async ({ canvas }) => {
    await waitFor(async () => {
      await expect(canvas.getByRole('button', { name: `Project: ${SUPPORT_TRIAGE.name}. Change project` })).toBeVisible()
    })
  },
}
