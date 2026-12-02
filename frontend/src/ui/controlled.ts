import { useState } from "preact/hooks";

/**
 * A value the parent keeps when it gives one, else kept here from `initial`:
 * the value now, and the setter, which keeps it here only while the parent
 * gives none and always tells `onChange`. The one copy of this pattern
 * (Heading's and Disclosure's fold, MenuButton's open, SegmentedControl's
 * choice, Table's chosen row).
 */
export function useControlled<T>(
  value: T | undefined,
  initial: T,
  onChange?: (value: T) => void,
): [T, (value: T) => void] {
  const [own, setOwn] = useState<T>(initial);
  const now = value === undefined ? own : value;
  const set = (next: T): void => {
    if (value === undefined) setOwn(next);
    onChange?.(next);
  };
  return [now, set];
}
