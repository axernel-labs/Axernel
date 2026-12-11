import { ExternalLink } from 'lucide-react'
import { Link } from 'react-router-dom'
import { Button } from '@/components/ui/button'

/** The icon beside a picker that opens what is picked. Another tab, so the
 *  form being filled in stays where it is. */
export function OpenInTab({ to, label }: { to: string; label: string }) {
  return (
    <Button asChild variant="ghost" size="icon" className="text-fg-muted">
      <Link to={to} target="_blank" rel="noreferrer" aria-label={label} title={`${label} in a new tab`}>
        <ExternalLink />
      </Link>
    </Button>
  )
}
