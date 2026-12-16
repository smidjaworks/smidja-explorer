// What Go says of each row on screen about the search shown: where it
// matched (searching.ts), how a person was found in it (personsearch.ts),
// its palette (palettes.ts). Asked for the rows drawn only, each once for
// the text searched; the answers of another text go, and so does an answer
// or a failure that comes after the text changed.

import { signal, type ReadonlySignal } from "@preact/signals";
import * as problem from "./problem";

/** What Go said of the rows drawn, for the text searched. */
export interface RowAnswers<A> {
  /** Goes up when answers arrive or go, so the rows draw again. */
  readonly version: ReadonlySignal<number>;
  /** These rows are drawn while `text` is searched, "" for no such search: those not asked about yet are. */
  need(text: string, ids: readonly number[]): void;
  /** What was said of a row for `text`: null when there is nothing on it, undefined while not known or with no such search. */
  of(text: string, id: number): A | null | undefined;
}

/** Answers read by `read`, by file; a file it leaves out has nothing. */
export function rowAnswers<A>(read: (ids: number[], text: string) => Promise<ReadonlyMap<number, A>>): RowAnswers<A> {
  const version = signal(0);
  const held = new Map<number, A | null>();
  const asked = new Set<number>();
  let heldFor = "";

  const follow = (text: string): void => {
    if (text === heldFor) return;
    heldFor = text;
    held.clear();
    asked.clear();
    version.value++;
  };
  const ask = async (text: string, ids: number[]): Promise<void> => {
    for (const id of ids) asked.add(id);
    try {
      const got = await read(ids, text);
      if (text !== heldFor) return;
      for (const id of ids) held.set(id, got.get(id) ?? null);
      version.value++;
    } catch (err) {
      if (text !== heldFor) return;
      for (const id of ids) asked.delete(id);
      problem.complain(err);
    }
  };
  return {
    version,
    need(text, ids) {
      follow(text);
      const missing = text === "" ? [] : ids.filter((id) => !asked.has(id));
      if (missing.length > 0) void ask(text, missing);
    },
    of(text, id) {
      void version.value;
      return text === "" || text !== heldFor ? undefined : held.get(id);
    },
  };
}
