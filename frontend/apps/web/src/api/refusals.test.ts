import { describe, expect, it } from 'vitest'
import { PlatformRequestError } from './client'
import { APIErrorCode } from './contract'
import { unlessForbidden, withRefusals } from './refusals'

const refused = (code: string, message = 'refused') => Promise.reject(new PlatformRequestError(message, 409, code))

describe('withRefusals', () => {
  it('rewords a listed refusal and keeps its status and code', async () => {
    await expect(withRefusals(refused(APIErrorCode.already_exists), { [APIErrorCode.already_exists]: 'Pick another name.' })).rejects.toMatchObject({
      message: 'Pick another name.',
      status: 409,
      code: APIErrorCode.already_exists,
    })
  })

  it("builds on the platform's own sentence when the rewording is a function", async () => {
    const request = refused(APIErrorCode.file_too_large, 'File exceeds the maximum size of 10 bytes.')
    await expect(withRefusals(request, { [APIErrorCode.file_too_large]: (message) => `Too large. ${message}` })).rejects.toThrow(
      'Too large. File exceeds the maximum size of 10 bytes.',
    )
  })

  it('leaves a refusal it does not list untouched', async () => {
    await expect(withRefusals(refused(APIErrorCode.conflict, 'Version moved.'), { [APIErrorCode.already_exists]: 'Pick another name.' })).rejects.toThrow('Version moved.')
  })
})

describe('unlessForbidden', () => {
  it("answers null when the account's role may not see it", async () => {
    expect(await unlessForbidden(Promise.reject(new PlatformRequestError('Access is forbidden.', 403, APIErrorCode.forbidden)))).toBeNull()
  })

  it('passes every other refusal on', async () => {
    await expect(unlessForbidden(Promise.reject(new PlatformRequestError('Not found.', 404, APIErrorCode.not_found)))).rejects.toThrow('Not found.')
  })
})
