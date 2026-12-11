import { describe, expect, it } from 'vitest'
import { listInWords, missingSentence } from './list-in-words'

describe('listInWords', () => {
  it.each([
    [[], ''],
    [['a name'], 'a name'],
    [['a name', 'a base URL'], 'a name and a base URL'],
    [['a name', 'a base URL', 'an API key'], 'a name, a base URL and an API key'],
  ])('lists %j as "%s"', (items, words) => {
    expect(listInWords(items)).toBe(words)
  })
})

describe('missingSentence', () => {
  it('says nothing when nothing is missing', () => {
    expect(missingSentence('Enter', [])).toBeNull()
  })

  it('names everything still missing in one sentence', () => {
    expect(missingSentence('Enter', ['a name', 'an API key'])).toBe('Enter a name and an API key')
  })
})
