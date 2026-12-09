// @vitest-environment jsdom
import { setupServer } from 'msw/node'
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest'
import { computeProviderHandlers, previewComputeProviders } from '@/preview/handlers/compute-providers'
import { PREVIEW_ORG_ID } from '@/preview/respond'
import { ComputeProviderType } from './contract'
import { createComputeProvider, listAllComputeProviders } from './compute-providers'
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
  it('lists existing and newly created providers from the organisation', async () => {
    expect(await names()).toEqual(['Local Docker'])
    await createComputeProvider({
      name: 'Team Docker',
      type: ComputeProviderType.docker,
      preloadImages: false,
      configuration: { docker: { host: 'unix:///var/run/docker.sock' } },
    })
    expect(await names()).toEqual(['Local Docker', 'Team Docker'])
  })
})
