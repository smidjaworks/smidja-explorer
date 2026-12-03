// A read from Go that follows what a component shows (the text typed in a
// field, the files of a group): read again whenever its key changes, only
// the newest answer taken, none after the component goes.

import { useEffect, useRef, useState } from "preact/hooks";
import { latest } from "../latest";

/** The newest answer, with the key it was read for. */
export interface Read<T> {
  key: string;
  value: T;
}

/**
 * Reads with `read` whenever `key` changes; null `read` reads nothing. A
 * failure leaves the last answer, or gives `fallback(key)` when there is
 * one. Null until the first answer.
 */
export function useLatestRead<T>(
  key: string,
  read: (() => Promise<T>) | null,
  fallback?: (key: string) => T,
): Read<T> | null {
  const [answer, setAnswer] = useState<Read<T> | null>(null);
  const reads = useRef(latest());
  const wanted = read !== null;
  useEffect(() => {
    if (!read) return undefined;
    void reads.current.read(
      read,
      (value) => setAnswer({ key, value }),
      () => fallback && setAnswer({ key, value: fallback(key) }),
    );
    return undefined;
  }, [key, wanted]);
  useEffect(() => () => reads.current.drop(), []);
  return answer;
}
