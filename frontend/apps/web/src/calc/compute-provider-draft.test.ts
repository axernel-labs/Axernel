import { describe, expect, it } from 'vitest'
import { ComputeProviderType } from '@/api/contract'
import {
  computeProviderProblem, DOCKER_HOST_NOT_UNIX, emptyComputeProviderDraft, IDLE_NOT_BELOW_LIFETIME, LIFETIME_NOT_WHOLE, MODAL_LIFETIME_TOO_LONG,
  preloadsImages, toCreateComputeProvider, type ComputeProviderDraft,
} from './compute-provider-draft'

const docker = (patch: Partial<ComputeProviderDraft> = {}): ComputeProviderDraft => ({
  ...emptyComputeProviderDraft(), name: 'local-docker', type: ComputeProviderType.docker, dockerHost: 'unix:///var/run/docker.sock', ...patch,
})

const modal = (patch: Partial<ComputeProviderDraft> = {}): ComputeProviderDraft => ({
  ...emptyComputeProviderDraft(), name: 'modal-prod', type: ComputeProviderType.modal, modalAppName: 'axernel', modalTokenId: 'ak-1', modalTokenSecret: 'as-1', ...patch,
})

describe('computeProviderProblem', () => {
  it('asks for the type and the name first', () => {
    expect(computeProviderProblem(emptyComputeProviderDraft())).toBe('Pick a type. Enter a name')
  })

  it('names everything a Modal provider still needs at once', () => {
    expect(computeProviderProblem({ ...emptyComputeProviderDraft(), name: 'modal', type: ComputeProviderType.modal })).toBe(
      'Enter an app name, a token id and a token secret',
    )
  })

  it.each(['tcp://127.0.0.1:2375', '/var/run/docker.sock', 'unix:///'])('refuses %s as a Docker host', (dockerHost) => {
    expect(computeProviderProblem(docker({ dockerHost }))).toBe(DOCKER_HOST_NOT_UNIX)
  })

  it.each([
    [{ maxLifetimeMinutes: '0' }, LIFETIME_NOT_WHOLE],
    [{ idleTimeoutMinutes: '-1' }, LIFETIME_NOT_WHOLE],
    [{ maxLifetimeMinutes: '30', idleTimeoutMinutes: '30' }, IDLE_NOT_BELOW_LIFETIME],
  ])('refuses the limits %j', (patch, problem) => {
    expect(computeProviderProblem(docker(patch))).toBe(problem)
  })

  it('holds Modal to its 1440 minute ceiling', () => {
    expect(computeProviderProblem(modal({ maxLifetimeMinutes: '1441' }))).toBe(MODAL_LIFETIME_TOO_LONG)
    expect(computeProviderProblem(modal({ maxLifetimeMinutes: '1440' }))).toBeNull()
  })
})

describe('toCreateComputeProvider', () => {
  it('sends Docker its host and no credentials', () => {
    expect(toCreateComputeProvider(docker({ preloadImages: true, idleTimeoutMinutes: '0' }))).toEqual({
      name: 'local-docker', type: ComputeProviderType.docker, configuration: { docker: { host: 'unix:///var/run/docker.sock' } }, preloadImages: true,
      idleTimeoutMinutes: 0,
    })
  })

  it('sends Modal its app, its token pair and image preloading, and leaves blank limits to the platform', () => {
    expect(toCreateComputeProvider(modal({ modalEnvironment: 'main', preloadImages: true }))).toEqual({
      name: 'modal-prod', type: ComputeProviderType.modal, configuration: { modal: { appName: 'axernel', environment: 'main' } },
      credentials: { tokenId: 'ak-1', tokenSecret: 'as-1' }, preloadImages: true,
    })
  })
})

describe('preloadsImages', () => {
  it.each<[ComputeProviderType | '', boolean]>([
    [ComputeProviderType.docker, true],
    [ComputeProviderType.modal, true],
    [ComputeProviderType.opensandbox, false],
    ['', false],
  ])('for %s, returns %s', (type, expected) => {
    expect(preloadsImages(type)).toBe(expected)
  })
})
