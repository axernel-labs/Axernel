import { useEffect, useState } from 'react'
import { fileContentPath } from '@/api/files'
import { getSkillBundle, type SkillBundle } from '@/api/skill-bundles'
import { absoluteAge, AlertBanner, DetailList, DetailRow, FormSection, relativeAge } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Drawer, DrawerActions, DrawerBody, DrawerContent, DrawerFooter, DrawerHeader } from '@/components/ui/drawer'
import { Skeleton } from '@/components/ui/skeleton'
import { DownloadLink } from '@/components/shared/download-link'
import { SOURCE_LABEL, storedFileId } from './labels'

type Loaded = { status: 'loading' } | { status: 'ready'; bundle: SkillBundle } | { status: 'error'; message: string }

/** One skill bundle and its current version, read afresh. `revision` reloads
 *  it after a new version is saved. */
export function SkillBundleDrawer({
  bundleId,
  revision,
  onClose,
  onNewVersion,
}: {
  bundleId: string | null
  revision: number
  onClose: () => void
  onNewVersion: (bundle: SkillBundle) => void
}) {
  return (
    <Drawer open={bundleId !== null} onOpenChange={(open) => !open && onClose()}>
      <DrawerContent size="form">{bundleId && <BundleDetail key={revision} bundleId={bundleId} onNewVersion={onNewVersion} />}</DrawerContent>
    </Drawer>
  )
}

function BundleDetail({ bundleId, onNewVersion }: { bundleId: string; onNewVersion: (bundle: SkillBundle) => void }) {
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })

  useEffect(() => {
    getSkillBundle(bundleId).then(
      (bundle) => setLoaded({ status: 'ready', bundle }),
      (error: Error) => setLoaded({ status: 'error', message: error.message }),
    )
  }, [bundleId])

  if (loaded.status !== 'ready') {
    return (
      <>
        <DrawerHeader title="Skill bundle" />
        <DrawerBody>{loaded.status === 'loading' ? <Skeleton className="h-40 w-full" /> : <AlertBanner>{loaded.message}</AlertBanner>}</DrawerBody>
      </>
    )
  }

  const { bundle } = loaded
  const { version, source, createdAt } = bundle.currentVersion
  const fileId = storedFileId(source)
  return (
    <>
      <DrawerHeader title={bundle.name} description={bundle.description || undefined} />
      <DrawerBody className="gap-0 p-0">
        <FormSection label={`Version ${version}`} state="current">
          <DetailList>
            <DetailRow label="Source">{SOURCE_LABEL[source.type]}</DetailRow>
            {source.github && (
              <>
                <DetailRow label="Repository">
                  <span className="truncate font-mono">{source.github.url}</span>
                </DetailRow>
                <DetailRow label="Branch or tag">
                  <span className="font-mono">{source.github.ref}</span>
                </DetailRow>
                {source.github.path && (
                  <DetailRow label="Folder">
                    <span className="truncate font-mono">{source.github.path}</span>
                  </DetailRow>
                )}
              </>
            )}
            {fileId && (
              <DetailRow label="Stored as">
                <span className="truncate font-mono text-fg-2">{fileId}</span>
                <Button asChild variant="ghost" size="sm">
                  <DownloadLink href={fileContentPath('organisation', fileId)} download>
                    Download
                  </DownloadLink>
                </Button>
              </DetailRow>
            )}
            <DetailRow label="Saved" title={absoluteAge(createdAt) ?? undefined}>
              {relativeAge(createdAt)}
            </DetailRow>
            <DetailRow label="Bundle id">
              <span className="truncate font-mono text-fg-2">{bundle.id}</span>
            </DetailRow>
          </DetailList>
          {version > 1 && (
            <p className="text-meta text-fg-muted">{`Versions 1 to ${version - 1} stay pinned by the agents that use them. The platform does not list them yet.`}</p>
          )}
        </FormSection>
      </DrawerBody>
      <DrawerFooter>
        <DrawerActions>
          <Button onClick={() => onNewVersion(bundle)}>New version</Button>
        </DrawerActions>
      </DrawerFooter>
    </>
  )
}
