import type { RunArtifact } from '@/api/runs'

const PREVIEW_LIMIT = 5

export function artifactPreview(artifacts: RunArtifact[]) {
  return {
    files: artifacts.slice(0, PREVIEW_LIMIT),
    hasMore: artifacts.length > PREVIEW_LIMIT,
    totalBytes: artifacts.reduce((sum, file) => sum + file.sizeBytes, 0),
  }
}

export function artifactFolderEntries(files: RunArtifact[], folder: string[]) {
  const prefix = folder.length ? folder.join('/') + '/' : ''
  const counts = new Map<string, number>()
  const children: RunArtifact[] = []

  for (const file of files) {
    if (!file.relativePath.startsWith(prefix)) continue
    const path = file.relativePath.slice(prefix.length)
    if (path.includes('/')) {
      const [name] = path.split('/')
      counts.set(name, (counts.get(name) ?? 0) + 1)
    } else {
      children.push(file)
    }
  }

  const folders = Array.from(counts, ([name, fileCount]) => ({ name, fileCount }))
  folders.sort((a, b) => a.name.localeCompare(b.name))
  children.sort((a, b) => a.relativePath.localeCompare(b.relativePath))
  return [...folders, ...children]
}

export function searchArtifacts(files: RunArtifact[], query: string) {
  const term = query.toLowerCase()
  return files
    .filter((file) => file.relativePath.toLowerCase().includes(term))
    .sort((a, b) => a.relativePath.localeCompare(b.relativePath))
}
