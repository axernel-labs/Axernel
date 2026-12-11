import { http, HttpResponse, type HttpHandler } from 'msw'
import type { components } from '@/api/contract'
import { found, newId, NOW, now, pageOf, PREVIEW_ORG_ID, PREVIEW_PROJECT_ID } from '../respond'

type PlatformFile = components['schemas']['File']

export const previewProjectFiles = (): PlatformFile[] => [
  {
    id: 'd4e5f6a7-b8c9-4d0e-9f1a-3b4c5d6e7f22', orgId: PREVIEW_ORG_ID, projectId: PREVIEW_PROJECT_ID, name: 'changelog.md',
    mediaType: 'text/markdown', sizeBytes: 2048, sha256: '0'.repeat(64), createdAt: NOW,
  },
]

export const previewOrganisationFiles = (): PlatformFile[] => [
  { id: 'e5f6a7b8-c9d0-4e1f-8a2b-4c5d6e7f8a23', orgId: PREVIEW_ORG_ID, name: 'writing-skill.zip', mediaType: 'application/zip', sizeBytes: 8192, sha256: '1'.repeat(64), createdAt: NOW },
]

/** One set of handlers per owner: the project's files and the organisation's. */
function ownerHandlers(base: string, files: PlatformFile[], projectId?: string): HttpHandler[] {
  return [
    http.get(base, ({ request }) => pageOf(files, request)),
    http.post(base, async ({ request }) => {
      const upload = (await request.formData()).get('file') as File
      const file: PlatformFile = {
        id: newId(), orgId: PREVIEW_ORG_ID, projectId, name: upload.name, mediaType: upload.type || 'application/octet-stream',
        sizeBytes: upload.size, sha256: '2'.repeat(64), createdAt: now(),
      }
      files.push(file)
      return HttpResponse.json(file, { status: 201 })
    }),
    http.get(`${base}/:fileId`, ({ params }) => found(files, params.fileId)),
    http.get(`${base}/:fileId/content`, () => new HttpResponse('preview file content', { headers: { 'Content-Type': 'text/plain' } })),
  ]
}

export function fileHandlers(projectFiles = previewProjectFiles(), organisationFiles = previewOrganisationFiles()): HttpHandler[] {
  return [
    ...ownerHandlers('/api/v1/projects/:projectId/files', projectFiles, PREVIEW_PROJECT_ID),
    ...ownerHandlers('/api/v1/organisations/:orgId/files', organisationFiles),
  ]
}
