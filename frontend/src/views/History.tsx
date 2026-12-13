// The History tab (board 42): the steps of undo, newest first, with when,
// what, how many files and their state. Undone steps are greyed at the top
// until a new change drops them; a step that can't be undone says why. The
// row chosen is "Undo to here"; Redo does the oldest undone step again.
// An import whose result is kept shows it again (board 63): the heading's
// first button while it is chosen, Enter, its menu, or a double-click.
// Under the heading, the files the last undo left as they were. The steps
// are a Table (board 68): newest first, nothing sorts; a click, the arrows,
// Space choose a step.

import type { JSX } from "preact";
import type { Step } from "../api";
import { enabled, handle, run } from "../commands";
import * as fi from "../folderimport";
import { formatNumber, t } from "../i18n";
import { commandFor } from "../keymap";
import { named } from "../nsfwshown";
import { closeHistory, historyShown, openFileLog } from "../tabs";
import { Banner, Button, Dialog, Heading, Table, type TableColumn, type TableRow } from "../ui";
import * as undo from "../undo";
import { HistoryMenu, openStepMenu } from "./HistoryMenu";
import { Problem } from "./Problem";
import { ToolFailed, ToolTab } from "./ToolTab";
import { leftText, stateText, stepText, whenText } from "./stepText";
import { toolKeys } from "./takesKeys";

/** The step chosen, when it is still in the history. */
const chosenStep = (): Step | undefined => undo.history.value?.steps.find((s) => s.id === undo.chosen.value);

/** Escape goes back; Enter shows the chosen import's result. */
const onKey = toolKeys({ close: closeHistory, act: showResult });

/** Whether the step chosen can be undone to. */
function canUndoToChosen(): boolean {
  const step = chosenStep();
  return step !== undefined && undo.canUndoTo(step);
}

/** What the chosen step's commands do: its import's result shown while it keeps one, Undo to here, and its entries in the file log. */
handle("history", {
  showResult: {
    run: () => {
      const step = chosenStep();
      if (step?.hasResult) void fi.showKept(step.id);
    },
    enabled: () => chosenStep()?.hasResult === true,
  },
  undoTo: { run: () => void undo.askUndoTo(undo.chosen.value), enabled: canUndoToChosen },
  fileLog: () => openFileLog(undo.chosen.value),
});

/** Enter: shows the chosen import's result, unless the step's menu is open. */
function showResult(event: KeyboardEvent): void {
  const command = commandFor("history", event);
  if (command === undefined || undo.menu.value || !enabled("history", command)) return;
  event.preventDefault();
  run("history", command);
}

/** The history over the browser while its tab is shown, or nothing. */
export function History(): JSX.Element | null {
  return historyShown() ? <OpenHistory /> : null;
}

/** The open screen. It takes the keyboard while it is open and gives it back after. */
function OpenHistory(): JSX.Element {
  return (
    <ToolTab name="history" onKey={onKey}>
      <Problem />
      <LoadFailed />
      <section class="panel tagman__list history__panel" aria-label={t("history.title")}>
        <Top />
        <Left />
        <Steps />
        <HistoryMenu />
        <UndoToDialog />
      </section>
    </ToolTab>
  );
}

/** The question before "Undo to here" takes more than one step: how many, and whether files on disk change; Cancel first. Nothing while it is not asked. */
function UndoToDialog(): JSX.Element | null {
  const asked = undo.askingTo.value;
  if (!asked) return null;
  return (
    <Dialog
      title={t("history.undoTo.title", { count: asked.count })}
      cancel={t("history.undoTo.cancel")}
      confirm={t("history.undoTo.confirm", { count: asked.count })}
      onCancel={undo.dropUndoTo}
      onConfirm={() => void undo.confirmUndoTo()}
    >
      <p>{t("history.undoTo.body")}</p>
      {asked.files ? <p>{t("history.undoTo.files")}</p> : null}
    </Dialog>
  );
}

/** A read of the history that failed, with Try again (board 75). */
function LoadFailed(): JSX.Element | null {
  const failed = undo.loadFailed.error.value;
  if (!failed) return null;
  return <ToolFailed title={t("history.failed")} error={failed} onRetry={() => void undo.load()} />;
}

/** The heading, "Show the result" while an import with its result is chosen, "Undo to here" and "Redo". */
function Top(): JSX.Element {
  const h = undo.history.value;
  const chosen = chosenStep();
  const redo = undo.next(h, false);
  const result = chosen?.hasResult === true;
  return (
    <div class="history__top">
      <div class="history__heading">
        <Heading title={t("history.title")} count={t("history.count", { count: h?.steps.length ?? 0 })}>
          {t("history.lead")}
        </Heading>
      </div>
      {result ? (
        <Button size="sm" variant="primary" onClick={() => void (chosen && fi.showKept(chosen.id))}>
          {t("folderImport.result.show")}
        </Button>
      ) : null}
      <Button
        size="sm"
        {...(result ? {} : { variant: "primary" as const })}
        disabled={!chosen || !undo.canUndoTo(chosen)}
        onClick={() => void (chosen && undo.askUndoTo(chosen.id))}
      >
        {t("history.undoTo")}
      </Button>
      <Button size="sm" disabled={!redo} onClick={() => void undo.redo()}>
        {t("history.redo")}
      </Button>
    </div>
  );
}

/** The files the last undo or redo left as they were, each with why ("Show them"). */
function Left(): JSX.Element | null {
  const left = undo.left.value;
  if (!left) return null;
  return (
    <Banner>
      <p>{t("history.left.title", { count: left.files.length, step: stepText(left.step) })}</p>
      <ul class="history__left">
        {left.files.map((f) => (
          <li key={f.path}>
            <span class="ap-mono">{named(f.path)}</span> · {leftText(f.reason)}
          </li>
        ))}
      </ul>
    </Banner>
  );
}

/** The columns of the table, as board 42 draws them: when, what, how many files at the right, the state. */
const columns = (): TableColumn<"when" | "what" | "files" | "state">[] => [
  { key: "when", label: t("history.when"), width: "var(--column-short)", mono: true },
  { key: "what", label: t("history.what"), width: "minmax(0, 1fr)" },
  { key: "files", label: t("history.files"), width: "var(--column-short)", align: "end", mono: true },
  { key: "state", label: t("history.state"), width: "var(--column-xs)" },
];

/** A step as a row: undone or not to be undone, muted. */
const stepRow = (step: Step): TableRow => ({
  key: step.id,
  cells: [whenText(step.createdMs), stepText(step), step.files > 0 ? formatNumber(step.files) : "", stateText(step)],
  ...(step.state !== "done" || !step.undoable ? { muted: true } : {}),
});

/** The table of steps, newest first; a click chooses a step for "Undo to here", a right click opens its menu, a double click or Enter shows an import's result. */
function Steps(): JSX.Element {
  return (
    <Table
      aria-label={t("history.label")}
      columns={columns()}
      rows={undo.history.value?.steps ?? []}
      draw={stepRow}
      chosen={undo.chosen.value}
      onChoose={(step) => (undo.chosen.value = step.id)}
      onOpen={(step) => void (step.hasResult && fi.showKept(step.id))}
      onContextMenu={(step, at, e) => openStepMenu(step.id, at, e)}
      empty={{ title: t("history.empty"), body: t("history.empty.hint") }}
    />
  );
}
