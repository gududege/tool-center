import { useEffect, useMemo, useState } from 'react'

export const PAGE_SIZES = [10, 20, 50, 100]

/**
 * Fuzzy filter + pagination for one list. The match callback receives the lower-cased needle.
 */
export function usePagedFilter<T>(items: T[], matches: (item: T, needle: string) => boolean) {
  const [query, setQuery] = useState('')
  const [pageSize, setPageSize] = useState<number>(PAGE_SIZES[0])
  const [page, setPage] = useState(1)

  const filtered = useMemo(() => {
    const needle = query.trim().toLowerCase()
    if (!needle) return items
    return items.filter((item) => matches(item, needle))
  }, [items, query, matches])

  const pageCount = Math.max(1, Math.ceil(filtered.length / pageSize))
  const currentPage = Math.min(page, pageCount)

  useEffect(() => {
    setPage(1)
  }, [query, pageSize])

  return {
    query,
    setQuery,
    pageSize,
    setPageSize,
    page: currentPage,
    setPage,
    pageCount,
    total: filtered.length,
    visible: filtered.slice((currentPage - 1) * pageSize, currentPage * pageSize),
  }
}
