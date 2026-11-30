// The speed and the time left of a download (board 9, Q5), from the bytes
// each models.changed event reports: the samples of the last few seconds.

/** The bytes done at a moment. */
export interface Sample {
  done: number;
  atMs: number;
}

/** How far back the speed looks. */
export const WINDOW_MS = 10_000;

/** The samples with one more, those older than the window dropped; a smaller count starts again (a new download). */
export function withSample(samples: readonly Sample[], next: Sample): Sample[] {
  const last = samples[samples.length - 1];
  if (last && next.done < last.done) return [next];
  return [...samples.filter((s) => next.atMs - s.atMs <= WINDOW_MS), next];
}

/** Bytes a second over the samples; null until two samples a second apart. */
export function bytesPerSecond(samples: readonly Sample[]): number | null {
  const first = samples[0];
  const last = samples[samples.length - 1];
  if (!first || !last || last.atMs - first.atMs < 1000) return null;
  return ((last.done - first.done) * 1000) / (last.atMs - first.atMs);
}

/** Seconds until total at the speed of the samples; null when there is no speed. */
export function secondsLeft(samples: readonly Sample[], total: number): number | null {
  const speed = bytesPerSecond(samples);
  const last = samples[samples.length - 1];
  if (speed === null || speed <= 0 || !last) return null;
  return Math.max(0, Math.ceil((total - last.done) / speed));
}
