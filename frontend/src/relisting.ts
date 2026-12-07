// The asks to list the open folder again. sorting.ts and filtering.ts hold
// how the folder is listed and change it; state.ts, which opens and lists
// the folders, reads both, so they cannot import it. They ask through here,
// and state.ts answers (`listedBy`) when it loads. Nothing is listed while
// no lister is there: no folder is open then either.

/** What lists the open folder: state.ts. */
export interface Lister {
  /** The open folder's ID; undefined while none is open. */
  dir(): number | undefined;
  /** Lists the open folder again from the top, without reading it from the disk; a list waiting for the typing is let go. */
  relist(): void;
  /** Lists it again this long after the last ask, unless a navigation starts first. */
  relistAfter(ms: number): void;
  /** Lists it again in the order now chosen, read from the disk as a refresh reads it. */
  resort(): void;
}

let lister: Lister | null = null;

/** state.ts answers the asks from now on. */
export function listedBy(by: Lister): void {
  lister = by;
}

/** The open folder's ID; undefined while none is open. */
export const openDir = (): number | undefined => lister?.dir();

/** Lists the open folder again from the top, without reading it from the disk. */
export const relist = (): void => lister?.relist();

/** Lists the open folder again this long after the last ask: the list follows the typing a moment after the last key. */
export const relistAfter = (ms: number): void => lister?.relistAfter(ms);

/** Lists the open folder again in the order now chosen. */
export const resort = (): void => lister?.resort();
