// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { setupServer } from 'msw/node'
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest'
import { setCurrentOrganisationId } from '@/api/scope'
import { computeProviderHandlers, previewComputeProviders } from '@/preview/handlers/compute-providers'
import { PREVIEW_COMPUTE_PROVIDER_ID, PREVIEW_ORG_ID, PREVIEW_PLATFORM_COMPUTE_PROVIDER_ID } from '@/preview/respond'
import { ComputeProviderDrawer } from './compute-provider-drawer'

const server = setupServer()
beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
beforeEach(() => {
  localStorage.clear()
  setCurrentOrganisationId(PREVIEW_ORG_ID)
  server.use(...computeProviderHandlers(previewComputeProviders()))
})
afterEach(() => {
  server.resetHandlers()
  cleanup()
})
afterAll(() => server.close())

function renderDrawer(providerId: string) {
  render(
    <ComputeProviderDrawer
      providerId={providerId}
      revision={0}
      onClose={() => {}}
      onRename={() => {}}
      onChangeCredentials={() => {}}
    />,
  )
}

describe('the compute provider drawer', () => {
  it('reads a platform provider without offering to change it', async () => {
    renderDrawer(PREVIEW_PLATFORM_COMPUTE_PROVIDER_ID)

    expect(await screen.findByText('Built-in Docker')).toBeInTheDocument()
    expect(screen.getByText('Platform')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Rename' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Change credentials' })).not.toBeInTheDocument()
  })

  it("keeps an organisation provider's own actions", async () => {
    renderDrawer(PREVIEW_COMPUTE_PROVIDER_ID)

    expect(await screen.findByText('Local Docker')).toBeInTheDocument()
    expect(screen.getByText('Organisation')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Rename' })).toBeInTheDocument()
  })
})
