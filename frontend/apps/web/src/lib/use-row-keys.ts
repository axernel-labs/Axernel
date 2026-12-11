import { useRef } from 'react'

/**
 * Keys for rows that carry no id of their own, so a row keeps its key, and
 * what its inputs hold (a revealed value, an open picker), when a row above it
 * is removed. Call `removed(index)` as a row is dropped; rows added at the end
 * get new keys.
 */
export function useRowKeys(count: number): { keys: number[]; removed: (index: number) => void } {
  const next = useRef(0)
  const keys = useRef<number[]>([])
  while (keys.current.length < count) keys.current.push(next.current++)
  keys.current.length = count
  return { keys: keys.current, removed: (index) => void keys.current.splice(index, 1) }
}
