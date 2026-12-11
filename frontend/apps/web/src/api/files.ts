import { APIErrorCode, type components } from './contract'
import { platformFetch } from './client'
import { fetchAllPages, MAX_PAGE_SIZE, pageQuery, type Page } from './pagination'
import { withRefusals } from './refusals'
import { organisationPath, projectPath, seg } from './scope'

// The DOM's `File` is what an upload takes, so the schema's is renamed.
export type PlatformFile = components['schemas']['File']

/**
 * Files belong to the current project (run attachments) or to the current
 * organisation (skill bundle archives). One set of calls, told which.
 */
export type FileOwner = 'project' | 'organisation'

function filesPath(owner: FileOwner): string {
  return `${owner === 'project' ? projectPath() : organisationPath()}/files`
}

/** Oldest first, the API's own order. */
export async function listFiles(owner: FileOwner, page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<PlatformFile>> {
  return platformFetch<Page<PlatformFile>>(`${filesPath(owner)}?${pageQuery(page, pageSize)}`)
}

export function listAllFiles(owner: FileOwner): Promise<PlatformFile[]> {
  return fetchAllPages((page, pageSize) => listFiles(owner, page, pageSize))
}

/** Multipart upload of one file. A file over the platform's limit (128 MiB
 *  by default) is refused in words a person can act on. */
export async function uploadFile(owner: FileOwner, file: File): Promise<PlatformFile> {
  const body = new FormData()
  body.append('file', file)
  return withRefusals(platformFetch<PlatformFile>(filesPath(owner), { method: 'POST', body }), {
    [APIErrorCode.file_too_large]: (message) => `This file is larger than the platform accepts. ${message}`,
  })
}

/** Same-origin cookies authorise it, so a download is a plain link. */
export function fileContentPath(owner: FileOwner, fileId: string): string {
  return `${filesPath(owner)}/${seg(fileId)}/content`
}
