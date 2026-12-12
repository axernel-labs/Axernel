// @vitest-environment jsdom
import { http } from 'msw'
import { setupServer } from 'msw/node'
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest'
import { computeProviderHandlers, previewComputeProviders } from '@/preview/handlers/compute-providers'
import { PREVIEW_COMPUTE_PROVIDER_ID, PREVIEW_ORG_ID, refused } from '@/preview/respond'
import { APIErrorCode, ComputeProviderType } from './contract'
import { createComputeProvider, listAllComputeProviders, renameComputeProvider } from './compute-providers'
import { setCurrentOrganisationId } from './scope'

const server = setupServer()
beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
beforeEach(() => {
  localStorage.clear()
  setCurrentOrganisationId(PREVIEW_ORG_ID)
  server.use(...computeProviderHandlers(previewComputeProviders()))
})
afterEach(() => server.resetHandlers())
afterAll(() => server.close())

const names = async () => (await listAllComputeProviders()).map((provider) => provider.name)

describe('compute provider list', () => {
  it("lists the platform's providers alongside the organisation's own", async () => {
    expect(await names()).toEqual(['Built-in Docker', 'Local Docker'])
  })

  it('lists a provider created for the organisation', async () => {
    await createComputeProvider({
      name: 'Team Docker',
      type: ComputeProviderType.docker,
      preloadImages: false,
      configuration: { docker: { host: 'unix:///var/run/docker.sock' } },
    })
    expect(await names()).toEqual(['Built-in Docker', 'Local Docker', 'Team Docker'])
  })
})

describe('compute provider rename', () => {
  it('explains a name the platform says is taken', async () => {
    server.use(http.put('*/compute-providers/:providerId', () => refused(409, APIErrorCode.already_exists, 'Resource already exists.')))

    await expect(renameComputeProvider(PREVIEW_COMPUTE_PROVIDER_ID, 'Team Docker')).rejects.toThrow(
      'A compute provider named Team Docker already exists in this organisation. Pick another name.',
    )
  })
})
