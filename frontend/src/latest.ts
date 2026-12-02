// Reads whose answers count only while they are the newest. A read that is
// asked again before its answer came (a list read after every change, the
// detail of a file read on an event and after a tag) can be answered out of
// order; the older answer must not overwrite the newer one. A read that can
// be stopped (a call to Go, api.Stoppable) is stopped once a newer one
// starts or the run is dropped: a slow method's context then ends in Go.

/** A run of reads of the same thing: only the answer of the newest is taken. */
export interface Latest {
  /**
   * Calls `read`. Its answer goes to `take` and a failure to `fail`, but
   * only while no newer read was started meanwhile. Resolves once the
   * answer is dealt with.
   */
  read<T>(read: () => Promise<T>, take: (answer: T) => void, fail?: (err: unknown) => void): Promise<void>;
  /** Drops the answer of every read under way, and stops the newest if it can be: none of them is taken. */
  drop(): void;
}

/** A new run of reads. */
export function latest(): Latest {
  let newest = 0;
  let stopNewest = (): void => undefined;
  return {
    async read(read, take, fail) {
      stopNewest();
      const mine = ++newest;
      const asked = read();
      stopNewest = stopperOf(asked);
      const answer = await asked.then(
        (value) => ({ value }),
        (err: unknown) => {
          if (mine === newest) fail?.(err);
          return undefined;
        },
      );
      if (answer && mine === newest) take(answer.value);
    },
    drop() {
      stopNewest();
      newest++;
    },
  };
}

/** What stops a read: its promise's cancel when it has one (a call to Go), else nothing. */
export function stopperOf(asked: Promise<unknown>): () => void {
  if (!("cancel" in asked)) return () => undefined;
  const cancel = asked.cancel;
  return typeof cancel === "function" ? () => void Reflect.apply(cancel, asked, []) : () => undefined;
}
