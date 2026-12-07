// The menu of a step of the History tab (boards 42, 62 and 63): Show the
// result, for an import whose result is kept; Undo to here; and Show in
// the file log, which opens the File log tab narrowed to the step's entries.

import type { JSX } from "preact";
import { run, type CommandId } from "../commands";
import { t } from "../i18n";
import type { MenuEntry, Point } from "../ui";
import { commandItem } from "./commandLines";
import { MenuAt } from "./MenuAt";
import * as undo from "../undo";

/** What the menu runs: the commands of the History tab (commands.ts), on the step chosen. */
export type StepCommand = CommandId<"history">;

/** The items, in the order of boards 62 and 63: an import's kept result first, as Enter. */
function items(hasResult: boolean): MenuEntry<StepCommand>[] {
  const rest: MenuEntry<StepCommand>[] = [
    commandItem("history", "undoTo"),
    "-",
    commandItem("history", "fileLog", { active: !hasResult }),
  ];
  if (!hasResult) return rest;
  return [commandItem("history", "showResult", { active: true }), "-", ...rest];
}

/** Opens the menu of a step at the pointer; the step is chosen too, and the menu's commands are on the step chosen. */
export function openStepMenu(step: number, at: Point, event: Event): void {
  event.preventDefault();
  undo.chosen.value = step;
  undo.openMenu({ step }, at);
}

/** The open menu of a step, or nothing. A choice, Escape or a press outside closes it. */
export function HistoryMenu(): JSX.Element | null {
  const open = undo.menu.value;
  if (!open) return null;
  const step = undo.history.value?.steps.find((s) => s.id === open.step);
  return (
    <MenuAt
      at={open.at}
      label={t("history.menu.label")}
      items={items(step?.hasResult === true)}
      onSelect={(command) => run("history", command)}
      onClose={undo.closeMenu}
    />
  );
}
