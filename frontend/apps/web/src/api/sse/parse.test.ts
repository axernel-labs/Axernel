import { describe, expect, it } from 'vitest'
import { createSseFrameParser } from './parse'

describe('createSseFrameParser', () => {
  it('parses one frame with an id, event and single data line', () => {
    const parser = createSseFrameParser()
    const frames = parser.push('id: 1\nevent: run.status\ndata: {"a":1}\n\n')
    expect(frames).toEqual([{ id: '1', event: 'run.status', data: '{"a":1}' }])
  })

  it('joins multiple data lines with a newline, in order', () => {
    const parser = createSseFrameParser()
    const frames = parser.push('data: line one\ndata: line two\n\n')
    expect(frames).toEqual([{ id: undefined, event: undefined, data: 'line one\nline two' }])
  })

  it('dispatches a frame only at the blank line, buffering a partial chunk across two pushes', () => {
    const parser = createSseFrameParser()
    expect(parser.push('id: 1\ndata: {"a"')).toEqual([])
    expect(parser.push(':1}\n\n')).toEqual([{ id: '1', event: undefined, data: '{"a":1}' }])
  })

  it('splits mid-line across chunks, including a chunk boundary inside the field name', () => {
    const parser = createSseFrameParser()
    expect(parser.push('id: 1\nda')).toEqual([])
    expect(parser.push('ta: hello\n\n')).toEqual([{ id: '1', event: undefined, data: 'hello' }])
  })

  it('ignores a comment line (heartbeat)', () => {
    const parser = createSseFrameParser()
    const frames = parser.push(':heartbeat\ndata: still here\n\n')
    expect(frames).toEqual([{ id: undefined, event: undefined, data: 'still here' }])
  })

  it('returns multiple frames dispatched from one push', () => {
    const parser = createSseFrameParser()
    const frames = parser.push('data: one\n\ndata: two\n\n')
    expect(frames.map((f) => f.data)).toEqual(['one', 'two'])
  })

  it('resets id and event between frames so the next record does not inherit them', () => {
    const parser = createSseFrameParser()
    const frames = parser.push('id: 1\nevent: tool.activity\ndata: a\n\ndata: b\n\n')
    expect(frames).toEqual([
      { id: '1', event: 'tool.activity', data: 'a' },
      { id: undefined, event: undefined, data: 'b' },
    ])
  })

  it('handles CRLF line endings', () => {
    const parser = createSseFrameParser()
    const frames = parser.push('id: 1\r\ndata: hi\r\n\r\n')
    expect(frames).toEqual([{ id: '1', event: undefined, data: 'hi' }])
  })

  it('trims a single leading space after the colon but keeps the rest of the value', () => {
    const parser = createSseFrameParser()
    const frames = parser.push('data:  two spaces\n\n')
    expect(frames).toEqual([{ id: undefined, event: undefined, data: ' two spaces' }])
  })

  it('does not dispatch an empty record with no fields at all', () => {
    const parser = createSseFrameParser()
    const frames = parser.push('\n\n')
    expect(frames).toEqual([])
  })
})
