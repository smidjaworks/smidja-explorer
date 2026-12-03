// A fixed set of parts in the owner's order, some of them hidden: the
// viewer panel's parts (board 102) and the sidebar's sections (board 103).
// The order is stored as names: empty means the default; a known name
// missing from it goes at its default place, one not known is dropped.
// Pure.

/** The stored names as an order of every part: the stored ones known, once each, the rest at their default places, after every part that comes before them by default. */
export function arranged<K extends string>(stored: readonly string[], defaults: readonly K[]): K[] {
  const out: K[] = [];
  for (const name of stored) {
    const known = defaults.find((k) => k === name);
    if (known !== undefined && !out.includes(known)) out.push(known);
  }
  defaults.forEach((k, i) => {
    if (out.includes(k)) return;
    const after = Math.max(-1, ...defaults.slice(0, i).map((p) => out.indexOf(p))); // after every part before it
    out.splice(after + 1, 0, k);
  });
  return out;
}

/** The hidden names that are parts, once each, in the order of the parts. */
export const hiddenOf = <K extends string>(stored: readonly string[], defaults: readonly K[]): K[] =>
  defaults.filter((k) => stored.includes(k));

/** The order with `key` moved to position `to`. */
export function movedTo<K extends string>(order: readonly K[], key: K, to: number): K[] {
  const rest = order.filter((k) => k !== key);
  if (rest.length === order.length) return [...order];
  rest.splice(Math.max(0, Math.min(to, rest.length)), 0, key);
  return rest;
}

/** The order with `key` moved to position `to` among those not hidden, as a list of the shown ones asks; the hidden keep their places. */
export function movedAmongShown<K extends string>(order: readonly K[], hidden: readonly K[], key: K, to: number): K[] {
  const shown = order.filter((k) => !hidden.includes(k));
  const there = shown[to];
  if (there === undefined || there === key) return [...order];
  return movedTo(order, key, order.indexOf(there));
}

/** The order with `key` moved one place up (-1) or down (1) among those not hidden; as it was at an end. */
export function movedBy<K extends string>(order: readonly K[], hidden: readonly K[], key: K, by: -1 | 1): K[] {
  const shown = order.filter((k) => !hidden.includes(k));
  const next = shown[shown.indexOf(key) + by];
  if (!shown.includes(key) || next === undefined) return [...order];
  return movedTo(order, key, order.indexOf(next));
}

/** Whether `key` can move one place up (-1) or down (1) among those not hidden. */
export function canMove<K extends string>(order: readonly K[], hidden: readonly K[], key: K, by: -1 | 1): boolean {
  const shown = order.filter((k) => !hidden.includes(k));
  const at = shown.indexOf(key);
  return at >= 0 && shown[at + by] !== undefined;
}

/** What showing a hidden part again does: it leaves the hidden ones and goes at the end of the order. */
export function shownAgain<K extends string>(
  order: readonly K[],
  hidden: readonly K[],
  key: K,
): { order: K[]; hidden: K[] } {
  return { order: movedTo(order, key, order.length), hidden: hidden.filter((k) => k !== key) };
}
