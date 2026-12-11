import { describe, expect, it } from 'vitest'
import { DUPLICATE_HEADER_NAME, HALF_A_HEADER, headerRows, headerRowsProblem, toHeaders } from './header-rows'

describe('headerRowsProblem', () => {
  it('names each required header still without a value', () => {
    expect(headerRowsProblem(headerRows(['Authorization', 'X-Team']), ['Authorization', 'X-Team'])).toBe(HALF_A_HEADER)
    expect(headerRowsProblem([{ key: 'X-Team', value: 'core' }], ['Authorization', 'X-Team'])).toBe('Enter a value for Authorization')
  })

  it('refuses a name used twice in any case', () => {
    expect(headerRowsProblem([{ key: 'Authorization', value: 'a' }, { key: 'authorization', value: 'b' }])).toBe(DUPLICATE_HEADER_NAME)
  })

  it('asks for at least one header when none is required', () => {
    expect(headerRowsProblem(headerRows())).toBe('Add at least one header')
  })

  it('accepts every required header with a value, matched without case', () => {
    expect(headerRowsProblem([{ key: 'authorization', value: 'Bearer t' }], ['Authorization'])).toBeNull()
  })
})

describe('toHeaders', () => {
  it('drops blank rows and trims names, never values', () => {
    expect(toHeaders([{ key: ' Authorization ', value: ' Bearer t ' }, { key: '', value: '' }])).toEqual({ Authorization: ' Bearer t ' })
  })
})
