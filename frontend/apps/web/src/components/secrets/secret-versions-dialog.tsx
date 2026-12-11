import { useEffect, useState } from 'react'
import { listAllSecretVersions, type Secret, type SecretVersion } from '@/api/secrets'
import { absoluteAge, DataListCell, DataListHeader, DataListRow, DataListSkeleton, relativeAge } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Dialog, DialogBody, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'

const COLUMNS = '80px minmax(0,1fr) 100px'
const LABELS = ['Version', 'Keys', 'Saved']

type Loaded = { status: 'loading' } | { status: 'error' } | { status: 'ready'; versions: SecretVersion[] }

/** Every version of a secret, newest first, by key names: values never leave the platform. */
export function SecretVersionsDialog({ secret, onOpenChange }: { secret: Secret | null; onOpenChange: (open: boolean) => void }) {
  return (
    <Dialog open={secret !== null} onOpenChange={onOpenChange}>
      <DialogContent size="work">{secret && <Versions secret={secret} onClose={() => onOpenChange(false)} />}</DialogContent>
    </Dialog>
  )
}

function Versions({ secret: opened, onClose }: { secret: Secret; onClose: () => void }) {
  const [secret] = useState(opened)
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })

  useEffect(() => {
    listAllSecretVersions(secret.id).then(
      (versions) => setLoaded({ status: 'ready', versions: [...versions].sort((a, b) => b.version - a.version) }),
      () => setLoaded({ status: 'error' }),
    )
  }, [secret.id])

  return (
    <div className="grid gap-8">
      <DialogHeader>
        <DialogTitle>{secret.name}</DialogTitle>
        <DialogDescription>Each save with new values makes a version. Agents pin a version, so older ones stay readable by name.</DialogDescription>
      </DialogHeader>
      <DialogBody>
        {loaded.status === 'error' ? (
          <p className="text-meta text-danger">The versions could not be loaded.</p>
        ) : (
          <div className="flex flex-col">
            <DataListHeader columns={COLUMNS} labels={LABELS} />
            {loaded.status === 'loading' ? (
              <DataListSkeleton columns={COLUMNS} shape={[{ w: 24, h: 3 }, { w: 200, h: 3 }, { w: 60, h: 3 }]} rows={2} />
            ) : (
              loaded.versions.map((version) => (
                <DataListRow key={version.id} columns={COLUMNS}>
                  <DataListCell numeric>
                    {version.version}
                    {version.id === secret.currentVersion.id && <span className="pl-2 text-fg-muted">current</span>}
                  </DataListCell>
                  <DataListCell mono title={version.keys.join(', ')}>
                    {version.keys.join(', ')}
                  </DataListCell>
                  <DataListCell title={absoluteAge(version.createdAt) ?? undefined}>{relativeAge(version.createdAt)}</DataListCell>
                </DataListRow>
              ))
            )}
          </div>
        )}
      </DialogBody>
      <DialogFooter>
        <Button type="button" variant="outline" onClick={onClose}>
          Close
        </Button>
      </DialogFooter>
    </div>
  )
}
