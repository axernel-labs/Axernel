import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, waitFor, within } from 'storybook/test'
import { previewSkillBundles } from '@/preview/handlers/skill-bundles'
import { SkillBundleDialog } from './skill-bundle-dialog'

const [BUNDLE] = previewSkillBundles()

const meta = {
  title: 'Features/SkillBundles/SkillBundleDialog',
  component: SkillBundleDialog,
  tags: ['ai-generated'],
  args: { open: true, onOpenChange: () => {}, onSubmit: async () => {} },
} satisfies Meta<typeof SkillBundleDialog>

export default meta
type Story = StoryObj<typeof meta>

const dialog = () => within(document.body)

export const Create: Story = {
  play: async () => {
    await waitFor(async () => expect(dialog().getByRole('dialog')).toBeVisible())
    await userEvent.click(dialog().getByRole('button', { name: 'Create skill bundle' }))
    await expect(dialog().getByRole('alert')).toHaveTextContent('Enter a name. Pick where the skills come from')
  },
}

/** A new version keeps the description unless it is changed, and says which number it will be. */
export const NewVersion: Story = {
  args: { bundle: BUNDLE },
  play: async () => {
    await waitFor(async () => expect(dialog().getByRole('dialog')).toBeVisible())
    await expect(dialog().getByText(`Saved as version ${BUNDLE.currentVersion.version + 1}. Agents keep the version they pinned.`)).toBeVisible()
    await expect(dialog().getByLabelText(/^Description/)).toHaveValue(BUNDLE.description)
  },
}
