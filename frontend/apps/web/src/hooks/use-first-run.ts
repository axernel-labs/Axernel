import { useState } from 'react'
import { createRun, type CreateRunRequest, type Run } from '@/api/runs'
import { createSession, type CreateSessionRequest, type Session } from '@/api/sessions'
import { useIdempotentSend } from './use-idempotent-send'

/** A session started from the console. `run` is null when the session was
 *  created and its first run was refused, with the reason. */
export type FirstRun = { session: Session; run: Run } | { session: Session; run: null; refusal: string }

/** Starts a session and its first run. A refused session throws. */
export function useFirstRun() {
  const [firstRun, setFirstRun] = useState<FirstRun | null>(null)
  const sendRun = useIdempotentSend(({ session, body }: { session: Pick<Session, 'id' | 'projectId'>; body: CreateRunRequest }, idempotencyKey: string) =>
    createRun({ projectId: session.projectId, sessionId: session.id }, body, idempotencyKey),
  )

  async function start(sessionRequest: CreateSessionRequest, runRequest: CreateRunRequest) {
    const session = await createSession(sessionRequest)
    try {
      setFirstRun({ session, run: await sendRun({ session: { id: session.id, projectId: session.projectId }, body: runRequest }) })
    } catch (error) {
      setFirstRun({ session, run: null, refusal: (error as Error).message })
    }
  }

  return { firstRun, start }
}
