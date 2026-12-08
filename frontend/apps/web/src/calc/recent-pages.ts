/**
 * The page numbers that hold the newest `limit` items of a list the API
 * returns oldest first, page 1 excluded because the caller already read it to
 * learn the total.
 */
export function newestPageNumbers(totalPages: number, pageSize: number, limit: number): number[] {
  const needed = Math.ceil(limit / pageSize) + 1
  const first = Math.max(2, totalPages - needed + 1)
  return Array.from({ length: Math.max(0, totalPages - first + 1) }, (_, index) => first + index)
}
