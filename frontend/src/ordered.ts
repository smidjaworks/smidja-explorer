// A read of one thing that is asked again while it runs (a list read at
// the start and after a change): the newest answer is taken, whichever
// comes last (latest.ts), and why it failed is kept until it works
// (apiError.ts). Apart from a change's refusal, which a read that works
// must not put away.

import type { ReadonlySignal } from "@preact/signals";
import { failure, type ApiError } from "./apiError";
import { latest } from "./latest";

/** The reads of one thing, in order. */
export interface Ordered {
  /** Why the newest read failed; null while none has, and once one works. */
  readonly failed: ReadonlySignal<ApiError | null>;
  /** Reads into a signal, unless a newer read is asked meanwhile; resolves once the newest is in, to whether that one worked. */
  read<T>(into: { value: T }, call: () => Promise<T>): Promise<boolean>;
  /** Drops the reads under way and the failure: what they were for is no longer shown. */
  drop(): void;
}

/** A new run of reads of one thing. */
export function ordered(): Ordered {
  const reads = latest();
  const why = failure();
  let newest: Promise<boolean> = Promise.resolve(false);
  return {
    failed: why.error,
    read(into, call) {
      let ok = false;
      const asked = reads.read(
        call,
        (answer) => {
          into.value = answer;
          why.dismiss();
          ok = true;
        },
        (err) => why.fail(err),
      );
      const mine: Promise<boolean> = asked.then(() => (newest === mine ? ok : newest));
      newest = mine;
      return mine;
    },
    drop() {
      reads.drop();
      why.dismiss();
      newest = Promise.resolve(false);
    },
  };
}
