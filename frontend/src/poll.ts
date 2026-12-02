// Asking Go the same thing again and again while something runs: how far a
// move, an update or a check of the start-up window is, how far a full
// check of the library is, the reading of the graphics card.

/** How a poll asks. */
export interface PollOptions<T> {
  /** How long between two asks, in ms. */
  every: number;
  /** Asks at once too, not only after `every`; true unless said. */
  now?: boolean;
  /** Says of an answer that it is the last: asking stops after it. */
  last?: (answer: T) => boolean;
  /** Takes a failed ask; without it, a failed ask is skipped. */
  fail?: (err: unknown) => void;
}

/** Asks `read` every so often and hands each answer to `take`. Returns the function that stops it. */
export function poll<T>(read: () => Promise<T>, take: (answer: T) => void, o: PollOptions<T>): () => void {
  let timer: ReturnType<typeof setInterval> | undefined;
  const ask = (): void => {
    read().then(
      (answer) => {
        take(answer);
        if (o.last?.(answer)) clearInterval(timer);
      },
      (err: unknown) => o.fail?.(err),
    );
  };
  if (o.now ?? true) ask();
  timer = setInterval(ask, o.every);
  return () => clearInterval(timer);
}
