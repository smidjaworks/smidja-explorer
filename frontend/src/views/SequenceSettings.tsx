// Settings › Background work › Sequences (board 128): one row, in the
// words and the PropertyList of "Tags from descriptions" (board 134):
// whether the sequence finder uses a table fitted on the owner's answers,
// on how many and when, or the starting rules and why; under it "Go back
// to the starting rules", and back again. Go fits and checks the table;
// this only says it.

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import * as api from "../api";
import { formatDate, formatNumber, t } from "../i18n";
import { complain } from "../problem";
import { Button, PropertyList } from "../ui";

/** The row in words: the answers used, or the starting rules and why. */
export function learningLine(l: api.SequenceLearning): string {
  const at = { count: l.fittedOn, date: formatDate(l.fittedAt) };
  if (l.using === "answers") return t("sequences.learning.answers", at);
  if (!l.use && l.fittedAt > 0) return t("sequences.learning.wentBack");
  if (l.outcome === "no_sure") return t("sequences.learning.noSure", at);
  if (l.outcome === "not_better") return t("sequences.learning.notBetter", at);
  const so = { needed: formatNumber(l.needed), count: l.yes + l.no, yes: formatNumber(l.yes), no: formatNumber(l.no) };
  return t("sequences.learning.starting", so);
}

/** The button under it: back to the starting rules while the answers' table is used, or to it while the owner went back. */
function actionOf(l: api.SequenceLearning): { label: string; use: boolean } | null {
  if (!l.use) return { label: t("sequences.learning.useAnswers"), use: true };
  if (l.using === "answers") return { label: t("sequences.learning.goBack"), use: false };
  return null;
}

/** Reads the state once, and again after each change. */
function useLearning(): [api.SequenceLearning | null, (use: boolean) => void] {
  const [learning, setLearning] = useState<api.SequenceLearning | null>(null);
  const read = (): void => void api.sequenceLearning().then(setLearning, complain);
  useEffect(read, []);
  const change = (use: boolean): void => void api.setSequenceLearning(use).then(read, complain);
  return [learning, change];
}

/** What the sequence finder's rules learned from the answers, as one row, and the way back. */
export function SequenceSettings(): JSX.Element | null {
  const [learning, change] = useLearning();
  if (!learning) return null;
  const action = actionOf(learning);
  return (
    <div class="tagcheck tagcheck--column">
      <PropertyList items={[{ label: t("sequences.learning.label"), value: learningLine(learning) }]} />
      {action ? (
        <div>
          <Button size="sm" onClick={() => change(action.use)}>
            {action.label}
          </Button>
        </div>
      ) : null}
    </div>
  );
}
