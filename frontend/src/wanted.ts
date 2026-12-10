// The latest list the owner wants for one thing (an extension's grant, its
// scope), sent one change at a time: the ticks made at once (a group's
// tick) go as one, each tick starts from the last one wanted, not from the
// list read before it, and what is wanted is shown until the list read
// back replaces it.

import { signal } from "@preact/signals";

/** The lists wanted, one slot per ID: a change of one thing never stands in for another's. */
type Wants<T> = ReadonlyMap<string, readonly T[]>;

export interface Wanted<T> {
  /** The list wanted for `id`, on its way or not read back yet; undefined when none is. */
  of(id: string): readonly T[] | undefined;
  /**
   * Edits the list of `id`, from the one wanted last, else from `from` (as
   * read); an edit that gives back the list it was handed changes nothing.
   * Resolves, once nothing is left to send, to whether the last send worked.
   */
  set(id: string, from: readonly T[], edit: (value: readonly T[]) => readonly T[]): Promise<boolean>;
  /** The list was read again: what was wanted is let go, unless a send is on its way. */
  settle(): void;
}

/** The first list wanted that was not sent as it is now; null when every one was. */
function unsent<T>(wants: Wants<T>, sent: Wants<T>): { id: string; value: readonly T[] } | null {
  for (const [id, value] of wants) if (sent.get(id) !== value) return { id, value };
  return null;
}

/** The lists without `id`'s, when it is still `value`. */
function without<T>(wants: Wants<T>, id: string, value: readonly T[]): Wants<T> {
  if (wants.get(id) !== value) return wants;
  const next = new Map(wants);
  next.delete(id);
  return next;
}

/** Sends through `send`, which resolves to whether the change was taken; a list refused is let go at once. Each ID has its own slot. */
export function wanted<T>(send: (id: string, value: readonly T[]) => Promise<boolean>): Wanted<T> {
  const wants = signal<Wants<T>>(new Map());
  let sending: Promise<boolean> | null = null;
  async function flush(): Promise<boolean> {
    await Promise.resolve(); // the ticks of one group come in one go
    let ok = true;
    const sent = new Map<string, readonly T[]>();
    for (let next = unsent(wants.value, sent); next !== null; next = unsent(wants.value, sent)) {
      const { id, value } = next;
      sent.set(id, value);
      ok = await send(id, value);
      if (!ok) wants.value = without(wants.value, id, value);
    }
    sending = null;
    return ok;
  }
  const of = (id: string): readonly T[] | undefined => wants.value.get(id);
  return {
    of,
    set(id, from, edit) {
      const base = of(id) ?? from;
      const next = edit(base);
      if (next === base) return sending ?? Promise.resolve(true);
      wants.value = new Map(wants.value).set(id, next);
      sending ??= flush();
      return sending;
    },
    settle() {
      if (sending === null) wants.value = new Map();
    },
  };
}
