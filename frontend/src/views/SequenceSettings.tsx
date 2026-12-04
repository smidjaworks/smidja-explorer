// Settings › Files › Sequences (board 128): whether the sequence finder
// uses the rules it started with or a table fitted on the owner's answers,
// how many answers there are of each kind and how many it needs, when it
// was last fitted and why a fitting was not used; "Go back to the starting
// rules", and back again. Go fits and checks the table; this only says it.

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import * as api from "../api";
import { formatDateTime, t } from "../i18n";
import { complain } from "../state";
import { Button, Heading, Status } from "../ui";

/** The lines under the state: the answers counted, and when and how the last fitting went. */
export function learningLines(l: api.SequenceLearning): string[] {
  const out = [t("sequences.learning.answers", { yes: l.yes, no: l.no })];
  if (l.yes < l.needed || l.no < l.needed) out.push(t("sequences.learning.needed", { count: l.needed }));
  if (l.fittedAt > 0) out.push(t("sequences.learning.fittedAt", { time: formatDateTime(l.fittedAt) }));
  if (l.outcome === "no_sure" || l.outcome === "not_better") out.push(t(`sequences.learning.outcome.${l.outcome}`));
  return out;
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

/** The rules of the sequence finder and what it learned from the answers. */
export function SequenceSettings(): JSX.Element {
  const [learning, change] = useLearning();
  const action = learning ? actionOf(learning) : null;
  return (
    <>
      <Heading level={3} flush title={t("sequences.learning.title")} />
      {learning ? (
        <Status tone={learning.using === "answers" ? "ok" : "idle"}>
          {t(learning.using === "answers" ? "sequences.learning.usingAnswers" : "sequences.learning.usingStarting")}
        </Status>
      ) : null}
      {learning
        ? learningLines(learning).map((line) => (
            <p key={line} class="hint">
              {line}
            </p>
          ))
        : null}
      {action ? (
        <div>
          <Button size="sm" onClick={() => change(action.use)}>
            {action.label}
          </Button>
        </div>
      ) : null}
    </>
  );
}
