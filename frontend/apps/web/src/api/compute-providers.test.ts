// @vitest-environment jsdom
import { http, HttpResponse } from 'msw'
import { setupServer } from 'msw/node'
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest'
import { computeProviderHandlers, previewComputeProviders } from '@/preview/handlers/compute-providers'
import { PREVIEW_COMPUTE_PROVIDER_ID, PREVIEW_ORG_ID } from '@/preview/respond'
import { ComputeProviderType } from './contract'
import { createComputeProvider, forgetComputeProvider, listRememberedComputeProviders, lookUpComputeProvider } from './compute-providers'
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

const names = async () => (await listRememberedComputeProviders()).map((provider) => provider.name)

describe('remembered compute providers', () => {
  it('lists none before this browser has created or looked one up', async () => {
    expect(await names()).toEqual([])
  })

  it('lists the newest first, each read back from the platform', async () => {
    await lookUpComputeProvider(PREVIEW_COMPUTE_PROVIDER_ID)
    await createComputeProvider({ name: 'modal-prod', type: ComputeProviderType.modal, preloadImages: false, configuration: { modal: { appName: 'axernel' } } })

    expect(await names()).toEqual(['modal-prod', 'Local Docker'])
  })

  it('takes a removed provider off the list', async () => {
    await lookUpComputeProvider(PREVIEW_COMPUTE_PROVIDER_ID)
    forgetComputeProvider(PREVIEW_COMPUTE_PROVIDER_ID)

    expect(await names()).toEqual([])
  })

  it('forgets one the platform no longer has instead of failing the list', async () => {
    await lookUpComputeProvider(PREVIEW_COMPUTE_PROVIDER_ID)
    server.use(http.get('*/compute-providers/:providerId', () => HttpResponse.json({ code: 'not_found', message: 'Resource not found.' }, { status: 404 })))

    expect(await names()).toEqual([])
    server.resetHandlers()
    server.use(...computeProviderHandlers(previewComputeProviders()))
    expect(await names()).toEqual([])
  })

  it('says which id was not found on a look up', async () => {
    await expect(lookUpComputeProvider('00000000-0000-4000-8000-000000000000')).rejects.toThrow(
      'No compute provider in this organisation has the id 00000000-0000-4000-8000-000000000000',
    )
  })
})
