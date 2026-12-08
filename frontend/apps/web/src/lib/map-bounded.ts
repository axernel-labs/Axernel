/** How many calls a fan-out keeps in flight at once. */
const CONCURRENCY = 6

/** `fn` over every item, at most `CONCURRENCY` at a time, in the items' order. */
export async function mapBounded<T, R>(items: T[], fn: (item: T) => Promise<R>): Promise<R[]> {
  const results = new Array<R>(items.length)
  let next = 0
  async function worker() {
    while (next < items.length) {
      const index = next++
      results[index] = await fn(items[index])
    }
  }
  await Promise.all(Array.from({ length: Math.min(CONCURRENCY, items.length) }, worker))
  return results
}
