import { http, HttpResponse, type HttpHandler } from 'msw'
import { SkillBundleSourceType, type components } from '@/api/contract'
import { found, newId, notFound, NOW, now, pageOf, PREVIEW_ORG_ID } from '../respond'

type SkillBundle = components['schemas']['SkillBundle']
type CreateSkillBundleRequest = components['schemas']['CreateSkillBundleRequest']
type UpdateSkillBundleRequest = components['schemas']['UpdateSkillBundleRequest']

// An inline source is stored as a generated archive, named by file id.
const stored = (source: CreateSkillBundleRequest['source']) =>
  source.inline ? { type: source.type, inline: { fileId: newId() } } : { ...source, inline: undefined }

export const previewSkillBundles = (): SkillBundle[] => [
  {
    id: 'f6a7b8c9-d0e1-4f2a-9b3c-5d6e7f8a9b24', orgId: PREVIEW_ORG_ID, name: 'release-writing', description: 'House style for release notes.',
    currentVersion: {
      id: 'a7b8c9d0-e1f2-4a3b-8c4d-6e7f8a9b0c25', version: 1,
      source: { type: SkillBundleSourceType.github, github: { url: 'https://github.com/axernel/skills', ref: 'main', path: 'release-writing' } },
      createdAt: NOW,
    },
    createdAt: NOW, updatedAt: NOW,
  },
]

export function skillBundleHandlers(bundles = previewSkillBundles()): HttpHandler[] {
  const base = '/api/v1/organisations/:orgId/skill-bundles'
  const versions = new Map(bundles.map((bundle) => [bundle.id, [bundle.currentVersion]]))
  return [
    http.get(base, ({ request }) => pageOf(bundles, request)),
    http.post(base, async ({ params, request }) => {
      const input = (await request.json()) as CreateSkillBundleRequest
      const source = stored(input.source)
      const bundle: SkillBundle = {
        id: newId(), orgId: String(params.orgId), name: input.name, description: input.description ?? '',
        currentVersion: { id: newId(), version: 1, source, createdAt: now() }, createdAt: now(), updatedAt: now(),
      }
      bundles.push(bundle)
      versions.set(bundle.id, [bundle.currentVersion])
      return HttpResponse.json(bundle, { status: 201 })
    }),
    http.get(`${base}/:bundleId`, ({ params }) => found(bundles, params.bundleId)),
    http.get(`${base}/:bundleId/versions`, ({ params, request }) => {
      const saved = versions.get(String(params.bundleId))
      return saved ? pageOf(saved, request) : notFound()
    }),
    http.post(`${base}/:bundleId`, async ({ params, request }) => {
      const bundle = bundles.find((candidate) => candidate.id === params.bundleId)
      if (!bundle) return notFound()
      const input = (await request.json()) as UpdateSkillBundleRequest
      Object.assign(bundle, {
        description: input.description ?? '',
        currentVersion: { id: newId(), version: bundle.currentVersion.version + 1, source: stored(input.source), createdAt: now() },
        updatedAt: now(),
      })
      versions.get(bundle.id)!.push(bundle.currentVersion)
      return HttpResponse.json(bundle)
    }),
  ]
}
