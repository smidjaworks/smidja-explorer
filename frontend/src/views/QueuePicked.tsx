// What the Queue's two lists of files share once rows are picked (board
// 108): the SelectionBar under the table from two rows picked, and the
// menu of the picked rows. The only markup written here is layout.

import type { JSX } from "preact";
import { t } from "../i18n";
import * as picks from "../queuepicks";
import { Button, SelectionBar, type MenuEntry } from "../ui";

/** Try again as the bar and the menu show it: its words, and why it is greyed when it is. */
export interface RetryLabel {
  readonly text: string;
  /** Why nothing can be tried again; "" when something can. */
  readonly why: string;
}

export interface QueuePickedBarProps {
  list: picks.PickList;
  /** How many rows are picked, and how many the list holds. */
  count: number;
  total: number;
  retry: RetryLabel;
  onRetry: () => void;
  onShow: () => void;
  onOpen: () => void;
}

/** The bar under a Queue list from two rows picked: Try again, Show in the browser, Open, Clear. */
export function QueuePickedBar({
  list,
  count,
  total,
  retry,
  onRetry,
  onShow,
  onOpen,
}: QueuePickedBarProps): JSX.Element | null {
  if (count < 2) return null;
  const label = list === "failed" ? t("queue.picked.failedLabel") : t("queue.picked.doneLabel");
  return (
    <SelectionBar moreLabel={t("selection.more")} summary={t("queue.picked", { count, total })} aria-label={label}>
      <Button
        size="sm"
        disabled={retry.why !== ""}
        {...(retry.why !== "" ? { title: retry.why } : {})}
        onClick={onRetry}
      >
        {retry.text}
      </Button>
      <Button size="sm" onClick={onShow}>
        {t("queue.picked.show")}
      </Button>
      <Button size="sm" onClick={onOpen}>
        {t("queue.picked.open")}
      </Button>
      <Button size="sm" variant="primary" onClick={() => picks.clear(list)}>
        {t("selection.clear")}
      </Button>
    </SelectionBar>
  );
}

/** A command of a Queue row's menu, on one row or on the rows picked. */
export type PickedCommand = "open" | "folder" | "show" | "copy" | "retry" | "again";

/** The menu of several rows picked: Open N, Show in the browser, Copy paths, then Try again when it can. */
export function pickedMenu(count: number, retry: RetryLabel): MenuEntry<PickedCommand>[] {
  return [
    { value: "open", label: t("queue.picked.openCount", { count }), hint: t("key.name.enter"), active: true },
    { value: "show", label: t("queue.picked.show") },
    { value: "copy", label: t("queue.picked.copyPaths", { count }), hint: t("key.copyPath") },
    "-",
    { value: "retry", label: retry.text, ...(retry.why !== "" ? { disabled: true } : {}) },
  ];
}

/** The menu of one row (board 95): Open, Show in its folder, Copy path, then Try again on a failure. */
export function rowMenu(failed: boolean): MenuEntry<PickedCommand>[] {
  const out: MenuEntry<PickedCommand>[] = [
    { value: "open", label: t("action.open"), hint: t("key.name.enter"), active: true },
    { value: "folder", label: t("action.showInFolder") },
    { value: "copy", label: t("action.copyPath"), hint: t("key.copyPath") },
  ];
  if (failed) out.push("-", { value: "retry", label: t("done.tryAgain") });
  return out;
}
