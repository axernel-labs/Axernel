// @vitest-environment jsdom
import { http, HttpResponse } from 'msw'
import { setupServer } from 'msw/node'
import { afterAll, afterEach, beforeAll, describe, expect, it } from 'vitest'
import { streamEvents } from './stream'

const EVENTS = '*/api/v1/projects/p/sessions/s/runs/r/events'

const server = setupServer()
beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
afterEach(() => server.resetHandlers())
afterAll(() => server.close())

const sse = (body: string) => new HttpResponse(body, { headers: { 'Content-Type': 'text/event-stream' } })

function collect() {
  const records: { record: unknown; frameId?: string }[] = []
  return { records, onRecord: (record: unknown, frameId?: string) => records.push({ record, frameId }) }
}

describe('streamEvents', () => {
  it('hands over every record with its frame id and stops at stream.end', async () => {
    server.use(http.get(EVENTS, () => sse('id: c:1\nevent: execution.started\ndata: {"sequence":1}\n\nevent: stream.end\ndata: {}\n\nid: c:2\ndata: {"sequence":2}\n\n')))
    const { records, onRecord } = collect()

    const stop = await streamEvents('/api/v1/projects/p/sessions/s/runs/r/events', { signal: new AbortController().signal, onRecord })

    expect(records).toEqual([{ record: { sequence: 1 }, frameId: 'c:1' }])
    expect(stop).toBe('ended')
  })

  it('says the connection closed when it ends without stream.end', async () => {
    server.use(http.get(EVENTS, () => sse('id: c:1\ndata: {"sequence":1}\n\n')))
    const { records, onRecord } = collect()

    const stop = await streamEvents('/api/v1/projects/p/sessions/s/runs/r/events', { signal: new AbortController().signal, onRecord })

    expect(records).toHaveLength(1)
    expect(stop).toBe('closed')
  })

  it('raises the platform error a stream.error frame carries', async () => {
    server.use(http.get(EVENTS, () => sse('event: stream.error\ndata: {"code":"stream_source_lost","message":"Gone"}\n\n')))

    await expect(
      streamEvents('/api/v1/projects/p/sessions/s/runs/r/events', { signal: new AbortController().signal, onRecord: () => {} }),
    ).rejects.toMatchObject({ code: 'stream_source_lost', message: 'Gone' })
  })

  it('sends the resume cursor as Last-Event-ID', async () => {
    let cursor: string | null = null
    server.use(http.get(EVENTS, ({ request }) => {
      cursor = request.headers.get('Last-Event-ID')
      return sse('event: stream.end\ndata: {}\n\n')
    }))

    await streamEvents('/api/v1/projects/p/sessions/s/runs/r/events', { lastEventId: 'c:7', signal: new AbortController().signal, onRecord: () => {} })

    expect(cursor).toBe('c:7')
  })
})
