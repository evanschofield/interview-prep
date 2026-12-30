import type { Schemas } from "../api/client";

/** Turns an identifier such as `arrays-hashing` or `not_started` into "Arrays hashing" or "Not started". */
export function labelOf(id: string): string {
  const words = id.replace(/[-_]/g, " ");
  return words.charAt(0).toUpperCase() + words.slice(1);
}

const DIFFICULTIES: readonly string[] = [
  "easy",
  "medium",
  "hard",
] satisfies Schemas["Difficulty"][];

/** Sorts easy before medium before hard. */
export function difficultyRank(difficulty: Schemas["Difficulty"]): number {
  return DIFFICULTIES.indexOf(difficulty);
}

const dateTime = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" });

/** Formats a timestamp from the API in the user's own format. */
export function formatDateTime(timestamp: Schemas["Timestamp"]): string {
  return dateTime.format(timestamp);
}

const shortDateTime = new Intl.DateTimeFormat(undefined, {
  month: "short",
  day: "numeric",
  hour: "numeric",
  minute: "2-digit",
});

/** Like `formatDateTime` without the year, for narrow tables. */
export function formatShortDateTime(timestamp: Schemas["Timestamp"]): string {
  return shortDateTime.format(timestamp);
}
