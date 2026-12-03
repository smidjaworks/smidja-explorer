// How long a read may take before a screen shows that it waits: the
// wait-slow token (board 110). Under it nothing changes; past it the old
// content stays dimmed with a bar, or a first read draws its rows' places
// (Table `loading`). One wait for every read: the folder's, the file log's,
// a tool tab's.

import { useEffect, useState } from "preact/hooks";

/** The wait-slow token, in milliseconds (tokens.json). */
export const WAIT_SLOW_MS = 150;

/** False until `on` has lasted WAIT_SLOW_MS (or `ms`), then true; false again once `on` goes. */
export function useWaited(on: boolean, ms: number = WAIT_SLOW_MS): boolean {
  const [past, setPast] = useState<boolean>(false);
  useEffect(() => {
    setPast(false);
    if (!on) return undefined;
    const timer = setTimeout(() => setPast(true), ms);
    return () => clearTimeout(timer);
  }, [on, ms]);
  return on && past;
}
