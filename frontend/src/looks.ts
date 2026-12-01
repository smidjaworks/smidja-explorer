// The look-only viewer over a screen's own list (design board 57): a
// double-click on a picture, or Enter on the one under the cursor, opens
// it over Review, Duplicates, Look-alikes, Find similar, Batches or an
// import's result, without moving to a folder. Each opener gives the
// screen's files in its order, the rows it has, and what happens when the
// viewer closes: the file ended on is chosen there. Only views call these.

import * as api from "./api";
import * as bl from "./batchlist";
import * as dupes from "./duplicates";
import * as lk from "./lookalikes";
import * as review from "./review";
import * as sel from "./selection";
import * as similar from "./similar";
import * as s from "./state";
import * as v from "./viewer";

/** Review (board 4): the group's files in the group's order as they were when it opened; the cursor follows the file shown, and Space ticks it where the group ticks files. */
export function lookInReview(id: number): void {
  const group = review.current();
  if (!group) return;
  // The viewer walks the group as it was when it opened: a list read again under it can neither empty it nor close it.
  const walked = review.fileIds();
  const onFile = (id: number): void => void review.moveToFile(id);
  v.openOver(
    {
      ids: () => walked,
      mode: "look",
      from: "review",
      name: review.groupName(group),
      rows: [...review.rows.value.values()],
      shown: onFile,
      closed: onFile,
      ...(review.ticksFiles(group) ? { tick: review.toggleTick } : {}),
    },
    id,
  );
}

/** Duplicates (board 12): the copies of the group shown, not those binned; the copy ended on is the one under the cursor. */
export function lookInDuplicates(id: number): void {
  const group = dupes.current();
  if (!group) return;
  const copies = (): number[] => {
    const now = dupes.current();
    return now ? dupes.cards(now).flatMap((c) => (dupes.isBinned(c.id) ? [] : [c.id])) : [];
  };
  const onCopy = (copy: number): void => void (dupes.cursor.value = copy);
  v.openOver(
    {
      ids: copies,
      mode: "look",
      from: "duplicates",
      rows: group.copies.map((c) => c.row),
      shown: onCopy,
      closed: onCopy,
    },
    id,
  );
}

/** Look-alikes (board 11): the files of the group shown, the one it is named by first; the file ended on is selected. */
export function lookInLookalikes(id: number): void {
  const rows = lk.files.value ?? [];
  v.openOver(
    {
      ids: () => (lk.files.value ?? []).map((r) => r.id),
      mode: "look",
      from: "lookalikes",
      rows,
      closed: (_id, index) => void (lk.selection.value = sel.only(index)),
    },
    id,
  );
}

/** The files a find similar tab walks: those asked about first, then those found, most alike first. */
function similarIds(tab: number): number[] {
  const search = similar.searchOf(tab);
  if (!search) return [];
  const found = search.found?.files.map((r) => r.id) ?? [];
  const asked = search.group ? [] : search.files.filter((f) => !found.includes(f));
  return [...asked, ...found];
}

/** Find similar (board 25): the file asked about leading, then the files found; the file ended on is selected among those found. */
export function lookInSimilar(tab: number, id: number): void {
  const search = similar.searchOf(tab);
  if (!search) return;
  const closed = (file: number): void => {
    const index = similar.searchOf(tab)?.found?.files.findIndex((r) => r.id === file) ?? -1;
    if (index >= 0) similar.click(tab, index, { ctrlKey: false, shiftKey: false });
  };
  v.openOver(
    {
      ids: () => similarIds(tab),
      mode: "look",
      from: "similar",
      rows: [...search.rows, ...(search.found?.files ?? [])],
      closed,
    },
    id,
  );
}

/** Batches (board 52): the files of the batch, oldest first, read when asked; the batch's row stays chosen. */
export async function lookInBatch(batch: api.Batch, id: number, name: string): Promise<void> {
  let files: number[];
  try {
    files = await api.batchFiles(batch.id);
  } catch (err) {
    s.complain(err);
    return;
  }
  const rows = [...bl.pictures.value.values()];
  v.openOver({ ids: () => files, mode: "look", from: "batches", name, rows, closed: () => undefined }, id);
}

/** An import's result (board 54): the files of the folder it made, by name; the dialog comes back with the file ended on chosen. */
export function lookInImport(files: readonly number[], id: number, name: string, closed: (id: number) => void): void {
  v.openOver({ ids: () => files, mode: "look", from: "import", name, closed }, id);
}
