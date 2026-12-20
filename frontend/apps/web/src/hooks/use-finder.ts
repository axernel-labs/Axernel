import { useState } from 'react'

const PAGE_SIZE = 20

/** A loaded list, narrowed by what is typed and cut into pages. */
export function useFinder<T>(items: T[], textOf: (item: T) => string) {
  const [query, setQuery] = useState('')
  const [page, setPage] = useState(1)
  const words = query.trim().toLowerCase()
  const found = items.filter((item) => textOf(item).toLowerCase().includes(words))
  const totalPages = Math.ceil(found.length / PAGE_SIZE)
  // Deleting the last row of the last page leaves no such page.
  const shown = Math.max(1, Math.min(page, totalPages))
  return {
    rows: found.slice((shown - 1) * PAGE_SIZE, shown * PAGE_SIZE),
    noMatch: items.length > 0 && found.length === 0,
    search: {
      value: query,
      onChange: (next: string) => {
        setQuery(next)
        setPage(1)
      },
    },
    pages: { page: shown, totalPages, onPageChange: setPage },
  }
}
