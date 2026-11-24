// The label by the pointer while the selection is dragged onto a folder
// (design board 23): what the drop would do, and the key that changes it.

import type { JSX } from "preact";
import * as drag from "../dragging";
import { t } from "../i18n";

/** Where the dragged items would go, by the pointer; nothing while no folder is under it. */
export function DragHint(): JSX.Element | null {
  const now = drag.hint.value;
  if (!now || now.whole) return null;
  const values = { count: now.count, dest: now.dest };
  return (
    <div class="drag-hint" style={{ left: `${now.x + 16}px`, top: `${now.y + 16}px` }}>
      <span class="drag-hint__what">{t(now.op === "copy" ? "drop.copy" : "drop.move", values)}</span>
      <span class="drag-hint__how">{t(howKey(now))}</span>
    </div>
  );
}

/** The key that turns the drop into the other one: Ctrl copies the app's items, Shift moves Explorer's files. */
export function howKey(now: drag.Hint): "drop.holdCtrl" | "drop.holdShift" | "drop.releaseCtrl" | "drop.releaseShift" {
  if (now.outside) return now.op === "copy" ? "drop.holdShift" : "drop.releaseShift";
  return now.op === "move" ? "drop.holdCtrl" : "drop.releaseCtrl";
}
