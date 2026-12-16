// A list of groups read from Go a page at a time: Duplicates, Look-alikes
// and Review. A load reads the groups shown again, at least a page, in as
// many calls as it takes; "Show more" reads a page further. Only the newest
// read is taken, and a read a newer one supersedes is stopped: its call to
// Go ends, and it asks no more. An answer runs, then the list is read again.

import { signal, type Signal } from "@preact/signals";
import { toApiError, type ApiError, type Stoppable } from "./api";
import { latest, stopperOf } from "./latest";
import * as problem from "./problem";

/** What Go answers for a page: the groups, and how many there are in all. */
export interface GroupPage<G> {
  readonly groups: readonly G[];
  readonly total: number;
}

/** The group of a page. */
export type GroupOf<P extends GroupPage<unknown>> = P["groups"][number];

/**
 * Reads groups from `offset` until there are `want` of them and `until`
 * holds of them, or none is left; one call asks for at most `callMax`. The
 * answer is the last page's with every group read. Stopping it stops the
 * call under way, and no other is made.
 */
export function readGroups<P extends GroupPage<unknown>>(
  read: (offset: number, n: number) => Promise<P>,
  offset: number,
  want: number,
  callMax: number,
  until: (got: readonly GroupOf<P>[]) => boolean = () => true,
): Stoppable<P> {
  let stopped = false;
  let stopCall = (): void => undefined;
  const run = async (): Promise<P> => {
    const out: GroupOf<P>[] = [];
    let wanted = want;
    for (;;) {
      if (stopped) throw new Error("stopped");
      const asked = read(offset + out.length, Math.max(1, Math.min(callMax, wanted - out.length)));
      stopCall = stopperOf(asked);
      const page = await asked;
      out.push(...page.groups);
      if (page.groups.length === 0 || offset + out.length >= page.total) return { ...page, groups: out };
      if (out.length >= wanted && until(out)) return { ...page, groups: out };
      if (out.length >= wanted) wanted = out.length + callMax; // what `until` seeks is further on
    }
  };
  return Object.assign(run(), {
    cancel() {
      stopped = true;
      stopCall();
    },
  });
}

/** What a list of groups is read with, and what takes the answers. */
export interface PagedGroupsOptions<P extends GroupPage<unknown>, Q> {
  /** What a read asks with, fixed as it starts: the find, the kind, the order. */
  query: () => Q;
  /** One call to Go: `n` groups from `offset`. */
  read: (q: Q, offset: number, n: number) => Promise<P>;
  /** How many groups are read first, and how many "Show more" adds. */
  page: number;
  /** The most groups one call returns. */
  callMax: number;
  /** A read goes on until this holds of the groups read too, such as the group sought being among them. */
  until?: (q: Q, got: readonly GroupOf<P>[]) => boolean;
  /** Takes a read of the list from its start; it puts the groups and the total in place. */
  took: (page: P) => void;
  /**
   * How "Show more" reads: the groups after those shown, added to them
   * ("after"), or the list again from its start, a page longer, for `took`
   * ("again"), so that a list that moved since is neither skipped nor read twice.
   */
  more: "after" | "again";
  /** What else a page added after those shown says, such as the count for the sidebar. */
  added?: (page: P) => void;
  /** Takes a failed read the screen shows in a way of its own, such as no model; true when it did. Any other failure is `failed`. */
  fail?: (err: unknown) => boolean;
}

/** A list of groups read a page at a time. */
export interface PagedGroups<G> {
  /** The groups read so far; null while they are read. */
  readonly groups: Signal<readonly G[] | null>;
  /** How many groups there are in all. */
  readonly total: Signal<number>;
  /** Why the last read failed; null once one succeeds. In place of the list while none was read, above it after. */
  readonly failed: Signal<ApiError | null>;
  /** Reads the groups shown again, at least a page. */
  load(): Promise<void>;
  /** Shows a page more. */
  more(): Promise<void>;
  /** Runs an answer, then reads the list again; a refusal shows as the window's problem. Resolves to whether it worked. */
  answer(call: () => Promise<unknown>): Promise<boolean>;
  /**
   * Its tab was closed: the groups read past the first page go, but for those up to `shown`, the
   * group shown. The first page stays, so the tab opened again shows it at once and reads it afresh as before.
   */
  trim(shown: G | undefined): void;
  /** Lets the groups go until the next read: files in them are hidden this moment. */
  forget(): void;
}

/** A new list of groups, not read yet. */
export function pagedGroups<P extends GroupPage<unknown>, Q>(o: PagedGroupsOptions<P, Q>): PagedGroups<GroupOf<P>> {
  const groups = signal<readonly GroupOf<P>[] | null>(null);
  const total = signal(0);
  const failed = signal<ApiError | null>(null);
  const reads = latest();
  let current = false; // the groups held are those of the last load asked for
  const took = (page: P): void => {
    current = true;
    failed.value = null;
    o.took(page);
  };
  const fail = (err: unknown): void => {
    if (o.fail?.(err) !== true) failed.value = toApiError(err);
  };
  const from = (q: Q, offset: number, want: number): Stoppable<P> => {
    const until = o.until;
    return readGroups((at, n) => o.read(q, at, n), offset, want, o.callMax, until && ((got) => until(q, got)));
  };
  const load = (want = Math.max(o.page, groups.value?.length ?? 0)): Promise<void> => {
    const q = o.query();
    current = false;
    return reads.read(() => from(q, 0, want), took, fail);
  };
  const after = (): Promise<void> => {
    const shown = groups.value ?? [];
    const q = o.query();
    const add = (page: P): void => {
      failed.value = null;
      groups.value = [...shown, ...page.groups];
      total.value = page.total;
      o.added?.(page);
    };
    return reads.read(() => from(q, shown.length, o.page), add, fail);
  };
  return {
    groups,
    total,
    failed,
    load: () => load(),
    // Groups of an older load are not added to: the list is read again, a page longer.
    more: () => (o.more === "after" && current ? after() : load((groups.value?.length ?? 0) + o.page)),
    async answer(call) {
      const done = await problem.attempt(call);
      await load();
      return done;
    },
    trim(shown) {
      const held = groups.value;
      if (held === null) return;
      const keep = Math.max(o.page, shown === undefined ? 0 : held.indexOf(shown) + 1);
      if (held.length > keep) groups.value = held.slice(0, keep);
    },
    forget: () => void (groups.value = null),
  };
}
