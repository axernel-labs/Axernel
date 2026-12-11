// @vitest-environment jsdom
import { http, HttpResponse } from 'msw'
import { setupServer } from 'msw/node'
import { afterAll, afterEach, beforeAll, describe, expect, it } from 'vitest'
import { createRun } from './runs'
import { setCurrentProjectId } from './scope'

const server = setupServer()
beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
afterEach(() => server.resetHandlers())
afterAll(() => server.close())

describe('starting a run', () => {
  it("starts the run in the session's project after the tab switched to another", async () => {
    const reached: string[] = []
    server.use(
      http.post('*/api/v1/projects/:projectId/sessions/:sessionId/runs', ({ params }) => {
        reached.push(params.projectId as string)
        return HttpResponse.json({ id: 'run-1' }, { status: 201 })
      }),
    )
    setCurrentProjectId('project-b')

    await createRun({ projectId: 'project-a', sessionId: 'session-1' }, { input: { data: {} } }, 'key-1')

    expect(reached).toEqual(['project-a'])
  })
})
