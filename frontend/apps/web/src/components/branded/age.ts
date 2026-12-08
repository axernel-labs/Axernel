import { formatDistanceToNowStrict } from "date-fns";

const AGE_UNIT_ABBREV: Record<string, string> = {
  second: "s",
  minute: "m",
  hour: "h",
  day: "d",
  month: "mo",
  year: "y",
};

/** Compact relative age: "just now", "5m ago", "3d ago". */
export function relativeAge(timestamp?: string | null): string | null {
  if (!timestamp) return null;
  const date = new Date(timestamp);
  if (Number.isNaN(date.getTime())) return null;
  // Server clock skew can put a timestamp in the future; those collapse to
  // "just now": date-fns would otherwise phrase them as "in 5 minutes".
  if (date.getTime() - Date.now() > -60_000) return "just now";
  const [value, unit] = formatDistanceToNowStrict(date, { roundingMethod: "floor" }).split(" ");
  return `${value}${AGE_UNIT_ABBREV[unit.replace(/s$/, "")]} ago`;
}

export function absoluteAge(timestamp?: string | null): string | null {
  if (!timestamp) return null;
  return new Date(timestamp).toLocaleString();
}
