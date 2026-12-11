/** `14:03:27`. `en-GB` because a 12-hour clock is two glyphs wider and wraps a column. */
export function clockTime(timestamp: string): string {
  return new Date(timestamp).toLocaleTimeString('en-GB')
}
