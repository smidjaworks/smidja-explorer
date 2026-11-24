// What a folder shows, as one list: its subfolders first, then its files. An
// entry's index counts through both, and that index is what the selection
// and the keyboard work with. Pure, and nothing here copies the lists.

/** One thing in the open folder: a subfolder, or a file by its ID. */
export type Entry<D> = { readonly kind: "dir"; readonly dir: D } | { readonly kind: "file"; readonly id: number };

/** A run of indexes, both ends included. */
export interface Span {
  readonly from: number;
  readonly to: number;
}

/** The IDs of what is selected, apart by kind and in the order shown. */
export interface Picked {
  files: number[];
  dirs: number[];
}

/** The entry at an index, or undefined past the end. */
export function entryAt<D>(dirs: readonly D[], files: readonly number[], index: number): Entry<D> | undefined {
  const dir = dirs[index];
  if (dir !== undefined) return { kind: "dir", dir };
  const id = index < 0 ? undefined : files[index - dirs.length];
  return id === undefined ? undefined : { kind: "file", id };
}

/** The IDs under some spans of indexes. It reads only what the spans cover. */
export function pick(dirIds: readonly number[], files: readonly number[], spans: readonly Span[]): Picked {
  const picked: Picked = { files: [], dirs: [] };
  const folders = dirIds.length;
  for (const { from, to } of spans) {
    // Not push(...): a spread of 150,000 arguments overflows the stack.
    if (from < folders) picked.dirs = picked.dirs.concat(dirIds.slice(from, to + 1));
    const first = Math.max(from, folders) - folders;
    const end = to + 1 - folders;
    if (end > first) picked.files = picked.files.concat(files.slice(first, end));
  }
  return picked;
}
