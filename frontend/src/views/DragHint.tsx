// The label by the pointer while the selection is dragged onto a folder
// (design board 23): what the drop would do, and the key that changes it.
// Over the search field it says the files are searched with, not copied
// (board 72).

import type { JSX } from "preact";
import * as drag from "../dragging";
import { t } from "../i18n";
import { outsideOffText } from "./similarText";

/** Where the dragged items would go, by the pointer; nothing while no folder is under it. */
export function DragHint(): JSX.Element | null {
  const now = drag.hint.value;
  if (!now || now.whole) return null;
  const [what, how] = now.search ? searchLines(now.search) : dropLines(now);
  return (
    <div class="drag-hint" style={{ left: `${now.x + 16}px`, top: `${now.y + 16}px` }}>
      <span class="drag-hint__what">{what}</span>
      {how === "" ? null : <span class="drag-hint__how">{how}</span>}
    </div>
  );
}

/** What a drop on a folder does, and the line under it: imported with tags (board 90), or copied or moved and the key that changes it. */
export function dropLines(now: drag.Hint): [string, string] {
  if (now.import) return [t("drop.import", { dest: now.dest }), t("drop.import.how")];
  return [t(now.op === "copy" ? "drop.copy" : "drop.move", { count: now.count, dest: now.dest }), t(howKey(now))];
}

/** What a drop on the search field does, and the line under it: searched with, not added; or why it is not taken. */
export function searchLines(search: drag.SearchDrop): [string, string] {
  if (search === "noCard" || search === "noModel") return [outsideOffText(search), ""];
  if (search === "notImage") return [t("outside.notImage"), ""];
  return [t(search === "images" ? "outside.drop.many" : "outside.drop.one"), t("outside.drop.notAdded")];
}

/** The key that turns the drop into the other one: Ctrl copies the app's items, Shift moves Explorer's files. */
export function howKey(now: drag.Hint): "drop.holdCtrl" | "drop.holdShift" | "drop.releaseCtrl" | "drop.releaseShift" {
  if (now.outside) return now.op === "copy" ? "drop.holdShift" : "drop.releaseShift";
  return now.op === "move" ? "drop.holdCtrl" : "drop.releaseCtrl";
}
