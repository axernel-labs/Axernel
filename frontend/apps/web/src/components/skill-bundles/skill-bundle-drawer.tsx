import { useEffect, useState, type ReactNode } from 'react'
import { fileContentPath } from '@/api/files'
import { getSkillBundle, listAllSkillBundleVersions, type SkillBundle, type SkillBundleVersion } from '@/api/skill-bundles'
import { isWebAddress } from '@/calc/web-address'
import { absoluteAge, AlertBanner, DetailList, DetailRow, FormSection, relativeAge } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Drawer, DrawerActions, DrawerBody, DrawerContent, DrawerFooter, DrawerHeader } from '@/components/ui/drawer'
import { Skeleton } from '@/components/ui/skeleton'
import { DownloadLink } from '@/components/shared/download-link'
import { SOURCE_LABEL, sourceAddress } from './labels'
import { SkillText } from './skill-text'

type Loaded = { status: 'loading' } | { status: 'ready'; bundle: SkillBundle; versions: SkillBundleVersion[] } | { status: 'error'; message: string }

/** One skill bundle, its current version and the earlier ones, read afresh. `revision` reloads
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
      <DrawerContent size="form">{bundleId && <BundleDetail key={`${bundleId}:${revision}`} bundleId={bundleId} onNewVersion={onNewVersion} />}</DrawerContent>
    </Drawer>
  )
}

function BundleDetail({ bundleId, onNewVersion }: { bundleId: string; onNewVersion: (bundle: SkillBundle) => void }) {
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })

  useEffect(() => {
    Promise.all([getSkillBundle(bundleId), listAllSkillBundleVersions(bundleId)]).then(
      ([bundle, versions]) => setLoaded({ status: 'ready', bundle, versions }),
      (error: Error) => setLoaded({ status: 'error', message: error.message }),
    )
  }, [bundleId])

  if (loaded.status !== 'ready') {
    return (
      <>
        <DrawerHeader title="Skill" />
        <DrawerBody>{loaded.status === 'loading' ? <Skeleton className="h-40 w-full" /> : <AlertBanner>{loaded.message}</AlertBanner>}</DrawerBody>
      </>
    )
  }

  const { bundle, versions } = loaded
  const current = bundle.currentVersion
  // The two reads race: a version saved between them can be newer than `current`.
  const earlier = versions.filter((saved) => saved.version < current.version).reverse()
  return (
    <>
      <DrawerHeader title={bundle.name} description={bundle.description || undefined} />
      <DrawerBody className="gap-0 p-0">
        <FormSection label={`Version ${current.version}`} state="current">
          <VersionDetail version={current}>
            <DetailRow label="Skill ID">
              <span className="truncate font-mono text-fg-2">{bundle.id}</span>
            </DetailRow>
          </VersionDetail>
          {current.source.inline && <SkillText text={current.source.inline.content} defaultOpen />}
        </FormSection>
        {earlier.map((saved) => (
          <FormSection key={saved.id} label={`Version ${saved.version}`}>
            <VersionDetail version={saved} />
            {saved.source.inline && <SkillText text={saved.source.inline.content} />}
          </FormSection>
        ))}
      </DrawerBody>
      <DrawerFooter>
        <DrawerActions>
          <Button onClick={() => onNewVersion(bundle)}>New version</Button>
        </DrawerActions>
      </DrawerFooter>
    </>
  )
}

/** Where one version's skills come from and when it was saved. `children` are further rows. */
function VersionDetail({ version: { source, createdAt }, children }: { version: SkillBundleVersion; children?: ReactNode }) {
  const fileId = source.archive?.fileId
  return (
    <DetailList>
      <DetailRow label="Source">{SOURCE_LABEL[source.type]}</DetailRow>
      {source.github && (
        <>
          <DetailRow label="Repository" title={source.github.url}>
            {isWebAddress(source.github.url) ? (
              <a href={sourceAddress(source)} target="_blank" rel="noreferrer" className="truncate font-mono underline decoration-border-strong underline-offset-2 hover:decoration-foreground">
                {source.github.url}
              </a>
            ) : (
              <span className="truncate font-mono">{source.github.url}</span>
            )}
          </DetailRow>
          <DetailRow label="Branch or tag" title={source.github.ref}>
            <span className="truncate font-mono">{source.github.ref}</span>
          </DetailRow>
          {source.github.path && (
            <DetailRow label="Folder" title={source.github.path}>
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
      {children}
    </DetailList>
  )
}
