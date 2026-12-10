import { type FormEvent, useEffect, useState } from 'react'
import { approveCLILogin, declineCLILogin } from '@/api/cli-logins'
import { listAllProjects, type Project } from '@/api/projects'
import { listAllMyOrganisations, listAPITokenGrants, type APITokenGrants, type OrganisationMembership } from '@/api/users'
import { initialAPITokenScope, tokenScopeProblems } from '@/calc/api-token-draft'
import { TokenScopeFields } from '@/components/account/token-scope-fields'
import { AuthFrame } from '@/components/auth/auth-frame'
import { AlertBanner, FieldError, FieldShell } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useCurrentAccount } from '@/contexts/current-account-context'

type Choices = { organisations: OrganisationMembership[]; grants: APITokenGrants }
type Action = 'approve' | 'decline'

export function CLIApprovalPage() {
  const { account } = useCurrentAccount()
  const [choices, setChoices] = useState<Choices | 'loading' | 'error'>('loading')
  const [organisationId, setOrganisationId] = useState('')
  const [projects, setProjects] = useState<Project[] | 'loading' | 'error'>('loading')
  const [scope, setScope] = useState(initialAPITokenScope)
  const [userCode, setUserCode] = useState('')
  const [pending, setPending] = useState<Action | null>(null)
  const [finished, setFinished] = useState<Action | null>(null)
  const [failure, setFailure] = useState<string | null>(null)

  useEffect(() => {
    let current = true
    void Promise.all([listAllMyOrganisations(), listAPITokenGrants()]).then(
      ([organisations, grants]) => { if (current) setChoices({ organisations, grants }) },
      () => { if (current) setChoices('error') },
    )
    return () => { current = false }
  }, [])

  useEffect(() => {
    if (!organisationId) return
    let current = true
    void listAllProjects(organisationId).then(
      (items) => { if (current) setProjects(items) },
      () => { if (current) setProjects('error') },
    )
    return () => { current = false }
  }, [organisationId])

  function chooseOrganisation(id: string) {
    setOrganisationId(id)
    setProjects('loading')
    setScope(initialAPITokenScope())
    setFailure(null)
  }

  async function submit(action: Action) {
    const code = userCode.trim()
    if (!code) {
      setFailure('Enter the code shown in your terminal.')
      return
    }

    if (action === 'approve') {
      const problems = tokenScopeProblems(scope)
      if (problems.length) {
        setFailure(`To approve, ${problems.join(' and ')}.`)
        return
      }
    }

    setFailure(null)
    setPending(action)
    try {
      if (action === 'approve') {
        await approveCLILogin({ userCode: code, scope: { organisationId, ...scope } })
      } else {
        await declineCLILogin({ userCode: code })
      }
      setFinished(action)
    } catch (error) {
      setFailure(error instanceof Error ? error.message : 'The request could not be submitted. Try again.')
    } finally {
      setPending(null)
    }
  }

  if (finished) {
    return (
      <AuthFrame title={finished === 'approve' ? 'CLI sign-in approved' : 'CLI sign-in declined'}>
        <p className="text-body text-fg-2">Return to your terminal.</p>
      </AuthFrame>
    )
  }

  function approve(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (organisationId && Array.isArray(projects)) void submit('approve')
  }

  return (
    <AuthFrame title="Approve CLI sign-in">
      <p className="break-words text-body text-fg-2">Signed in as {account?.email}. Enter the code from your terminal and choose what the CLI can access. Its access ends after 30 days.</p>
      <AlertBanner tone="info">Only enter a code from a terminal you started yourself just now. Whoever gave you the code gets the access you approve here.</AlertBanner>
      <form aria-label="Approve CLI sign-in" className="flex flex-col" onSubmit={approve}>
        <fieldset disabled={pending !== null} className="flex min-w-0 flex-col gap-4">
          <FieldShell label="Code" htmlFor="cli-user-code" required>
            <Input id="cli-user-code" autoComplete="off" spellCheck={false} maxLength={32} placeholder="ABCDE-FGHIJ" value={userCode} onChange={(event) => { setUserCode(event.target.value); setFailure(null) }} />
          </FieldShell>
          {choices === 'loading' && <p className="text-body text-fg-2" role="status">Loading organisations and grants…</p>}
          {choices === 'error' && <AlertBanner tone="danger">Organisations and grants could not be loaded. Reload the page to try again.</AlertBanner>}
          {typeof choices !== 'string' && (
            <FieldShell label="Organisation" htmlFor="cli-organisation" required>
              <Select value={organisationId} onValueChange={chooseOrganisation} disabled={!choices.organisations.length}>
                <SelectTrigger id="cli-organisation"><SelectValue placeholder={choices.organisations.length ? 'Choose an organisation' : 'No organisations available'} /></SelectTrigger>
                <SelectContent>
                  {choices.organisations.map(({ id, name }) => <SelectItem key={id} value={id}>{name}</SelectItem>)}
                </SelectContent>
              </Select>
            </FieldShell>
          )}
          {organisationId && projects === 'loading' && <p className="text-body text-fg-2" role="status">Loading projects…</p>}
          {organisationId && projects === 'error' && <AlertBanner tone="danger">Projects could not be loaded. Reload the page to try again.</AlertBanner>}
          {typeof choices !== 'string' && Array.isArray(projects) && (
            <TokenScopeFields
              projects={projects}
              grants={choices.grants}
              draft={scope}
              collapsibleGrants
              projectDescription="Limits project access and discovery to the selected projects."
              onChange={(patch) => {
                setScope((current) => ({ ...current, ...patch }))
                setFailure(null)
              }}
            />
          )}
          {failure && <div role="alert"><FieldError className="mt-0">{failure}</FieldError></div>}
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" loading={pending === 'decline'} onClick={() => void submit('decline')}>Decline</Button>
            <Button type="submit" disabled={!organisationId || !Array.isArray(projects)} loading={pending === 'approve'}>Approve</Button>
          </div>
        </fieldset>
      </form>
    </AuthFrame>
  )
}
