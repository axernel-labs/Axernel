import { useState } from 'react'
import { fileContentPath, type FileOwner, type PlatformFile } from '@/api/files'
import { formatBytes } from '@/calc/format-bytes'
import { CopyWell } from '@/components/shared/copy-well'
import { absoluteAge, DetailList, DetailRow } from '@/components/branded'
import { DownloadLink } from '@/components/shared/download-link'
import { Button } from '@/components/ui/button'
import { Dialog, DialogBody, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'

const OWNER_LABEL: Record<FileOwner, string> = { project: 'This project', organisation: 'The organisation' }

/** One file's metadata, with the way to download it. Files are immutable, so there is nothing to edit. */
export function FileDetailsDialog({ owner, file, onOpenChange }: { owner: FileOwner; file: PlatformFile | null; onOpenChange: (open: boolean) => void }) {
  return (
    <Dialog open={file !== null} onOpenChange={onOpenChange}>
      <DialogContent size="form">{file && <Details owner={owner} file={file} onClose={() => onOpenChange(false)} />}</DialogContent>
    </Dialog>
  )
}

function Details({ owner, file: opened, onClose }: { owner: FileOwner; file: PlatformFile; onClose: () => void }) {
  const [file] = useState(opened)
  return (
    <div className="grid gap-8">
      <DialogHeader>
        <DialogTitle className="truncate">{file.name}</DialogTitle>
      </DialogHeader>
      <DialogBody>
        <DetailList>
          <DetailRow label="Media type">
            <span className="truncate font-mono text-meta">{file.mediaType}</span>
          </DetailRow>
          <DetailRow label="Size" title={`${file.sizeBytes.toLocaleString('en-US')} bytes`}>
            {`${formatBytes(file.sizeBytes)} (${file.sizeBytes.toLocaleString('en-US')} bytes)`}
          </DetailRow>
          <DetailRow label="Uploaded" title={absoluteAge(file.createdAt) ?? undefined}>
            {absoluteAge(file.createdAt) ?? file.createdAt}
          </DetailRow>
          <DetailRow label="Belongs to">{OWNER_LABEL[owner]}</DetailRow>
        </DetailList>
        <div className="grid gap-1">
          <span className="text-body text-fg-muted">SHA-256</span>
          <CopyWell value={file.sha256} label="SHA-256" />
        </div>
        <div className="grid gap-1">
          <span className="text-body text-fg-muted">File id</span>
          <CopyWell value={file.id} label="file id" />
        </div>
      </DialogBody>
      <DialogFooter>
        <Button type="button" variant="outline" onClick={onClose}>
          Close
        </Button>
        <Button asChild>
          <DownloadLink href={fileContentPath(owner, file.id)} download={file.name}>
            Download
          </DownloadLink>
        </Button>
      </DialogFooter>
    </div>
  )
}
