// Consent finishes in a tab of its own, which has no other way to reach the
// tab that asked for it.
const CHANNEL = 'axernel-mcp-consent'

export function announceConsentGranted() {
  const channel = new BroadcastChannel(CHANNEL)
  channel.postMessage(null)
  channel.close()
}

/** Calls `listener` when a tab of this console lands on a granted consent.
 *  Returns what stops it. */
export function onConsentGranted(listener: () => void): () => void {
  const channel = new BroadcastChannel(CHANNEL)
  channel.onmessage = listener
  return () => channel.close()
}
