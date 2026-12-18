// The label by the pointer while something is dragged (design boards 23
// and 104), the design system's DragHint: what the drop would do, and the
// key that changes it. Over the search field it says the files are searched
// with, not copied (board 72); over a tag or a medium, how many files would
// get it, how many have it already and how many are left out, or why the
// place takes nothing (board 104); over a folder, that a picture from a web
// browser is saved there (board 136).

import type { JSX } from "preact";
import * as drag from "../dragging";
import { t } from "../i18n";
import { DragHint } from "../ui";
import { outsideOffText } from "./similarText";

/** Where the dragged items would go, by the pointer; nothing while no place that says so is under it. */
export function DragLabel(): JSX.Element | null {
  const now = drag.hint.value;
  if (!now || now.whole) return null;
  const [what, how] = linesOf(now);
  return <DragHint what={what} how={how} at={{ x: now.x, y: now.y }} />;
}

/** The two lines of the label for what is under the pointer. */
function linesOf(now: drag.Hint): [string, string] {
  if (now.tag) return tagLines(now.tag);
  return now.search ? searchLines(now.search) : dropLines(now);
}

/** What a drop on a folder does, and the line under it: imported with tags (board 90), or copied or moved and the key that changes it. */
export function dropLines(now: drag.Hint): [string, string] {
  if (now.web) return webLines(now.web.name, now.dest);
  if (now.import) return [t("drop.import", { dest: now.dest }), t("drop.import.how")];
  return [t(now.op === "copy" ? "drop.copy" : "drop.move", { count: now.count, dest: now.dest }), t(howKey(now))];
}

/** A picture from a web browser over a folder (board 136): saved there as a new file, under its name when the browser gives one. */
export function webLines(name: string, dest: string): [string, string] {
  const what = name === "" ? t("drop.web", { dest }) : t("drop.web.named", { name, dest });
  return [what, t("drop.web.how")];
}

/** What a drop on the search field does, and the line under it: searched with, not added; or why it is not taken. */
export function searchLines(search: drag.SearchDrop): [string, string] {
  if (search === "noCard" || search === "noModel") return [outsideOffText(search), ""];
  if (search === "notImage") return [t("outside.notImage"), ""];
  if (search === "notSearched") return [t("outside.drop.notSearched"), t("outside.drop.notSearched.how")];
  return [t(search === "images" ? "outside.drop.many" : "outside.drop.one"), t("outside.drop.notAdded")];
}

/** The key that turns the drop into the other one: Ctrl copies the app's items, Shift moves Explorer's files. */
export function howKey(now: drag.Hint): "drop.holdCtrl" | "drop.holdShift" | "drop.releaseCtrl" | "drop.releaseShift" {
  if (now.outside) return now.op === "copy" ? "drop.holdShift" : "drop.releaseShift";
  return now.op === "move" ? "drop.holdCtrl" : "drop.releaseCtrl";
}

/** What a drop on a tag or a medium does, and the line under it; or why it takes nothing (board 104). */
export function tagLines(h: drag.TagHint): [string, string] {
  const all = h.count + h.left;
  if (h.refused === "notInLibrary")
    return [t("drop.tag.notInLibrary", { count: all }), t("drop.tag.notInLibrary.how", { count: all })];
  if (h.refused === "allHave") return [t("drop.tag.allHave", { count: h.already, tag: h.name }), ""];
  if (h.refused === "group") return [t("drop.medium.group", { group: h.name }), t("drop.medium.group.how")];
  if (h.refused === "forVideo") return [t("drop.medium.forVideo"), t("drop.medium.forVideo.how")];
  if (h.refused === "isVideo") return [t("drop.medium.isVideo", { count: h.count }), t("drop.medium.isVideo.how")];
  return h.medium ? mediumLines(h) : ownTagLines(h);
}

/** Marked as a medium: all the files, or those the library has or that are not videos, in place of what they were. */
function mediumLines(h: drag.TagHint): [string, string] {
  if (h.videos) {
    const total = h.count + h.videos + h.left;
    return [
      t("drop.medium.some", { count: h.count, total, medium: h.name }),
      t("drop.medium.videosLeft", { count: h.videos }),
    ];
  }
  if (h.left > 0) {
    const what = t("drop.medium.some", { count: h.count, total: h.count + h.left, medium: h.name });
    return [what, t("drop.tag.left", { count: h.left })];
  }
  return [t("drop.medium", { count: h.count, medium: h.name }), t("drop.medium.how", { count: h.count })];
}

/** Tagged: some of Explorer's left out, some of the app's having it already, or all of them; a tag only suggested is confirmed. */
function ownTagLines(h: drag.TagHint): [string, string] {
  if (h.left > 0) {
    const what = t("drop.tag.some", { count: h.count, total: h.count + h.left, tag: h.name });
    return [what, t("drop.tag.left", { count: h.left })];
  }
  if (h.already > 0)
    return [t("drop.tag.more", { count: h.count, tag: h.name }), t("drop.tag.already", { count: h.already })];
  return [t("drop.tag", { count: h.count, tag: h.name }), t(h.suggested ? "drop.tag.confirms" : "drop.tag.undo")];
}
