import { describe, expect, it } from 'vitest'
import { VARIABLE_NAME, firstDuplicate, isHttpUrl, wholeNumber, wholeNumberProblem } from './form-rules'

describe('VARIABLE_NAME', () => {
  it.each([
    ['API_KEY', true],
    ['_private', true],
    ['1PASSWORD', false],
    ['API-KEY', false],
  ])('reads %s as a variable name: %s', (text, expected) => {
    expect(VARIABLE_NAME.test(text)).toBe(expected)
  })
})

describe('firstDuplicate', () => {
  it('names the first value that appears twice', () => {
    expect(firstDuplicate(['a', 'b', 'a', 'b'])).toBe('a')
  })

  it('finds nothing in distinct values', () => {
    expect(firstDuplicate(['a', 'b'])).toBeUndefined()
  })
})

describe('wholeNumberProblem', () => {
  it.each([[0], [1.5], [Number.NaN]])('refuses %s', (value) => {
    expect(wholeNumberProblem(value)).toBe('Enter a whole number of at least 1.')
  })

  it('accepts a whole number of at least 1', () => {
    expect(wholeNumberProblem(1)).toBeUndefined()
  })
})

describe('isHttpUrl', () => {
  it.each([
    ['https://openrouter.ai/api/v1', true],
    ['http://localhost:8080', true],
    ['ftp://example.com', false],
    ['openrouter.ai', false],
  ])('reads %s as %s', (text, expected) => {
    expect(isHttpUrl(text)).toBe(expected)
  })
})

describe('wholeNumber', () => {
  it.each([
    ['', 1, null],
    ['  ', 1, null],
    ['10', 1, 10],
    ['0', 0, 0],
  ])('reads "%s" with a floor of %i as %s', (text, min, expected) => {
    expect(wholeNumber(text, min)).toBe(expected)
  })

  it.each([['0', 1], ['1.5', 1], ['-3', 0], ['ten', 1]])('marks "%s" below or off a floor of %i as not a number', (text, min) => {
    expect(wholeNumber(text, min)).toBeNaN()
  })
})
