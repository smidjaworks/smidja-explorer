// The keys of the folder tree, as a tree of the system takes them: Up and
// Down to the row above and below, Home and End to the first and the last,
// Right to unfold a folder and then to its first folder, Left to fold it and
// then to the folder it is in, and typing to the next row whose name starts
// with what was typed. Pure: a press and the rows in, what to do out.

/** What the keys read of a row. */
export interface KeyRow {
  readonly name: string;
  readonly depth: number;
  readonly expanded: boolean;
  /** It has folders inside, so it unfolds. */
  readonly folds: boolean;
}

/** What a press does: put the focus on a row, or unfold or fold the row it is on. */
export type TreeMove = { readonly focus: number } | { readonly unfold: number } | { readonly fold: number };

/** How long apart two letters typed are still one name. */
export const TYPE_AHEAD_MS = 700;

/** The folder a row is in: the nearest row above it one level up; -1 for a root. */
function parentOf(rows: readonly KeyRow[], at: number): number {
  const depth = rows[at]?.depth ?? 0;
  for (let i = at - 1; i >= 0; i--) if ((rows[i]?.depth ?? 0) < depth) return i;
  return -1;
}

/** Right: unfold a folded folder; on an unfolded one, to the first folder inside. */
function right(rows: readonly KeyRow[], at: number): TreeMove | undefined {
  const row = rows[at];
  if (!row?.folds) return undefined;
  if (!row.expanded) return { unfold: at };
  const next = rows[at + 1];
  return next !== undefined && next.depth > row.depth ? { focus: at + 1 } : undefined;
}

/** Left: fold an unfolded folder; on a folded one, to the folder it is in. */
function left(rows: readonly KeyRow[], at: number): TreeMove | undefined {
  if (rows[at]?.expanded === true && rows[at]?.folds === true) return { fold: at };
  const up = parentOf(rows, at);
  return up < 0 ? undefined : { focus: up };
}

/** What a key without Ctrl or Alt does on the row at `at`; undefined for a key the tree does not take. */
export function treeMove(rows: readonly KeyRow[], at: number, key: string): TreeMove | undefined {
  const last = rows.length - 1;
  if (last < 0) return undefined;
  switch (key) {
    case "ArrowDown":
      return { focus: Math.min(at + 1, last) };
    case "ArrowUp":
      return { focus: Math.max(at - 1, 0) };
    case "Home":
      return { focus: 0 };
    case "End":
      return { focus: last };
    case "ArrowRight":
      return right(rows, at);
    case "ArrowLeft":
      return left(rows, at);
  }
  return undefined;
}

/** The next row after `at`, going round, whose name starts with what was typed; the row itself when it is the only one. -1 for none. */
export function typedTo(rows: readonly KeyRow[], at: number, typed: string): number {
  const want = typed.toLocaleLowerCase();
  // One letter typed again goes on to the next such row; more letters stay on the row while it still fits.
  const from = typed.length > 1 ? at : at + 1;
  for (let step = 0; step < rows.length; step++) {
    const i = (from + step) % rows.length;
    if (rows[i]?.name.toLocaleLowerCase().startsWith(want) === true) return i;
  }
  return -1;
}

/** Whether a key types a letter for the type-ahead: one character, no Ctrl, Alt or Windows key, and not a space. */
export const typesALetter = (e: Pick<KeyboardEvent, "key" | "ctrlKey" | "altKey" | "metaKey">): boolean =>
  e.key.length === 1 && e.key !== " " && !e.ctrlKey && !e.altKey && !e.metaKey;
