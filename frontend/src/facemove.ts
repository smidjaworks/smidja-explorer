// The cursor in the Faces view's grid (board 163): a person's Suggested and
// Confirmed are two parts of one grid, and the arrows go through both, as
// Review's arrows go through its files. The place of a face counts through
// every part; the parts share the width, so each has as many columns. Pure:
// lengths and a place in, a place out.

/** The keys that move the cursor. */
export type MoveKey = "ArrowLeft" | "ArrowRight" | "ArrowUp" | "ArrowDown" | "Home" | "End";

const MOVES: readonly string[] = ["ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown", "Home", "End"];

/** Whether a key moves the cursor. */
export const isMoveKey = (key: string): key is MoveKey => MOVES.includes(key);

/** Where a place is: its part, and its place in the part. */
interface Spot {
  part: number;
  at: number;
}

/** The part and the place in it of a place counted through every part; undefined past the end. */
function spotOf(lengths: readonly number[], index: number): Spot | undefined {
  let left = index;
  for (let part = 0; part < lengths.length; part++) {
    const n = lengths[part] ?? 0;
    if (left < n) return { part, at: left };
    left -= n;
  }
  return undefined;
}

/** The place counted through every part of a place in a part. */
function indexOf(lengths: readonly number[], spot: Spot): number {
  let before = 0;
  for (let part = 0; part < spot.part; part++) before += lengths[part] ?? 0;
  return before + spot.at;
}

/** The next part with a face, from `part` the way `step` goes; undefined for none. */
function partWithFaces(lengths: readonly number[], part: number, step: 1 | -1): number | undefined {
  for (let p = part + step; p >= 0 && p < lengths.length; p += step) if ((lengths[p] ?? 0) > 0) return p;
  return undefined;
}

/** One row down: the same column, the last face of a shorter last row, else the first row of the next part. */
function down(lengths: readonly number[], { part, at }: Spot, cols: number): Spot {
  const n = lengths[part] ?? 0;
  const row = Math.floor(at / cols);
  if ((row + 1) * cols < n) return { part, at: Math.min(at + cols, n - 1) };
  const next = partWithFaces(lengths, part, 1);
  if (next === undefined) return { part, at };
  return { part: next, at: Math.min(at % cols, (lengths[next] ?? 1) - 1) };
}

/** One row up: the same column, else the last row of the part before, the column kept where it can be. */
function up(lengths: readonly number[], { part, at }: Spot, cols: number): Spot {
  if (at >= cols) return { part, at: at - cols };
  const before = partWithFaces(lengths, part, -1);
  if (before === undefined) return { part, at };
  const n = lengths[before] ?? 0;
  const lastRow = Math.floor((n - 1) / cols) * cols;
  return { part: before, at: Math.min(lastRow + (at % cols), n - 1) };
}

/**
 * Where a key takes the cursor among the faces of the parts, `cols` to a row:
 * Left and Right one face, through the parts; Up and Down one row, from one
 * part to the next at the same column; Home and End the first and the last.
 * With no cursor yet, any key goes to the first face. -1 with no face.
 */
export function moveIn(lengths: readonly number[], cols: number, cursor: number, key: MoveKey): number {
  const total = lengths.reduce((a, b) => a + b, 0);
  if (total === 0) return -1;
  const here = cursor < 0 ? undefined : spotOf(lengths, cursor);
  if (!here) return 0;
  const c = Math.max(1, cols);
  switch (key) {
    case "ArrowLeft":
      return Math.max(0, cursor - 1);
    case "ArrowRight":
      return Math.min(total - 1, cursor + 1);
    case "Home":
      return 0;
    case "End":
      return total - 1;
    case "ArrowDown":
      return indexOf(lengths, down(lengths, here, c));
    case "ArrowUp":
      return indexOf(lengths, up(lengths, here, c));
  }
}

/** The part a place counted through every part is in, and its place there; undefined past the end. */
export const partAt = (lengths: readonly number[], index: number): { part: number; at: number } | undefined =>
  index < 0 ? undefined : spotOf(lengths, index);
