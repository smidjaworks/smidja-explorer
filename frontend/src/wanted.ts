// The latest list the owner wants for one thing (an extension's grant, its
// scope), sent one change at a time: the ticks made at once (a group's
// tick) go as one, each tick starts from the last one wanted, not from the
// list read before it, and what is wanted is shown until the list read
// back replaces it.

import { signal } from "@preact/signals";

/** A list wanted for one thing, by its ID. */
interface Want<T> {
  id: string;
  value: readonly T[];
}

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

/** Sends through `send`, which resolves to whether the change was taken; a list refused is let go at once. */
export function wanted<T>(send: (id: string, value: readonly T[]) => Promise<boolean>): Wanted<T> {
  const want = signal<Want<T> | null>(null);
  let sending: Promise<boolean> | null = null;
  async function flush(): Promise<boolean> {
    await Promise.resolve(); // the ticks of one group come in one go
    let ok = true;
    let sent: Want<T> | null = null;
    for (let next = want.value; next !== null && next !== sent; next = want.value) {
      const now: Want<T> = next;
      sent = now;
      ok = await send(now.id, now.value);
    }
    if (!ok) want.value = null;
    sending = null;
    return ok;
  }
  const of = (id: string): readonly T[] | undefined => (want.value?.id === id ? want.value.value : undefined);
  return {
    of,
    set(id, from, edit) {
      const base = of(id) ?? from;
      const next = edit(base);
      if (next === base) return sending ?? Promise.resolve(true);
      want.value = { id, value: next };
      sending ??= flush();
      return sending;
    },
    settle() {
      if (sending === null) want.value = null;
    },
  };
}
