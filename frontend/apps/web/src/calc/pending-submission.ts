/** A request on its way to the platform, with the idempotency key it carries. */
export type PendingSubmission = { key: string; body: string }

/**
 * The key a send carries. Retrying the same body keeps its key, so a retry
 * after a dropped answer returns the run the first try started instead of
 * starting a second. A changed body is a new request and gets a new key; the
 * platform refuses an old key with different input.
 */
export function submissionFor(pending: PendingSubmission | null, body: string, mintKey: () => string): PendingSubmission {
  return pending?.body === body ? pending : { key: mintKey(), body }
}
