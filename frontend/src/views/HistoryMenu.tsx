// The menu of a step of the History tab (boards 42 and 62): Undo to here,
// and Show in the file log, which opens the File log tab narrowed to the
// step's entries.

import type { JSX } from "preact";
import { t } from "../i18n";
import { openFileLog } from "../tabs";
import { Floating, Menu, type MenuEntry } from "../ui";
import * as undo from "../undo";

export type StepCommand = "undoTo" | "fileLog";

/** The items, in the order of board 62. */
function items(canUndo: boolean): MenuEntry<StepCommand>[] {
  return [
    { value: "undoTo", label: t("history.undoTo"), disabled: !canUndo },
    "-",
    { value: "fileLog", label: t("history.menu.fileLog"), active: true },
  ];
}

/** Opens the menu of a step at the pointer; the step is chosen too. */
export function openStepMenu(step: number, event: MouseEvent): void {
  event.preventDefault();
  undo.chosen.value = step;
  undo.menu.value = { step, at: { x: event.clientX, y: event.clientY } };
}

const close = (): void => {
  undo.menu.value = null;
};

/** Does what was chosen in a step's menu. */
function run(step: number, command: StepCommand): void {
  if (command === "undoTo") void undo.undoTo(step);
  else openFileLog(step);
}

/** The open menu of a step, or nothing. A choice, Escape or a press outside closes it. */
export function HistoryMenu(): JSX.Element | null {
  const open = undo.menu.value;
  if (!open) return null;
  const step = undo.history.value?.steps.find((s) => s.id === open.step);
  return (
    <Floating at={open.at} onClose={close}>
      <Menu
        autoFocus
        aria-label={t("history.menu.label")}
        items={items(step !== undefined && undo.canUndoTo(step))}
        onSelect={(command) => {
          close();
          run(open.step, command);
        }}
        onClose={close}
      />
    </Floating>
  );
}
