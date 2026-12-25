// A question that asks one name and makes something of it: New collection,
// Save as a view. It stays open while Go answers, as a name that is taken
// is said under its field, and one answer is on its way at a time: Enter
// pressed twice makes one thing, and an answer that comes after the
// question was closed opens nothing.

import { type Signal } from "@preact/signals";
import * as api from "./api";
import { errorText } from "./i18n";
import { question, type Opened } from "./question";

/** What every such question holds: the name typed, and why the last one was refused, "" for no reason. */
export interface Named {
  readonly name: string;
  readonly refused: string;
}

export interface Naming<T extends Named> {
  /** What is asked; null while the question is closed. */
  readonly asking: Signal<T | null>;
  /** Opens it. */
  ask(on: T): void;
  /** The name typed: what was refused is no longer said. */
  typeName(name: string): void;
  /** Closes it: nothing is made. */
  cancel(): void;
  /**
   * Makes the thing with `call` and closes the question; a refusal is said
   * in it. Resolves to what was made, or undefined when it was refused, when
   * nothing is asked, or when an answer is on its way already.
   */
  answer<R>(call: (asked: T) => Promise<R>): Promise<R | undefined>;
}

/** A question for a name, closed. */
export function naming<T extends Named>(): Naming<T> {
  const { asking, ask, cancel } = question<T>();
  let open: Opened<T> | null = null;
  let sending: Opened<T> | null = null;
  return {
    asking,
    cancel,
    ask(on) {
      open = ask(on);
    },
    typeName(name) {
      if (asking.value) asking.value = { ...asking.value, name, refused: "" };
    },
    async answer(call) {
      const asked = asking.value;
      const mine = open;
      if (!asked || !mine || sending === mine) return undefined;
      sending = mine;
      try {
        const made = await call(asked);
        mine.close();
        return made;
      } catch (err) {
        const refused: Partial<Named> = { refused: errorText(api.toApiError(err)) };
        mine.fill(refused as Partial<T>);
        return undefined;
      } finally {
        if (sending === mine) sending = null;
      }
    },
  };
}
