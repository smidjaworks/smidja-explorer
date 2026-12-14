// The look-only viewer over a screen's own list (design board 57): a
// double-click on a picture, or Enter on the one under the cursor, opens
// it over Review, Duplicates, Look-alikes, Find similar, Batches, an
// import's result, Images for a tag or Descriptions, without moving to a
// folder: Back and Escape return to that screen, never to a folder's tab. Each opener gives the
// screen's files in its order, the rows it has, and what happens when the
// viewer closes: the file ended on is chosen there. Only views call these.

import * as api from "./api";
import * as bl from "./batchlist";
import * as rd from "./descriptionsreading";
import * as dv from "./descriptionsview";
import * as dupes from "./duplicates";
import * as fp from "./faceparts";
import * as fw from "./facewalk";
import * as lk from "./lookalikes";
import * as review from "./review";
import * as sel from "./selection";
import * as similar from "./similar";
import * as problem from "./problem";
import * as tf from "./tagfiles";
import * as tm from "./tagmatch";
import * as v from "./viewer";
import * as vr from "./viewerreview";

/** Review (board 4): the group's files in the group's order as they were when it opened; the cursor follows the file shown, and Space ticks it where the group ticks files. */
export function lookInReview(id: number): void {
  const group = review.current();
  if (!group) return;
  // The viewer walks the group as it was when it opened: a list read again under it can neither empty it nor close it.
  const walked = review.fileIds();
  const onFile = (id: number): void => void review.moveToFile(id);
  vr.begin(group);
  v.openOver(
    {
      ids: () => walked,
      mode: "look",
      from: "review",
      name: review.groupName(group),
      rows: review.heldRows(),
      shown: onFile,
      closed: (id) => {
        vr.end();
        onFile(id);
      },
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

/** The faces of the set's parts in their order, each with its part. */
const facesWithParts = (): { face: api.ShownFace; part: fp.PartKey }[] =>
  (fp.parts.value ?? []).flatMap((p) => p.faces.map((face) => ({ face, part: p.key })));

/** The face ended on, under the cursor of the set again. */
function backToFace(): void {
  const stop = fw.current();
  fw.end();
  const at = fp.allOf(fp.parts.value ?? []).findIndex((f) => f.file.id === stop?.file && f.number === stop.face);
  if (at >= 0) fp.moveTo(at);
}

/** The Faces view (boards 163 and 213): the photos of the set's faces in its order, walked face by face (facewalk.ts), the face opened drawn strong; the face ended on is under the cursor. */
export function lookInFaces(index: number): void {
  const list = facesWithParts();
  const face = list[index]?.face;
  if (!face) return;
  const ids = [...new Set(list.map((f) => f.face.file.id))];
  v.openOver(
    {
      ids: () => ids,
      mode: "look",
      from: "faces",
      rows: list.map((f) => f.face.file),
      shown: (id) => fw.onFile(id),
      closed: backToFace,
    },
    face.file.id,
  );
  // After the viewer opened: one open before it closes, and its walk ends.
  fw.begin(
    list.map(({ face: f, part }) => ({ file: f.file.id, face: f.number, part })),
    index,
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
  let files: number[] = [];
  if (!(await problem.attempt(async () => (files = await api.batchFiles(batch.id))))) return;
  const rows = [...bl.pictures.value.values()];
  v.openOver({ ids: () => files, mode: "look", from: "batches", name, rows, closed: () => undefined }, id);
}

/** An import's result (board 54): the files of the folder it made, by name; the dialog comes back with the file ended on chosen. */
export function lookInImport(files: readonly number[], id: number, name: string, closed: (id: number) => void): void {
  v.openOver({ ids: () => files, mode: "look", from: "import", name, closed }, id);
}

/** Images for a tag (board 27): the images found, most alike first, under the tag's name; the cursor is on the file ended on, its ticks as they were. */
export function lookInTagMatch(id: number, name: string): void {
  const ids = (): number[] => (tm.found.value?.files ?? []).map((f) => f.id);
  v.openOver(
    {
      ids,
      mode: "look",
      from: "tagmatch",
      name,
      rows: tm.found.value?.files ?? [],
      closed: (file) => tm.moveTo(ids().indexOf(file)),
    },
    id,
  );
}

/** How many rows on each side of the one shown the Descriptions list reads ahead, as the viewer's strip shows. */
const AHEAD = v.STRIP_SIDE;

/** Descriptions (boards 96 and 239), from Reading: the list in the order Reading walks, the rows read as the viewer nears them; Reading is then at the picture ended on, the picks as they were. */
export function lookInDescriptions(id: number): void {
  const shown = (file: number): void => {
    const place = dv.placeOf(file);
    if (place >= 0) dv.want(Math.max(0, place - AHEAD), Math.min(dv.total.value ?? 0, place + AHEAD + 1));
  };
  const closed = (file: number): void => {
    rd.goTo(dv.placeOf(file));
  };
  v.openOver(
    { ids: dv.fileOrder, mode: "look", from: "descriptions", rows: [...dv.pictures.value.values()], shown, closed },
    id,
  );
}

/** The tag manager's files of the chosen tag (board 248): its files as the region lists them; the cursor is on the file ended on. */
export function lookInTagFiles(id: number, name: string): void {
  const ids = (): readonly number[] => tf.ids.value ?? [];
  v.openOver(
    {
      ids,
      mode: "look",
      from: "tagmanager",
      name,
      rows: tf.heldRows(),
      closed: (file) => void (tf.cursor.value = Math.max(0, ids().indexOf(file))),
    },
    id,
  );
}
