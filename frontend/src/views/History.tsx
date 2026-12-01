// The History tab (board 42): the steps of undo, newest first, with when,
// what, how many files and their state. Undone steps are greyed at the top
// until a new change drops them; a step that can't be undone says why. The
// row chosen is "Undo to here"; Redo does the oldest undone step again.
// Under the heading, the files the last undo left as they were.

import type { JSX } from "preact";
import type { Step } from "../api";
import { formatNumber, t } from "../i18n";
import { closeHistory, historyShown } from "../tabs";
import { Banner, Button, EmptyState, Heading, ListRow, type ListCell } from "../ui";
import * as undo from "../undo";
import { HistoryMenu, openStepMenu } from "./HistoryMenu";
import { Problem } from "./Problem";
import { leftText, stateText, stepText, whenText } from "./stepText";
import { escapeCloses, useTakesKeys } from "./takesKeys";

export interface StepLineProps {
  step: Step;
}

/** The columns of the table, as board 42 draws them. */
export const COLUMNS = "96px minmax(0, 1fr) 80px 200px";

/** Escape goes back. */
const onKey = escapeCloses(closeHistory);

/** The history over the browser while its tab is shown, or nothing. */
export function History(): JSX.Element | null {
  return historyShown() ? <OpenHistory /> : null;
}

/** The open screen. It takes the keyboard while it is open and gives it back after. */
function OpenHistory(): JSX.Element {
  const root = useTakesKeys(onKey);
  return (
    <div class="tagman history" ref={root} tabIndex={-1}>
      <Problem />
      <section class="panel tagman__list history__panel" aria-label={t("history.title")}>
        <Top />
        <Left />
        <Steps />
        <HistoryMenu />
      </section>
    </div>
  );
}

/** The heading, "Undo to here" and "Redo". */
function Top(): JSX.Element {
  const h = undo.history.value;
  const chosen = h?.steps.find((s) => s.id === undo.chosen.value);
  const redo = undo.next(h, false);
  return (
    <div class="history__top">
      <div class="history__heading">
        <Heading title={t("history.title")} count={t("history.count", { count: h?.steps.length ?? 0 })}>
          {t("history.lead")}
        </Heading>
      </div>
      <Button
        size="sm"
        variant="primary"
        disabled={!chosen || !undo.canUndoTo(chosen)}
        onClick={() => void (chosen && undo.undoTo(chosen.id))}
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
            <span class="ap-mono">{f.path}</span> · {leftText(f.reason)}
          </li>
        ))}
      </ul>
    </Banner>
  );
}

/** The cells of a step's row. */
function cells(step: Step): ListCell[] {
  return [
    { text: whenText(step.createdMs), mono: true },
    { text: stepText(step) },
    { text: step.files > 0 ? formatNumber(step.files) : "", mono: true },
    { text: stateText(step) },
  ];
}

/** One step: a click chooses it for "Undo to here"; a right click opens its menu. */
function StepLine({ step }: StepLineProps): JSX.Element {
  return (
    <div
      role="none"
      class="tagman__row"
      onClick={() => (undo.chosen.value = step.id)}
      onContextMenu={(e) => openStepMenu(step.id, e)}
    >
      <ListRow
        columns={COLUMNS}
        cells={cells(step)}
        selected={undo.chosen.value === step.id}
        muted={step.state !== "done" || !step.undoable}
      />
    </div>
  );
}

/** The table of steps, or what shows while there is none. */
function Steps(): JSX.Element {
  const steps = undo.history.value?.steps ?? [];
  if (steps.length === 0) {
    return (
      <EmptyState plain title={t("history.empty")}>
        {t("history.empty.hint")}
      </EmptyState>
    );
  }
  const head = [t("history.when"), t("history.what"), t("history.files"), t("history.state")];
  return (
    <div class="tagman__table" role="table" aria-label={t("history.label")}>
      <ListRow header columns={COLUMNS} cells={head} />
      {steps.map((step) => (
        <StepLine key={step.id} step={step} />
      ))}
    </div>
  );
}
