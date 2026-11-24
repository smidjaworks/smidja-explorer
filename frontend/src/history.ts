// The folders a view has been to, and where in that list it is now: what
// back and forward walk. Pure: a function takes a history and returns the
// next one. A view has one history; tabs will each have their own (ADR 0022).

export interface History<T> {
  readonly entries: readonly T[];
  /** The entry on screen; -1 while there is none. */
  readonly at: number;
}

/** The most entries kept. The oldest go first. */
export const LIMIT = 200;

export function empty<T>(): History<T> {
  return { entries: [], at: -1 };
}

export function current<T>(history: History<T>): T | undefined {
  return history.entries[history.at];
}

/** Going somewhere new: it follows the current entry, and what was ahead is forgotten. */
export function visit<T>(history: History<T>, entry: T): History<T> {
  const kept = [...history.entries.slice(0, history.at + 1), entry].slice(-LIMIT);
  return { entries: kept, at: kept.length - 1 };
}

export const canGoBack = <T>(history: History<T>): boolean => history.at > 0;
export const canGoForward = <T>(history: History<T>): boolean => history.at < history.entries.length - 1;

/** The entry `by` steps away (-1 is back, 1 is forward), or undefined when there is none. */
export function peek<T>(history: History<T>, by: number): T | undefined {
  return history.entries[history.at + by];
}

/** The history after moving `by` steps; unchanged when there is no such entry. */
export function step<T>(history: History<T>, by: number): History<T> {
  if (peek(history, by) === undefined) return history;
  return { entries: history.entries, at: history.at + by };
}

/** Replaces the current entry, to note something about it such as its scroll position. */
export function amend<T>(history: History<T>, change: (entry: T) => T): History<T> {
  const now = current(history);
  if (now === undefined) return history;
  return { entries: history.entries.with(history.at, change(now)), at: history.at };
}
