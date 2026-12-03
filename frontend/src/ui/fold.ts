import { useControlled } from "./controlled";

/** Whether a heading folds, whether it is open now, and the press that turns it. */
export interface Fold {
  folds: boolean;
  open: boolean;
  toggle: () => void;
}

/**
 * The fold of a heading: kept by the parent when it gives open, else here,
 * starting at defaultOpen (open when not given). It folds at all only with
 * open, defaultOpen or onToggle.
 */
export function useFold(
  open: boolean | undefined,
  defaultOpen: boolean | undefined,
  onToggle: ((open: boolean) => void) | undefined,
): Fold {
  const [now, set] = useControlled<boolean>(open, defaultOpen ?? true, onToggle);
  const folds = open !== undefined || defaultOpen !== undefined || onToggle !== undefined;
  return { folds, open: now, toggle: () => set(!now) };
}
