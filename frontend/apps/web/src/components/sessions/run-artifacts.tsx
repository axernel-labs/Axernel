import { useState } from 'react'
import {
  ArrowRight, ChevronRight, Download, FileArchive, FileAudio, FileCode2, FileImage,
  FileJson, FileSpreadsheet, FileText, FileVideo, Folder, FolderOpen, type LucideIcon,
} from 'lucide-react'
import { defaultStyles, type FileIconProps, type IconType } from 'react-file-icon'
import { artifactContentPath } from '@/api/artifacts'
import { runArtifactsZipPath, type Run, type RunArtifact } from '@/api/runs'
import { countOf } from '@/calc/count-of'
import { formatBytes } from '@/calc/format-bytes'
import { artifactFolderEntries, artifactPreview, searchArtifacts } from '@/calc/run-artifacts'
import { SearchField } from '@/components/branded'
import { DownloadLink } from '@/components/shared/download-link'
import { Pagination } from '@/components/shared/pagination'
import { Button } from '@/components/ui/button'
import { Drawer, DrawerActions, DrawerBody, DrawerContent, DrawerFooter, DrawerHeader, DrawerTrigger } from '@/components/ui/drawer'

const PAGE_SIZE = 25

export function RunArtifacts({ run }: { run: Run }) {
  const published = run.status.artifacts ?? []
  if (published.length === 0) return null

  const preview = artifactPreview(published)
  const totalSize = formatBytes(preview.totalBytes)
  const artifactCount = countOf(published.length, 'artifact')
  const fileCount = countOf(published.length, 'file')
  const zipLink = (
    <DownloadLink href={runArtifactsZipPath(run.sessionId, run.id)} download>
      <FileArchive aria-hidden="true" />
      Download as ZIP
    </DownloadLink>
  )

  return (
    <section aria-label="Artifacts" className="flex flex-col gap-2">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <span className="text-meta text-fg-muted">
          <span className="font-medium text-foreground">{artifactCount}</span> · {totalSize}
        </span>
        <Button asChild variant="ghost" size="sm">{zipLink}</Button>
      </div>
      <ul className="flex flex-col gap-1.5">
        {preview.files.map(({ name, artifactId, relativePath, sizeBytes }) => (
          <li key={artifactId} className="flex items-center gap-2 rounded-md bg-[var(--well)] px-3.5 py-2.5 text-meta">
            <ArtifactIcon relativePath={relativePath} className="h-3.5 w-3.5 flex-none text-fg-muted" />
            <span className="min-w-0 truncate font-mono font-medium text-foreground" title={relativePath}>{name}</span>
            <span className="flex-none text-fg-muted">{formatBytes(sizeBytes)}</span>
            <DownloadLink
              href={artifactContentPath(artifactId)}
              download
              aria-label={`Download ${relativePath}`}
              className="ml-auto flex flex-none items-center gap-1 text-foreground underline decoration-border-strong underline-offset-4 hover:decoration-foreground"
            >
              <Download aria-hidden="true" className="h-3.5 w-3.5" />
              <span className="hidden sm:inline">Download</span>
            </DownloadLink>
          </li>
        ))}
      </ul>
      {preview.hasMore && (
        <Drawer>
          <DrawerTrigger asChild>
            <Button size="sm" variant="ghost" className="-ml-2.5 self-start">
              View all {artifactCount} <ArrowRight aria-hidden="true" />
            </Button>
          </DrawerTrigger>
          <DrawerContent size="work">
            <DrawerHeader title="Artifacts" description={`${fileCount} · ${totalSize}`} />
            <ArtifactBrowser files={published} />
            <DrawerFooter>
              <DrawerActions leading={<span className="text-meta text-fg-muted">Includes all {fileCount}</span>}>
                <Button asChild>{zipLink}</Button>
              </DrawerActions>
            </DrawerFooter>
          </DrawerContent>
        </Drawer>
      )}
    </section>
  )
}

function ArtifactBrowser({ files }: { files: RunArtifact[] }) {
  const [folder, setFolder] = useState<string[]>([])
  const [search, setSearch] = useState('')
  const [page, setPage] = useState(1)
  const query = search.trim()
  const entries = query ? searchArtifacts(files, query) : artifactFolderEntries(files, folder)
  const totalPages = Math.ceil(entries.length / PAGE_SIZE)
  const start = (page - 1) * PAGE_SIZE
  const rows = entries.slice(start, start + PAGE_SIZE)

  function openFolder(path: string[]) {
    setFolder(path)
    setPage(1)
  }

  function changeSearch(value: string) {
    setSearch(value)
    setPage(1)
  }

  return (
    <DrawerBody className="gap-0 overflow-hidden">
      <SearchField
        label="Search all artifacts"
        placeholder="Search all files by name or path"
        value={search}
        onChange={changeSearch}
        className="mb-4"
      />
      {query ? (
        <p role="status" className="pb-3 text-body">
          {countOf(entries.length, 'result')} <span className="text-fg-muted">in all files</span>
        </p>
      ) : (
        <FolderBreadcrumbs folder={folder} onOpen={openFolder} />
      )}
      {query && entries.length === 0 && (
        <div className="py-14 text-center text-body">
          <p className="mb-1 font-medium">No matching files</p>
          <p className="mb-3 text-fg-muted">Try a different filename or folder.</p>
          <Button variant="outline" size="sm" onClick={() => changeSearch('')}>Clear search</Button>
        </div>
      )}
      <ul key={`${folder.join('/')}/${page}/${query}`} className="min-h-0 flex-1 divide-y divide-border-subtle overflow-y-auto">
        {rows.map((entry) => 'fileCount' in entry ? (
          <li key={`${entry.name}/`}>
            <button
              type="button"
              className="focus-ring-edge flex min-h-13 w-full items-center gap-3 px-1.5 text-body hover:bg-[var(--wash-hover)]"
              onClick={() => openFolder([...folder, entry.name])}
            >
              <Folder aria-hidden="true" className="size-4 shrink-0 fill-muted text-fg-muted" />
              <span className="flex-1 truncate text-left font-medium">{entry.name}</span>
              <span className="shrink-0 text-meta text-fg-muted">{countOf(entry.fileCount, 'file')}</span>
              <ChevronRight aria-hidden="true" className="mx-2 size-4 shrink-0 text-fg-muted" />
            </button>
          </li>
        ) : (
          <ArtifactFileRow key={entry.artifactId} file={entry} showParent={Boolean(query)} />
        ))}
      </ul>
      <Pagination page={page} totalPages={totalPages} onPageChange={setPage} />
    </DrawerBody>
  )
}

function FolderBreadcrumbs({ folder, onOpen }: { folder: string[]; onOpen: (path: string[]) => void }) {
  return (
    <nav aria-label="Artifact folders" className="flex flex-wrap items-center gap-1 pb-3 text-body">
      <FolderOpen aria-hidden="true" className="mr-1 size-4 text-fg-muted" />
      {['All files', ...folder].map((name, index) => (
        <span key={index} className="flex min-w-0 items-center gap-1">
          {index > 0 && <ChevronRight aria-hidden="true" className="size-3.5 text-fg-muted" />}
          {index === folder.length ? (
            <span aria-current="page" className="truncate font-medium">{name}</span>
          ) : (
            <button type="button" className="truncate text-fg-muted hover:underline" onClick={() => onOpen(folder.slice(0, index))}>
              {name}
            </button>
          )}
        </span>
      ))}
    </nav>
  )
}

function ArtifactFileRow({ file, showParent }: { file: RunArtifact; showParent: boolean }) {
  const { artifactId, relativePath, sizeBytes } = file
  const nameStart = relativePath.lastIndexOf('/') + 1
  const name = relativePath.slice(nameStart)
  const parent = relativePath.slice(0, nameStart) || 'All files'

  return (
    <li className="flex min-h-13 items-center gap-3 px-1.5 text-meta">
      <ArtifactIcon relativePath={relativePath} className="size-4 shrink-0 text-fg-muted" />
      <div className="min-w-0 flex-1" title={relativePath}>
        <p className="truncate font-mono font-medium">{name}</p>
        {showParent && <p className="truncate text-fg-muted">{parent}</p>}
      </div>
      <span className="shrink-0 text-fg-muted">{formatBytes(sizeBytes)}</span>
      <Button asChild variant="ghost" size="icon-sm">
        <DownloadLink href={artifactContentPath(artifactId)} download aria-label={`Download ${relativePath}`}>
          <Download aria-hidden="true" />
        </DownloadLink>
      </Button>
    </li>
  )
}

const fileStyles: Record<string, FileIconProps> = {
  ...defaultStyles,
  go: { type: 'code' },
  tsx: { type: 'code' },
  yaml: { type: 'code' },
  webp: { type: 'image' },
}

const iconsByType: Partial<Record<IconType, LucideIcon>> = {
  audio: FileAudio,
  code: FileCode2,
  compressed: FileArchive,
  image: FileImage,
  spreadsheet: FileSpreadsheet,
  vector: FileImage,
  video: FileVideo,
}

function ArtifactIcon({ relativePath, className }: { relativePath: string; className: string }) {
  const extension = relativePath.match(/\.([a-z0-9]+)$/i)?.[1].toLowerCase() ?? ''
  const type = fileStyles[extension]?.type ?? 'document'
  const Icon = extension === 'json' ? FileJson : iconsByType[type] ?? FileText

  return <Icon aria-hidden="true" className={className} />
}
