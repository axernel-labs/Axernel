import { fileContentPath, type FileOwner, type PlatformFile } from '@/api/files'
import { formatBytes } from '@/calc/format-bytes'
import { absoluteAge, DataListCell, DataListHeader, DataListName, DataListSkeleton, EmptyState, DetailRow, relativeAge, SearchField, type SkeletonBar } from '@/components/branded'
import { CopyWell } from '@/components/shared/copy-well'
import { DownloadLink } from '@/components/shared/download-link'
import { ExpandableRow } from '@/components/shared/expandable-row'
import { Pagination } from '@/components/shared/pagination'
import { Button } from '@/components/ui/button'
import { useFinder } from '@/hooks/use-finder'

export type FileListStatus = 'loading' | 'ready' | 'error'

const COLUMNS = 'minmax(0,1.6fr) minmax(0,1fr) 110px 110px'
const LABELS = ['File', 'Type', 'Size', 'Uploaded']

const SKELETON_SHAPE: SkeletonBar[] = [{ w: 160, h: 4 }, { w: 100, h: 3 }, { w: 50, h: 3 }, { w: 60, h: 3 }]

const EMPTY_DESCRIPTION: Record<FileOwner, string> = {
  project: 'Upload a file to attach it to a session or a run. Files cannot be changed once uploaded.',
  organisation: 'Organisation files are shared by every project, such as a skill archive. Files cannot be changed once uploaded.',
}

export function FileList({
  owner,
  status,
  files,
  onUpload,
  onReload,
}: {
  owner: FileOwner
  status: FileListStatus
  files: PlatformFile[]
  onUpload: () => void
  onReload: () => void
}) {
  const { rows, noMatch, search, pages } = useFinder(files, ({ name, mediaType }) => `${name} ${mediaType}`)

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
      <SearchField {...search} placeholder="Find a file" label="Find a file" className="mb-4 max-w-[320px]" />
      <DataListHeader columns={COLUMNS} labels={LABELS} />
      {rows.map((file) => (
        <ExpandableRow
          key={file.id}
          columns={COLUMNS}
          label={file.name}
          facts={
            <>
              <DetailRow label="Size">{`${formatBytes(file.sizeBytes)} (${file.sizeBytes.toLocaleString('en-US')} bytes)`}</DetailRow>
              <DetailRow label="Uploaded">{absoluteAge(file.createdAt)}</DetailRow>
              <DetailRow label="File ID">
                <CopyWell value={file.id} label="file ID" className="w-full" />
              </DetailRow>
              <DetailRow label="SHA-256">
                <CopyWell value={file.sha256} label="SHA-256" className="w-full" />
              </DetailRow>
            </>
          }
          actions={
            <Button asChild>
              <DownloadLink href={fileContentPath(owner, file.id)} download={file.name}>
                Download
              </DownloadLink>
            </Button>
          }
        >
          <DataListName name={file.name} mono={false} />
          <DataListCell mono title={file.mediaType}>
            {file.mediaType}
          </DataListCell>
          <DataListCell numeric>{formatBytes(file.sizeBytes)}</DataListCell>
          <DataListCell title={absoluteAge(file.createdAt) ?? undefined}>{relativeAge(file.createdAt)}</DataListCell>
        </ExpandableRow>
      ))}
      {noMatch && <p className="py-6 text-body text-fg-muted">No file matches.</p>}
      <Pagination {...pages} />
    </div>
  )
}
