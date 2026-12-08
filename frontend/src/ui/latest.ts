import type { RefObject } from "preact";
import { useRef } from "preact/hooks";

/**
 * The newest value given, in a ref that stays the same: an effect or a
 * listener reads the parent's latest callback through it without naming the
 * callback as a dependency, so a handler that is new on every draw neither
 * starts a timer again nor tells the same thing twice.
 */
export function useLatest<T>(value: T): RefObject<T> {
  const latest = useRef(value);
  latest.current = value;
  return latest;
}
