/** "a", "a and b", "a, b and c": how a sentence lists what is still needed. */
export function listInWords(items: string[]): string {
  if (items.length <= 1) return items.join('')
  return `${items.slice(0, -1).join(', ')} and ${items[items.length - 1]}`
}

/** "Enter a name and a base URL", or null when nothing is missing. */
export function missingSentence(verb: string, missing: string[]): string | null {
  return missing.length ? `${verb} ${listInWords(missing)}` : null
}
