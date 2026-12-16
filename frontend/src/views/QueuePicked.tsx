// What the Queue's two lists of files share once rows are picked (board
// 108): the SelectionBar under the table from two rows picked, and the
// menu of the picked rows. The only markup written here is layout.

import type { JSX } from "preact";
import type { CommandId } from "../commands";
import { t } from "../i18n";
import * as picks from "../queuepicks";
import { Button, SelectionBar, type MenuEntry } from "../ui";
import type { LineLook } from "./commandLines";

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
        {...(retry.why !== "" ? { reason: retry.why } : {})}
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

/** A command both of the Queue's lists have (commands.ts), on one row or on the rows picked. */
export type PickedCommand = CommandId<"queueFailed">;

/** A command on the rows picked (or the one row), the first of them named; nothing while none is. */
export const onRows =
  <R,>(act: (rows: readonly R[], first: R) => unknown) =>
  (rows: readonly R[]): void => {
    const [first] = rows;
    if (first !== undefined) void act(rows, first);
  };

/** A list's own way to a line of its menu: the command of its scope, on its rows picked. */
export type QueueLine<C extends string> = (id: PickedCommand, look?: LineLook) => MenuEntry<C>;

/** The menu of several rows picked: Open N, Show in the browser, Copy paths, then Try again when it can. */
export function pickedMenu<C extends string>(line: QueueLine<C>, count: number, retry: RetryLabel): MenuEntry<C>[] {
  return [
    line("open", { label: t("queue.picked.openCount", { count }), active: true }),
    line("show"),
    line("copy", { label: t("queue.picked.copyPaths", { count }) }),
    "-",
    line("retry", { label: retry.text, ...(retry.why !== "" ? { disabled: true } : {}) }),
  ];
}

/** The menu of one row (board 95): Open, Show in its folder, Copy path, then Try again on a failure. */
export function rowMenu<C extends string>(line: QueueLine<C>, failed: boolean): MenuEntry<C>[] {
  const out: MenuEntry<C>[] = [line("open", { active: true }), line("folder"), line("copy")];
  if (failed) out.push("-", line("retry"));
  return out;
}
