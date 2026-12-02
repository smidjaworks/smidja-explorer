// Sets kept in signals: each change makes a new set, so the signal sees it
// and the set it had stays as it was.

/** The set with the item added, or taken out when it is in it. */
export function toggled<T>(set: ReadonlySet<T>, item: T): ReadonlySet<T> {
  const next = new Set(set);
  if (!next.delete(item)) next.add(item);
  return next;
}
