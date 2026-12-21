import { useEffect, useRef, useState } from 'react'
import { saveFailure } from '@/calc/save-failure'

/**
 * The save flow of a form over a versioned resource (an agent, an
 * environment): one save at a time, a taken name on the name field, an edit
 * conflict that keeps what was typed, and a reload that moves only the version
 * the save is based on. `failureSlot` is where the form shows a failure; Save
 * sits in the sticky bar, so a failure at the top of a scrolled form is
 * brought into view.
 */
export function useVersionedSave<Draft extends object, Saved extends { currentVersion: { version: number } }>({
  initialDraft,
  initialBaseVersion,
  blocked,
  save,
  reload,
  reloadFailure,
  onSaved,
}: {
  initialDraft: Draft
  /** Edit only: the version the draft was loaded from. */
  initialBaseVersion?: number
  /** True while the draft has problems of its own; no request is sent. */
  blocked: (draft: Draft) => boolean
  save: (draft: Draft, baseVersion: number | undefined) => Promise<Saved>
  reload: () => Promise<{ currentVersion: { version: number } }>
  /** Shown when the reload fails without a message of its own. */
  reloadFailure: string
  onSaved: (saved: Saved) => void
}) {
  const [draft, setDraft] = useState(initialDraft)
  const [baseVersion, setBaseVersion] = useState(initialBaseVersion)
  const [nameError, setNameError] = useState<string>()
  const [requestError, setRequestError] = useState<string>()
  const [conflict, setConflict] = useState(false)
  const [reloading, setReloading] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const submittingRef = useRef(false)
  const failureSlot = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (conflict || requestError || nameError) failureSlot.current?.scrollIntoView({ block: 'start' })
  }, [conflict, requestError, nameError])

  function patchDraft(patch: Partial<Draft>) {
    setDraft((current) => ({ ...current, ...patch }))
    setRequestError(undefined)
    if ('name' in patch) setNameError(undefined)
  }

  /** Saves and stays on the form: the next save is based on this one. Null
   *  when nothing was saved; the form says why. */
  async function saveDraft(): Promise<Saved | null> {
    if (submittingRef.current || blocked(draft)) return null
    submittingRef.current = true
    setSubmitting(true)
    setRequestError(undefined)
    try {
      const saved = await save(draft, baseVersion)
      setBaseVersion(saved.currentVersion.version)
      return saved
    } catch (error) {
      const failure = saveFailure(error)
      if (failure.kind === 'conflict') setConflict(true)
      else if (failure.kind === 'name') setNameError(failure.message)
      else setRequestError(failure.message)
      return null
    } finally {
      submittingRef.current = false
      setSubmitting(false)
    }
  }

  async function handleSave() {
    const saved = await saveDraft()
    if (saved) onSaved(saved)
  }

  // Typed values stay as they are: only the version this save is based on moves.
  async function handleReload() {
    setReloading(true)
    try {
      const latest = await reload()
      setBaseVersion(latest.currentVersion.version)
      setConflict(false)
    } catch (error) {
      setRequestError(error instanceof Error ? error.message : reloadFailure)
    } finally {
      setReloading(false)
    }
  }

  return { draft, patchDraft, baseVersion, nameError, requestError, conflict, reloading, submitting, failureSlot, saveDraft, handleSave, handleReload }
}
