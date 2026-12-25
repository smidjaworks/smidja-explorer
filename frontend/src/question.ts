// A question that opens first and is filled by a later answer: a dialog
// over a signal, Go asked for its counts or its rows meanwhile. The answer
// goes into the question it was read for, and a failure closes that one
// alone: one closed, or another opened since, is left as it is. What may be
// stopped in Go, or stays open to show its failure, is not one of these.

import { signal, type Signal } from "@preact/signals";

/** One time the question was opened, for what is read for it. */
export interface Opened<T extends object> {
  /** Puts more into the question, unless it was closed or another was opened since. */
  fill(patch: Partial<T>): void;
  /** Closes it, unless it was closed or another was opened since; says whether it did. */
  close(): boolean;
}

/** A question asked in a dialog. */
export interface Question<T extends object> {
  /** What is asked about; null while the question is closed. */
  readonly asking: Signal<T | null>;
  /** Opens it, in place of the one open. */
  ask(on: T): Opened<T>;
  /** Closes it: the answer was no. */
  cancel(): void;
  /** Closes it and hands over what it was about: the answer was yes. */
  take(): T | null;
}

/** A question, closed. */
export function question<T extends object>(): Question<T> {
  const asking = signal<T | null>(null);
  let turn = 0;
  const cancel = (): void => {
    turn++;
    asking.value = null;
  };
  return {
    asking,
    cancel,
    ask(on) {
      const mine = ++turn;
      asking.value = on;
      const still = (): T | null => (turn === mine ? asking.value : null);
      return {
        fill(patch) {
          const now = still();
          if (now) asking.value = { ...now, ...patch };
        },
        close() {
          if (!still()) return false;
          cancel();
          return true;
        },
      };
    },
    take() {
      const now = asking.value;
      cancel();
      return now;
    },
  };
}
