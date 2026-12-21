export const MIN_PASSWORD_LENGTH = 12
export const PASSWORD_TOO_SHORT = `Password must be at least ${MIN_PASSWORD_LENGTH} characters.`

export function passwordProblem(password: string): string | null {
  if (Array.from(password).length < MIN_PASSWORD_LENGTH) return PASSWORD_TOO_SHORT
  if (new TextEncoder().encode(password).length > 72) return 'Password exceeds 72 bytes. Try a shorter password.'
  return null
}

/** An environment variable's name: letters, digits and underscores, not starting with a digit. */
export const VARIABLE_NAME = /^[A-Za-z_][A-Za-z0-9_]*$/

/** The first value that appears more than once, if any. */
export function firstDuplicate(values: string[]): string | undefined {
  return values.find((value, index) => values.indexOf(value) !== index)
}

export function wholeNumberProblem(value: number): string | undefined {
  return Number.isInteger(value) && value >= 1 ? undefined : 'Enter a whole number of at least 1.'
}

/** A whole number of at least `min`, or null for blank. NaN marks text that is not one. */
export function wholeNumber(text: string, min: number): number | null {
  const trimmed = text.trim()
  if (trimmed === '') return null
  const value = Number(trimmed)
  return /^\d+$/.test(trimmed) && value >= min ? value : Number.NaN
}

export function isHttpUrl(text: string): boolean {
  try {
    return ['http:', 'https:'].includes(new URL(text.trim()).protocol)
  } catch {
    return false
  }
}
