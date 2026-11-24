// The label by the pointer while the selection is dragged onto a folder
// (design board 23): what the drop would do, and the key that changes it.

import type { JSX } from "preact";
import * as drag from "../dragging";
import { t } from "../i18n";

/** Where the dragged items would go, by the pointer; nothing while no folder is under it. */
export function DragHint(): JSX.Element | null {
  const now = drag.hint.value;
  if (!now) return null;
  const values = { count: now.count, dest: now.dest };
  return (
    <div class="drag-hint" style={{ left: `${now.x + 16}px`, top: `${now.y + 16}px` }}>
      <span class="drag-hint__what">{t(now.op === "copy" ? "drop.copy" : "drop.move", values)}</span>
      {now.op === "move" ? <span class="drag-hint__how">{t("drop.holdCtrl")}</span> : null}
    </div>
  );
}
