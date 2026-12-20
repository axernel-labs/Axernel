import { useCallback, useEffect, useState } from 'react'
import { APIErrorCode } from '@/api/contract'
import { refusedWith } from '@/api/refusals'
import { createSecret, deleteSecret, listAllSecrets, updateSecret, type Secret } from '@/api/secrets'
import { toCreateSecret, toUpdateSecret, type SecretDraft } from '@/calc/secret-draft'
import { PageHeader, useConfirm } from '@/components/branded'
import { SecretDialog } from '@/components/secrets/secret-dialog'
import { SecretList, type SecretListStatus } from '@/components/secrets/secret-list'
import { SecretVersionsDialog } from '@/components/secrets/secret-versions-dialog'
import { Button } from '@/components/ui/button'
import { toast } from '@/components/ui/use-toast'
import { useProjectAgents } from '@/hooks/use-project-agents'

// `null` is closed, `'new'` is creating, a secret is editing that one.
type DialogTarget = null | 'new' | Secret

/** `/secrets`: the project's secrets, by name and key names. */
export function SecretsPage() {
  const confirm = useConfirm()
  const agents = useProjectAgents()
  const [status, setStatus] = useState<SecretListStatus>('loading')
  const [secrets, setSecrets] = useState<Secret[]>([])
  const [target, setTarget] = useState<DialogTarget>(null)
  const [versionsOf, setVersionsOf] = useState<Secret | null>(null)

  const reload = useCallback(() => {
    setStatus('loading')
    listAllSecrets().then(
      (list) => {
        setSecrets(list)
        setStatus('ready')
      },
      () => setStatus('error'),
    )
  }, [])

  // `ProjectGate` remounts this page when the project changes, so it loads afresh.
  useEffect(reload, [reload])

  async function submit(draft: SecretDraft) {
    if (target === 'new') {
      await createSecret(toCreateSecret(draft))
      toast({ title: `Secret ${draft.name.trim()} created`, variant: 'success' })
    } else if (target) {
      const saved = await updateSecret(target.id, toUpdateSecret(draft, target.currentVersion.version)).catch((error: unknown) => {
        // The refusal says to open the secret again, which must then offer the newest version.
        if (refusedWith(error, APIErrorCode.conflict)) reload()
        throw error
      })
      const versioned = saved.currentVersion.version !== target.currentVersion.version
      toast({ title: versioned ? `Saved version ${saved.currentVersion.version} of ${saved.name}` : `Saved ${saved.name}`, variant: 'success' })
    }
    setTarget(null)
    reload()
  }

  async function remove(secret: Secret) {
    const removed = await confirm({
      title: `Delete ${secret.name}?`,
      description: 'Every version and its values are deleted. Sessions that set these values for their tools will not get them any more.',
      confirmLabel: 'Delete secret',
      variant: 'destructive',
      gate: { kind: 'acknowledge', label: 'I understand the values cannot be recovered' },
      onConfirm: () => deleteSecret(secret.id).then(
        () => null,
        (error: Error) => error.message,
      ),
    })
    if (removed) {
      toast({ title: `Secret ${secret.name} deleted`, variant: 'success' })
      reload()
    }
  }

  return (
    <>
      <PageHeader title="Secrets" subtitle="Values agents read as environment variables. Nobody can read them back here." actions={<Button onClick={() => setTarget('new')}>New secret</Button>} />
      <SecretList
        status={status}
        secrets={secrets}
        agents={agents}
        onOpen={setVersionsOf}
        onEdit={setTarget}
        onDelete={(secret) => void remove(secret)}
        onCreate={() => setTarget('new')}
        onReload={reload}
      />
      <SecretDialog open={target !== null} secret={target !== null && target !== 'new' ? target : undefined} onOpenChange={(open) => !open && setTarget(null)} onSubmit={submit} />
      <SecretVersionsDialog secret={versionsOf} onOpenChange={(open) => !open && setVersionsOf(null)} />
    </>
  )
}
