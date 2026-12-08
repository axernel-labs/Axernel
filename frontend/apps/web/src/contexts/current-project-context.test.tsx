// @vitest-environment jsdom
import { useEffect } from 'react'
import { cleanup, render, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { setupServer } from 'msw/node'
import { MemoryRouter } from 'react-router-dom'
import { afterAll, afterEach, beforeAll, beforeEach, expect, test } from 'vitest'
import { getCurrentProjectId, setCurrentOrganisationId, setCurrentProjectId } from '@/api/scope'
import { ProjectGate } from '@/components/project-gate'
import { CurrentProjectProvider } from './current-project-context'

const server = setupServer(
  http.get('*/api/v1/organisations/org-1/projects', () =>
    HttpResponse.json({ items: [{ id: 'project-1', orgId: 'org-1', name: 'Default', createdAt: '', updatedAt: '' }], total: 1, page: 1, pageSize: 100, totalPages: 1 }),
  ),
)
beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
afterAll(() => server.close())

beforeEach(() => {
  localStorage.clear()
  setCurrentOrganisationId('org-1')
})
afterEach(cleanup)

test('a gated screen mounts only once the API layer can read the project', async () => {
  const seenAtMount: (string | null)[] = []
  function Screen() {
    useEffect(() => { seenAtMount.push(getCurrentProjectId()) }, [])
    return null
  }
  render(
    <MemoryRouter>
      <CurrentProjectProvider>
        <ProjectGate><Screen /></ProjectGate>
      </CurrentProjectProvider>
    </MemoryRouter>,
  )
  await waitFor(() => expect(seenAtMount.length).toBeGreaterThan(0))
  expect(seenAtMount[0]).toBe('project-1')
})

test('a project chosen in another tab does not move this tab', () => {
  setCurrentProjectId('project-1')

  localStorage.setItem('axernel.currentProject', 'project-2')

  expect(getCurrentProjectId()).toBe('project-1')
})

test('the project chosen here becomes the default for the next tab', () => {
  setCurrentProjectId('project-2')

  expect(localStorage.getItem('axernel.currentProject')).toBe('project-2')
})
