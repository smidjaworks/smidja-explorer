// The revisions of the events that say what changed (ADR 0019). Each event
// name counts up by one per event; a revision past the next one says an
// event was missed, and what is shown is read again.

/** Takes an event's name and revision; true when one before it was missed. */
export type GapCheck = (name: string, rev: number) => boolean;

/**
 * A check that remembers the last revision of each name. The first event of
 * a name sets where it starts: what was sent before the UI listened is read
 * by its first calls anyway. A late or repeated event is no gap.
 */
export function gapCheck(): GapCheck {
  const last = new Map<string, number>();
  return (name, rev) => {
    const before = last.get(name);
    if (before === undefined || rev > before) last.set(name, rev);
    return before !== undefined && rev > before + 1;
  };
}
