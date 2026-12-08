import { expect, it } from 'vitest'
import { newestPageNumbers } from './recent-pages'

it.each([
  ['one page', 1, []],
  ['two pages', 2, [2]],
  ['many pages', 9, [7, 8, 9]],
])('reads the last pages of %s', (_, totalPages, expected) => {
  expect(newestPageNumbers(totalPages, 100, 200)).toEqual(expected)
})
