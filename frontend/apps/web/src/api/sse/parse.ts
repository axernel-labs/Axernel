export type SseFrame = { id?: string; event?: string; data: string }

/**
 * Incremental SSE frame parser: `push` a decoded text chunk, get back every
 * frame the blank line(s) in it complete. A partial line at the end of a
 * chunk is buffered and completed by the next push, so a frame split across
 * two `fetch` reads is never dropped or duplicated.
 *
 * Byte-to-text decoding (multi-byte UTF-8 characters split across chunks) is
 * the caller's job via `TextDecoder({ stream: true })`, the platform's own
 * streaming-safe decoder; this parser only ever sees whole characters.
 */
export function createSseFrameParser() {
  let buffer = ''
  let id: string | undefined
  let event: string | undefined
  let data: string[] = []
  let sawField = false

  function reset() {
    id = undefined
    event = undefined
    data = []
    sawField = false
  }

  function push(chunk: string): SseFrame[] {
    buffer += chunk
    const frames: SseFrame[] = []
    let newlineIndex: number
    while ((newlineIndex = buffer.indexOf('\n')) !== -1) {
      const rawLine = buffer.slice(0, newlineIndex)
      buffer = buffer.slice(newlineIndex + 1)
      const line = rawLine.endsWith('\r') ? rawLine.slice(0, -1) : rawLine

      if (line === '') {
        if (sawField) frames.push({ id, event, data: data.join('\n') })
        reset()
        continue
      }
      if (line.startsWith(':')) continue // comment / heartbeat

      const colon = line.indexOf(':')
      const field = colon === -1 ? line : line.slice(0, colon)
      let value = colon === -1 ? '' : line.slice(colon + 1)
      if (value.startsWith(' ')) value = value.slice(1)

      if (field === 'data') data.push(value)
      else if (field === 'id') id = value
      else if (field === 'event') event = value
      else continue // retry: and any other field is unused here
      sawField = true
    }
    return frames
  }

  return { push }
}
