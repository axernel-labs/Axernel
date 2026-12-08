import type { components } from './contract'

/** One page of any list the platform returns. */
export type Page<T> = components['schemas']['Pagination'] & { items: T[] }

/** The platform caps a page at 100. */
export const MAX_PAGE_SIZE = 100

export function pageQuery(page: number, pageSize: number): string {
  return `page=${page}&page_size=${pageSize}`
}

/** Every item of a list, for a picker or a switcher that needs every name.
 *  An empty list reports zero pages.
 *  Reads the first page, then the rest at once. */
export async function fetchAllPages<T>(fetchPage: (page: number, pageSize: number) => Promise<Page<T>>): Promise<T[]> {
  const first = await fetchPage(1, MAX_PAGE_SIZE)
  const rest = await Promise.all(Array.from({ length: Math.max(0, first.totalPages - 1) }, (_, index) => fetchPage(index + 2, MAX_PAGE_SIZE)))
  return [first, ...rest].flatMap((page) => page.items)
}
