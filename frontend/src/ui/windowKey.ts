// The keys of the whole window: a handler that hears every keydown while
// the component that asked for it is mounted.

import { useEffect } from "preact/hooks";
import { useLatest } from "./latest";

/** Calls `handler` on every key pressed in the window while the component is mounted; the newest handler is the one called. */
export function useWindowKey(handler: (event: KeyboardEvent) => void): void {
  const latest = useLatest(handler);
  useEffect(() => {
    const onKey = (event: KeyboardEvent): void => latest.current(event);
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);
}
