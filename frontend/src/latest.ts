// Reads whose answers count only while they are the newest. A read that is
// asked again before its answer came (a list read after every change, the
// detail of a file read on an event and after a tag) can be answered out of
// order; the older answer must not overwrite the newer one.

/** A run of reads of the same thing: only the answer of the newest is taken. */
export interface Latest {
  /**
   * Calls `read`. Its answer goes to `take` and a failure to `fail`, but
   * only while no newer read was started and the reads were not dropped
   * meanwhile. Resolves once the answer is dealt with.
   */
  read<T>(read: () => Promise<T>, take: (answer: T) => void, fail?: (err: unknown) => void): Promise<void>;
  /** Drops the reads under way: their answers are not taken. */
  drop(): void;
}

/** A new run of reads. */
export function latest(): Latest {
  let newest = 0;
  return {
    async read(read, take, fail) {
      const mine = ++newest;
      const answer = await read().then(
        (value) => ({ value }),
        (err: unknown) => {
          if (mine === newest) fail?.(err);
          return undefined;
        },
      );
      if (answer && mine === newest) take(answer.value);
    },
    drop() {
      newest++;
    },
  };
}
