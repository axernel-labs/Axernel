import { describe, expect, it } from 'vitest'
import { isWebAddress } from './web-address'

describe('isWebAddress', () => {
  it.each(['https://auth.example.com/authorize?state=1', 'http://localhost:8080/consent'])('accepts %s', (url) => {
    expect(isWebAddress(url)).toBe(true)
  })

  it.each(['javascript:alert(1)', 'data:text/html,<p>hi</p>', '/relative/path', 'not a url'])('refuses %s', (url) => {
    expect(isWebAddress(url)).toBe(false)
  })
})
