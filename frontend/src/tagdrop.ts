// Files dropped onto a tag or a medium (design board 104). The app's own
// files dragged onto a tag in Tags in this view or in the tag manager get
// it, confirmed; dragged onto a medium of the sidebar's Medium section, it
// becomes their medium in place of what it was. Either is one step of undo,
// and no file on disk changes. Files from Explorer get it only where the
// library has them: Go names those on entering the window
// (api.FileDrag.files), and on the drop tags them from the attributes of the
// place (data-drop-tag, data-drop-medium), as for any drop from Explorer.
// The label by the pointer says how many would get it, how many have it
// already and how many are left out; a place that takes nothing says why.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as drag from "./dragging";
import * as rows from "./rows";
import * as tagging from "./tagging";
import type { DropProps } from "./ui/drop";
import { pointOf } from "./ui/place";

/** A tag or a medium that takes files: where it is drawn (`key`, one per place on screen), its tag, its name as shown. */
export interface TagPlace {
  key: string;
  tag: number;
  name: string;
  medium: boolean;
  /** Only suggested on the files of the view: a drop confirms it. */
  suggested?: boolean;
}

/** The files a drag holds: their IDs in the library, how many were dragged, and whether from Explorer. */
export interface Dragged {
  files: readonly number[];
  total: number;
  outside: boolean;
}

/** The library's files among those dragged from Explorer now, as Go named them on entering; null while none is dragged. */
export const libraryFiles = signal<readonly number[] | null>(null);

/** The place a drop would land on now, by its key; empty while none. */
export const overKey = signal("");

/** How many of the files a drag holds carry each tag, confirmed, read once per drag; null until read. */
const held = signal<{ files: readonly number[]; rev: number; counts: ReadonlyMap<number, number> } | null>(null);

/** How many of the files are videos, by the rows held. */
const videosOf = (files: readonly number[]): number => files.filter((f) => rows.row(f)?.kind === "video").length;

/** The hint over a medium with its videos counted out: they take no other medium (board 253). */
function withoutVideos(hint: drag.TagHint, videos: number): drag.TagHint {
  if (videos === 0) return hint;
  if (videos >= hint.count) return { ...hint, videos, refused: "isVideo" };
  return { ...hint, count: hint.count - videos, videos };
}

/** What a drop of these files on the place would do, or why it would not; `already` is how many have the tag. */
export function tagHintOf(place: TagPlace, d: Dragged, already: number): drag.TagHint {
  const base = { name: place.name, medium: place.medium, suggested: place.suggested ?? false };
  const left = d.total - d.files.length;
  const hint: drag.TagHint = { ...base, count: d.files.length, already: 0, left };
  if (d.files.length === 0) return { ...hint, refused: "notInLibrary" };
  if (place.medium) return withoutVideos(hint, videosOf(d.files));
  if (d.outside || already === 0) return hint;
  if (already >= d.files.length) return { ...hint, count: 0, already, refused: "allHave" };
  return { ...hint, count: d.files.length - already, already };
}

/** Why a medium group takes no drop: Art's kinds do, and Video is what a file is, not given to it (board 253). */
export type GroupRefusal = "group" | "forVideo";

/** A medium group that takes no drop, and why. */
export const groupHintOf = (name: string, d: Dragged, refused: GroupRefusal = "group"): drag.TagHint => ({
  name,
  medium: true,
  suggested: false,
  count: d.files.length,
  already: 0,
  left: 0,
  refused,
});

/** The files a drag event holds: the app's own, or Explorer's that the library has; null for a drag of no files or a browser's picture. */
export function draggedOf(event: drag.DragPress): Dragged | null {
  if (drag.fromWeb(event)) return null; // a browser's picture has no file to tag (board 136)
  if (drag.fromOutside(event)) {
    const total = event.dataTransfer?.items.length ?? 0;
    return { files: libraryFiles.value ?? [], total, outside: true };
  }
  const files = drag.carriedItems()?.files ?? [];
  return files.length > 0 ? { files, total: files.length, outside: false } : null;
}

/** How many of the app's dragged files carry the tag, once read; asks for the counts the first time. */
function alreadyOf(tag: number, d: Dragged): number {
  if (d.outside) return 0;
  const now = held.value;
  const rev = tagging.changes.value;
  if (now?.files === d.files && now.rev === rev) return now.counts.get(tag) ?? 0;
  held.value = { files: d.files, rev, counts: new Map() };
  const take = (got: readonly api.TagCount[]): void => {
    if (held.value?.files === d.files)
      held.value = { files: d.files, rev, counts: new Map(got.map((c) => [c.tag, c.count])) };
  };
  void api.tagCounts(d.files).then(take, () => undefined);
  return 0;
}

/** Shows the label by the pointer for a drag over a place of tags. */
function show(event: drag.DragPress, d: Dragged, dest: string, tag: drag.TagHint): void {
  drag.hint.value = { ...pointOf(event), op: "copy", count: d.total, dest, outside: d.outside, whole: false, tag };
}

/** A drag over a tag or a medium: the label says what a drop would do; the place takes it unless it is refused. */
export function overTag(event: drag.DragPress, place: TagPlace): void {
  if (event.defaultPrevented) return;
  const d = draggedOf(event);
  if (!d) return;
  const tag = tagHintOf(place, d, alreadyOf(place.tag, d));
  show(event, d, place.name, tag);
  overKey.value = tag.refused ? "" : place.key;
  if (tag.refused) return;
  event.preventDefault();
  if (event.dataTransfer) event.dataTransfer.dropEffect = "copy";
}

/** A drag over a medium group that takes nothing: the label says why, and for one of several kinds to drop on one of them. */
export function overGroup(event: drag.DragPress, name: string, refused: GroupRefusal = "group"): void {
  if (event.defaultPrevented) return;
  const d = draggedOf(event);
  if (d) show(event, d, name, groupHintOf(name, d, refused));
}

/** The pointer left a place of tags, not for a place inside it. */
export function leaveTag(event: drag.DragExit): void {
  if (drag.leftForInside(event)) return;
  drag.hint.value = null;
  overKey.value = "";
}

/** The app's files dropped on a tag get it; on a medium, it becomes their medium. Explorer's go to Go by the window's drop. */
export function dropOnTag(event: drag.DragPress, place: TagPlace): void {
  overKey.value = "";
  const files = drag.carriedItems()?.files ?? [];
  if (event.defaultPrevented || files.length === 0) return;
  const d: Dragged = { files, total: files.length, outside: false };
  const refused = tagHintOf(place, d, alreadyOf(place.tag, d)).refused !== undefined;
  drag.end();
  held.value = null;
  if (refused) return;
  event.preventDefault();
  void put(files, place);
}

/** Puts the tag on the files, or makes it their medium, by hand. */
function put(files: readonly number[], place: TagPlace): Promise<boolean> {
  if (place.medium) return tagging.setMedium(files, place.tag);
  const tag = tagging.tagById(place.tag);
  return tag ? tagging.add(files, tag) : Promise.resolve(false);
}

/** The attributes that make a place of tags take files from Explorer; Go reads data-drop-tag and data-drop-medium on the drop. */
export const tagDropTarget = (place: TagPlace): Record<string, string> => ({
  "data-file-drop-target": "",
  "data-drop-tag": String(place.tag),
  ...(place.medium ? { "data-drop-medium": "1" } : {}),
});

/** What makes a tag or a medium a drop target: Explorer's files only while the library has some of them. */
export function tagDrop(place: TagPlace): DropProps {
  const outside = libraryFiles.value;
  return {
    over: overKey.value === place.key,
    ...(outside && outside.length > 0 ? { files: tagDropTarget(place) } : {}),
    onDragOver: (e) => overTag(e, place),
    onDragLeave: leaveTag,
    onDrop: (e) => dropOnTag(e, place),
  };
}

/** What a medium group that takes nothing has while dragged over: the label, no drop. */
export const groupDrop = (name: string, refused: GroupRefusal = "group"): DropProps => ({
  onDragOver: (e) => overGroup(e, name, refused),
  onDragLeave: leaveTag,
});

/** A drag from Explorer came in with these of the library's files, or ended (null). */
export function fromExplorer(files: readonly number[] | null): void {
  libraryFiles.value = files;
  if (files === null) overKey.value = "";
}
