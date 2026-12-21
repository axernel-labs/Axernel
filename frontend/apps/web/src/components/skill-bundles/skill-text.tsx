import { useState } from 'react'
import { TextWell } from '@/components/shared/text-well'
import { Button } from '@/components/ui/button'

/** The SKILL.md of one version saved as text. */
export function SkillText({ text, defaultOpen = false }: { text: string; defaultOpen?: boolean }) {
  const [open, setOpen] = useState(defaultOpen)
  if (open) return <TextWell label="SKILL.md" text={text} />
  return (
    <Button type="button" variant="ghost" size="sm" className="-mx-2 self-start" onClick={() => setOpen(true)}>
      Show text
    </Button>
  )
}
