/** "1 item", "3 items": a count with its noun, pluralised the English way. */
export function countOf(count: number, noun: string): string {
  return `${count.toLocaleString('en-US')} ${noun}${count === 1 ? '' : 's'}`
}
