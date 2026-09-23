#!/usr/bin/env node

import process from 'node:process'
import type { Readable, Writable } from 'node:stream'
import { pathToFileURL } from 'node:url'

import { runProcess, type RunExecutor } from './io.js'
import { executeRun } from './runner.js'

type Signal = 'SIGINT' | 'SIGTERM'

export type ProcessHost = {
  readonly stdin: Readable
  readonly stdout: Writable
  readonly stderr: Writable
  once(signal: Signal, listener: () => void): object
  off(signal: Signal, listener: () => void): object
}

export async function runMain(
  host: ProcessHost = process,
  execute: RunExecutor = executeRun,
): Promise<number> {
  const controller = new AbortController()
  const cancel = () => controller.abort()
  host.once('SIGINT', cancel)
  host.once('SIGTERM', cancel)
  try {
    return await runProcess(host, execute, controller.signal)
  } finally {
    host.off('SIGINT', cancel)
    host.off('SIGTERM', cancel)
  }
}

const entry = process.argv[1]
if (entry !== undefined && import.meta.url === pathToFileURL(entry).href) {
  runMain()
    .then((code) => {
      process.exitCode = code
    })
    .catch(() => {
      process.stderr.write('Runner process failed.\n')
      process.exitCode = 1
    })
}
