// The dialogs of the extensions and the marketplace, and slow work that
// ends in one (a package downloaded, an extension read): one dialog shows
// at a time, so work that ends while another is open never takes its
// place. Each dialog's signal is made here, by dialogSignal, so whether
// one is open is asked in one place; a dialog's own slow work keeps the
// turn it was started in (turns).

import { effect, signal, type ReadonlySignal, type Signal } from "@preact/signals";

/** Every dialog made by dialogSignal; a signal, so an effect asking whether one is open hears of one made later. */
const dialogs = signal<readonly ReadonlySignal<unknown>[]>([]);

/** A place for a dialog: null while it is closed. */
export function dialogSignal<D extends object>(): Signal<D | null> {
  const at = signal<D | null>(null);
  dialogs.value = [...dialogs.peek(), at];
  return at;
}

/** Whether one of the dialogs is open. */
export const dialogOpen = (): boolean => dialogs.value.some((d) => d.value !== null);

/** Asks, once something asked for was read, whether the dialogs are as they were at the call: one opened meanwhile stays, and what was read is let go. */
export function unchanged(): () => boolean {
  const then = dialogs.value.map((d) => d.value);
  return () => dialogs.value.every((d, i) => d.value === then[i]);
}

/** Resolves once no dialog is open: at once when none is. What was waited for is then shown without taking another's place. */
export async function whenFree(): Promise<void> {
  while (dialogOpen())
    await new Promise<void>((free) => {
      const stop = effect(() => {
        if (dialogOpen()) return;
        free();
        queueMicrotask(() => stop());
      });
    });
}

/** The turns of one dialog: each time it opens, or is cancelled, is another. */
export interface Turns {
  next(): void;
  /** Whether the turn at the call is still the one: asked by work started in it, once it ends. */
  mine(): () => boolean;
}

/** The turns of a dialog whose own work runs while it is open. */
export function turns(): Turns {
  let turn = 0;
  return {
    next: () => void turn++,
    mine: () => {
      const at = turn;
      return () => turn === at;
    },
  };
}
