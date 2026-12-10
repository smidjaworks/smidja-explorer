// A change to a dialog held in a signal, made only while a dialog of that
// kind is open: what a box ticked or a field typed changes in it.

import type { Signal } from "@preact/signals";

/** A dialog of one kind of a union of dialogs. */
export type Of<D extends { kind: string }, K extends D["kind"]> = Extract<D, { kind: K }>;

const isKind = <D extends { kind: string }, K extends D["kind"]>(d: D, kind: K): d is Of<D, K> => d.kind === kind;

/** Changes the dialog open in `at`, when it is of `kind`, by what `patch` gives from it. */
export function patchDialog<D extends { kind: string }, K extends D["kind"]>(
  at: Signal<D | null>,
  kind: K,
  patch: (d: Of<D, K>) => Partial<Of<D, K>>,
): void {
  const d = at.value;
  if (d !== null && isKind(d, kind)) at.value = { ...d, ...patch(d) };
}
