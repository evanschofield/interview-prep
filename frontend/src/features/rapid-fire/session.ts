import type { Schemas } from "../../api/client";

export type Item = Schemas["RapidFireItem"];

/** What the backend returns after an answer. */
export interface Reveal {
  /** Undefined until the user has graded a flashcard. */
  correct?: boolean | null;
  answer: string;
  correct_option?: number;
  explanation: string;
  lesson_slug: string;
}

export interface Filters {
  /** Empty for all topics. */
  topics: string[];
  /** Empty for all difficulties. */
  difficulties: Schemas["Difficulty"][];
  dueOnly: boolean;
  /** 0 for a session without an end. */
  minutes: number;
}

export interface Answered {
  item: Item;
  correct: boolean;
  answer: string;
  lesson_slug: string;
}

export interface Session {
  /** The backend uses it to not repeat a question. */
  id: string;
  filters: Filters;
  /** Time spent on this page. Reading a lesson doesn't count. */
  elapsed: number;
  answered: Answered[];
  current?: { item: Item; option?: number; reveal?: Reveal } | undefined;
  /** Why the session is over. */
  ended?: "time" | "stopped" | "no_questions";
}

const KEY = "rapid-fire-session";

export function newSession(filters: Filters): Session {
  return { id: crypto.randomUUID(), filters, elapsed: 0, answered: [] };
}

/** The session of this tab. It is kept, so that opening a lesson and going back continues it. */
export function loadSession(): Session | undefined {
  try {
    const session = JSON.parse(sessionStorage.getItem(KEY) ?? "null") as Partial<Session> | null;
    if (typeof session?.id === "string" && Array.isArray(session.answered) && session.filters)
      return session as Session;
  } catch {
    // Nothing usable is stored.
  }
  return undefined;
}

export function storeSession(session: Session | undefined): void {
  if (session) sessionStorage.setItem(KEY, JSON.stringify(session));
  else sessionStorage.removeItem(KEY);
}

/** Milliseconds until the end, or undefined for a session without one. */
export function timeLeft({ filters, elapsed }: Session): number | undefined {
  return filters.minutes > 0 ? Math.max(0, filters.minutes * 60_000 - elapsed) : undefined;
}

export interface TopicResult {
  topic: string;
  correct: number;
  total: number;
}

/** Results by topic, weakest first. */
export function byTopic(answered: readonly Answered[]): TopicResult[] {
  return [...Map.groupBy(answered, ({ item }) => item.topic)]
    .map(([topic, items]) => ({
      topic,
      correct: items.filter(({ correct }) => correct).length,
      total: items.length,
    }))
    .sort((a, b) => a.correct / a.total - b.correct / b.total || a.topic.localeCompare(b.topic));
}
