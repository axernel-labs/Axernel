import { http, HttpResponse, type HttpHandler } from 'msw'
import { ArtifactStatusPhase, type components } from '@/api/contract'
import { found, NOW, PREVIEW_ARTIFACT_ID, PREVIEW_RUN_ID } from '../respond'

type Artifact = components['schemas']['Artifact']

export const previewArtifacts = (): Artifact[] => [
  {
    id: PREVIEW_ARTIFACT_ID, runId: PREVIEW_RUN_ID, name: 'notes', mediaType: 'text/markdown',
    status: { phase: ArtifactStatusPhase.Available, sizeBytes: 42, publishedAt: NOW }, createdAt: NOW,
  },
]

export function artifactHandlers(artifacts = previewArtifacts()): HttpHandler[] {
  const base = '/api/v1/projects/:projectId/artifacts/:artifactId'
  return [
    http.get(base, ({ params }) => found(artifacts, params.artifactId)),
    http.get(`${base}/content`, () => new HttpResponse('# Release 4.2\n\nOrganisation switching.\n', { headers: { 'Content-Type': 'text/markdown' } })),
  ]
}
