import { useState } from 'react'
import { listEntry } from '@/calc/answer-shape'
import { humanise } from '@/calc/status-variant'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { CodeText } from './code-text'

/** How much of a long list shows before it is asked for. */
const LIST_PREVIEW = 5

function isNested(value: unknown): value is object {
  return typeof value === 'object' && value !== null
}

/** An answer's fields as labelled rows. A list or object takes the full width
 *  under its label. */
export function AnswerFields({ fields }: { fields: [string, unknown][] }) {
  return (
    <dl className="grid grid-cols-[minmax(0,140px)_minmax(0,1fr)] gap-x-4 gap-y-2">
      {fields.map(([key, value]) => (
        <div key={key} className="contents">
          <dt className={cn('text-fg-muted', isNested(value) && 'col-span-2')}>{humanise(key)}</dt>
          <dd className={cn('min-w-0', isNested(value) && 'col-span-2')}>
            <AnswerValue value={value} />
          </dd>
        </div>
      ))}
    </dl>
  )
}

function ListItem({ value }: { value: unknown }) {
  const entry = listEntry(value)
  if (!entry) return <AnswerValue value={value} />
  const [only] = entry.rest
  return (
    <>
      <p className="font-medium">
        {entry.ref && <span className="mr-2.5 font-mono text-meta font-normal text-fg-muted">{entry.ref}</span>}
        <CodeText text={entry.title} />
      </p>
      {entry.rest.length === 1 && typeof only[1] === 'string' ? (
        <p className="mt-0.5 whitespace-pre-wrap text-fg-2 [overflow-wrap:anywhere]"><CodeText text={only[1]} /></p>
      ) : (
        entry.rest.length > 0 && (
          <div className="mt-1.5">
            <AnswerFields fields={entry.rest} />
          </div>
        )
      )}
    </>
  )
}

function AnswerList({ items }: { items: unknown[] }) {
  const [all, setAll] = useState(false)
  const shown = all ? items : items.slice(0, LIST_PREVIEW)
  return (
    <>
      <ul className="flex flex-col">
        {shown.map((item, index) => (
          <li key={index} className={cn(isNested(item) ? 'border-t border-border-subtle py-3 first:border-t-0 first:pt-1' : 'ml-5 list-disc')}>
            <ListItem value={item} />
          </li>
        ))}
      </ul>
      {items.length > LIST_PREVIEW && (
        <Button type="button" variant="ghost" size="sm" className="-mx-2 px-2 text-fg-2" onClick={() => setAll(!all)}>
          {all ? 'Show fewer' : `Show all ${items.length}`}
        </Button>
      )}
    </>
  )
}

/** Any value of an answer, as text, a list or labelled rows. */
export function AnswerValue({ value }: { value: unknown }) {
  if (!isNested(value)) return <span className="whitespace-pre-wrap [overflow-wrap:anywhere]"><CodeText text={String(value)} /></span>
  if (Object.keys(value).length === 0) return <span className="text-fg-muted">None</span>
  return Array.isArray(value) ? <AnswerList items={value} /> : <AnswerFields fields={Object.entries(value)} />
}
