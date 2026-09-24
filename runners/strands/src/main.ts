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
  // Imported SDK tools register process-exiting signal handlers. This dedicated
  // one-run process owns shutdown so it can cancel, clean up, and flush its terminal event.
  process.removeAllListeners('SIGINT')
  process.removeAllListeners('SIGTERM')
  try {
    process.exitCode = await runMain()
  } catch {
    process.stderr.write('Runner process failed.\n')
    process.exitCode = 1
  }
}
