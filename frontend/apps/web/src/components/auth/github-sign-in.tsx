import { githubSignInPath } from '@/api/auth'
import { BrandIcon } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { ROUTES } from '@/lib/routes'

/** The way in through GitHub, above the email form, with the rule that
 *  separates the two. Draws nothing on a platform that does not offer it. */
export function GithubSignIn({ offered, returnTo = ROUTES.authCallback }: { offered: boolean; returnTo?: string }) {
  if (!offered) return null
  return (
    <div className="flex flex-col gap-4">
      <Button asChild variant="outline" size="lg" className="w-full">
        <a href={githubSignInPath(returnTo)}>
          <BrandIcon slug="github" size={16} />
          Continue with GitHub
        </a>
      </Button>
      <div className="flex items-center gap-3 text-meta text-fg-muted">
        <span className="h-px flex-1 bg-border" />
        or with email
        <span className="h-px flex-1 bg-border" />
      </div>
    </div>
  )
}
