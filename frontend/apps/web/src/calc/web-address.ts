const WEB_PROTOCOLS = ['http:', 'https:']

/** Whether `url` is an http or https address, the only kind a link from the
 *  platform may open: a `javascript:` or `data:` one would run in this page. */
export function isWebAddress(url: string): boolean {
  try {
    return WEB_PROTOCOLS.includes(new URL(url).protocol)
  } catch {
    return false
  }
}
