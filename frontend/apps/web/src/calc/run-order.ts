/** `listRuns` reads newest first (the API's own order, matched to the
 *  list-of-sessions convention); the session page shows a conversation, which
 *  reads oldest first. Sorted rather than reversed so a same-instant tie
 *  (the mock, or a fast retry) still resolves deterministically by id. */
export function orderRunsOldestFirst<T extends { id: string; createdAt: string }>(runs: T[]): T[] {
  return [...runs].sort((a, b) => a.createdAt.localeCompare(b.createdAt) || a.id.localeCompare(b.id))
}
