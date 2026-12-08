import { fileContentPath, type FileOwner, type PlatformFile } from '@/api/files'
import { formatBytes } from '@/calc/format-bytes'
import { absoluteAge, DataListActions, DataListCell, DataListHeader, DataListName, DataListRow, DataListSkeleton, EmptyState, relativeAge, type SkeletonBar } from '@/components/branded'
import { DownloadLink } from '@/components/shared/download-link'
import { Button } from '@/components/ui/button'

export type FileListStatus = 'loading' | 'ready' | 'error'

const COLUMNS = 'minmax(180px,420px) minmax(120px,200px) 90px 120px 100px minmax(100px,1fr)'
const LABELS = ['Name', 'Type', 'Size', 'SHA-256', 'Uploaded', '']

const SKELETON_SHAPE: SkeletonBar[] = [{ w: 160, h: 4 }, { w: 100, h: 3 }, { w: 50, h: 3 }, { w: 80, h: 3 }, { w: 60, h: 3 }, null]

const HASH_PREFIX = 12

const EMPTY_DESCRIPTION: Record<FileOwner, string> = {
  project: 'Upload a file to attach it to a session or a run. Files cannot be changed once uploaded.',
  organisation: 'Organisation files are shared by every project, such as a skill bundle archive. Files cannot be changed once uploaded.',
}

export function FileList({
  owner,
  status,
  files,
  onOpen,
  onUpload,
  onReload,
}: {
  owner: FileOwner
  status: FileListStatus
  files: PlatformFile[]
  onOpen: (file: PlatformFile) => void
  onUpload: () => void
  onReload: () => void
}) {
  if (status === 'error') {
    return <EmptyState title="Files could not be loaded" action={<Button variant="outline" onClick={onReload}>Try again</Button>} />
  }

  if (status === 'loading') {
    return (
      <div className="flex flex-col">
        <DataListHeader columns={COLUMNS} labels={LABELS} />
        <DataListSkeleton columns={COLUMNS} shape={SKELETON_SHAPE} rows={3} />
      </div>
    )
  }

  if (files.length === 0) {
    return <EmptyState title="No files yet" description={EMPTY_DESCRIPTION[owner]} action={<Button variant="outline" onClick={onUpload}>Upload file</Button>} />
  }

  return (
    <div className="flex flex-col">
      <DataListHeader columns={COLUMNS} labels={LABELS} />
      {files.map((file) => (
        <DataListRow key={file.id} columns={COLUMNS} onActivate={() => onOpen(file)} label={file.name}>
          <DataListName name={file.name} mono={false} />
          <DataListCell mono title={file.mediaType}>
            {file.mediaType}
          </DataListCell>
          <DataListCell numeric title={`${file.sizeBytes.toLocaleString('en-US')} bytes`}>
            {formatBytes(file.sizeBytes)}
          </DataListCell>
          <DataListCell mono title={file.sha256}>
            {file.sha256.slice(0, HASH_PREFIX)}
          </DataListCell>
          <DataListCell title={absoluteAge(file.createdAt) ?? undefined}>{relativeAge(file.createdAt)}</DataListCell>
          <DataListActions className="opacity-100">
            <Button variant="ghost" size="sm" asChild>
              <DownloadLink href={fileContentPath(owner, file.id)} download={file.name}>
                Download
              </DownloadLink>
            </Button>
          </DataListActions>
        </DataListRow>
      ))}
    </div>
  )
}
