import { useCallback, useEffect, useRef, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { SkillBundleSourceType } from '@/api/contract'
import { uploadFile } from '@/api/files'
import { createSkillBundle, listAllSkillBundles, updateSkillBundle, type SkillBundle } from '@/api/skill-bundles'
import { toSourceInput, type SkillBundleDraft } from '@/calc/skill-bundle-draft'
import { PageHeader } from '@/components/branded'
import { SkillBundleDialog } from '@/components/skill-bundles/skill-bundle-dialog'
import { SkillBundleDrawer } from '@/components/skill-bundles/skill-bundle-drawer'
import { SkillBundleList, type ListStatus } from '@/components/skill-bundles/skill-bundle-list'
import { Button } from '@/components/ui/button'
import { toast } from '@/components/ui/use-toast'
import { useProjectAgents } from '@/hooks/use-project-agents'

// The open bundle is in the address, so a link opens it.
const OPEN_PARAM = 'bundle'

// `null` is closed, `'new'` is creating, a bundle is getting a new version.
type DialogTarget = null | 'new' | SkillBundle

export function SkillsPage() {
  const agents = useProjectAgents()
  const [searchParams, setSearchParams] = useSearchParams()
  const openId = searchParams.get(OPEN_PARAM)
  const [status, setStatus] = useState<ListStatus>('loading')
  const [bundles, setBundles] = useState<SkillBundle[]>([])
  const [target, setTarget] = useState<DialogTarget>(null)
  const [revision, setRevision] = useState(0)
  // A refused save keeps the chosen archive, so a retry names the file already uploaded.
  const uploaded = useRef<{ archive: File; fileId: string } | null>(null)

  const reload = useCallback(() => {
    setStatus('loading')
    listAllSkillBundles().then(
      (list) => {
        setBundles(list)
        setStatus('ready')
      },
      () => setStatus('error'),
    )
  }, [])

  // `OrganisationGate` remounts this page when the organisation changes.
  useEffect(reload, [reload])

  const open = (id: string | null) => setSearchParams(id ? { [OPEN_PARAM]: id } : {})

  /** An archive goes up as an organisation file first; the bundle names it. */
  async function sourceOf(draft: SkillBundleDraft) {
    const { archive } = draft
    if (draft.sourceType !== SkillBundleSourceType.archive || !archive) return toSourceInput(draft)
    if (uploaded.current?.archive !== archive) uploaded.current = { archive, fileId: (await uploadFile('organisation', archive)).id }
    return toSourceInput(draft, uploaded.current.fileId)
  }

  async function submit(draft: SkillBundleDraft) {
    const description = draft.description.trim()
    if (target === 'new') {
      const bundle = await createSkillBundle({ name: draft.name.trim(), ...(description ? { description } : {}), source: await sourceOf(draft) })
      toast({ title: `Created ${bundle.name}`, variant: 'success' })
      open(bundle.id)
    } else if (target) {
      const bundle = await updateSkillBundle(target.id, { ...(description ? { description } : {}), source: await sourceOf(draft) })
      toast({ title: `Saved ${bundle.name} version ${bundle.currentVersion.version}`, variant: 'success' })
      setRevision((current) => current + 1)
    }
    setTarget(null)
    reload()
  }

  return (
    <>
      <PageHeader title="Skills" subtitle="Skills are reusable instructions and files shared across this organisation’s projects." actions={<Button onClick={() => setTarget('new')}>New skill</Button>} />
      <SkillBundleList status={status} bundles={bundles} agents={agents} onVersions={(bundle) => open(bundle.id)} onNewVersion={setTarget} onCreate={() => setTarget('new')} onReload={reload} />
      <SkillBundleDrawer bundleId={openId} revision={revision} onClose={() => open(null)} onNewVersion={setTarget} />
      <SkillBundleDialog
        open={target !== null}
        bundle={target !== null && target !== 'new' ? target : undefined}
        onOpenChange={(isOpen) => !isOpen && setTarget(null)}
        onSubmit={submit}
      />
    </>
  )
}
