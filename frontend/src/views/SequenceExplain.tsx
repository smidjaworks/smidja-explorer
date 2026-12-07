// "Why isn't this a sequence?" (board 127): for two or more pictures, in
// the grid's order, each picture with the next: the clues the rules saw
// between them, how much each was seen, what it counts and what it adds to
// the sum, the sum and how sure that makes it against what a suggestion
// needs; or the hard rule that says never, whatever the clues. Also opened
// from a suggestion as "Why this?". The only markup written here is layout.

import type { JSX } from "preact";
import type * as api from "../api";
import { formatPercent, formatPoints, t, textFor } from "../i18n";
import * as seq from "../sequences";
import { Dialog, FORM_WIDTH, Heading, Status, Table, type TableColumn, type TableRow } from "../ui";

type ClueColumn = "clue" | "seen" | "weight" | "part";

const columns = (): readonly TableColumn<ClueColumn>[] => [
  { key: "clue", label: t("sequences.explain.head.clue"), width: "minmax(0, 3fr)" },
  { key: "seen", label: t("sequences.explain.head.seen"), align: "end", mono: true },
  { key: "weight", label: t("sequences.explain.head.weight"), align: "end", mono: true },
  { key: "part", label: t("sequences.explain.head.part"), align: "end", mono: true },
];

/** A clue's words; one the UI does not know is shown by its code. */
const clueText = (code: string): string => {
  const key = `sequences.clue.${code}`;
  return textFor(key) ?? code;
};

/** One line of the table: a clue seen, the starting point, or the sum. */
interface ClueLine {
  key: string;
  cells: readonly string[];
  strong?: boolean;
}

/** The lines of a pair's table: the clues seen, the starting point, the sum. */
function linesOf(pair: api.SequencePair): ClueLine[] {
  const seen = pair.clues.filter((c) => c.value !== 0);
  return [
    ...seen.map((c) => ({
      key: c.code,
      cells: [clueText(c.code), formatPercent(c.value), formatPoints(c.weight), formatPoints(c.part)],
    })),
    { key: "start", cells: [t("sequences.explain.start"), "", "", formatPoints(pair.bias)] },
    { key: "total", cells: [t("sequences.explain.total"), "", "", formatPoints(pair.total)], strong: true },
  ];
}

const drawLine = (l: ClueLine): TableRow => ({ key: l.key, cells: l.cells, muted: l.key === "start" });

/** What the sum makes of the pair, in a sentence: never, or how sure against what is needed. */
function verdictOf(pair: api.SequencePair, sure: number): string {
  if (pair.never !== "") return t(`sequences.explain.never.${pair.never}`);
  const values = { sure: formatPercent(pair.confidence), needed: formatPercent(sure) };
  return t(pair.linked ? "sequences.explain.linked" : "sequences.explain.notLinked", values);
}

export interface ExplainPairProps {
  pair: api.SequencePair;
  sure: number;
}

/** One picture with the next: their names, the verdict, and the clues' table unless a hard rule decides. */
function ExplainPair({ pair, sure }: ExplainPairProps): JSX.Element {
  return (
    <section class="sequence-explain__pair">
      <Heading level={4} title={t("sequences.explain.pair", { a: pair.a.name, b: pair.b.name })} />
      <p class="sequence-explain__verdict">{verdictOf(pair, sure)}</p>
      {pair.never === "" && (
        <Table
          columns={columns()}
          rows={linesOf(pair)}
          draw={drawLine}
          aria-label={t("sequences.explain.clues", { a: pair.a.name, b: pair.b.name })}
        />
      )}
    </section>
  );
}

export interface ExplainBodyProps {
  answer: api.SequenceExplain | null;
}

/** The pairs, the note on how the sum is made and which rules are used; a note while they are read. */
function ExplainBody({ answer }: ExplainBodyProps): JSX.Element {
  if (answer === null) return <Status>{t("sequences.explain.reading")}</Status>;
  return (
    <div class="sequence-explain">
      <p class="sequence-explain__how">{t("sequences.explain.how")}</p>
      {answer.pairs.map((p) => (
        <ExplainPair key={`${p.a.id}-${p.b.id}`} pair={p} sure={answer.sure} />
      ))}
      <p class="sequence-explain__how">
        {t(answer.fitted ? "sequences.explain.rules.answers" : "sequences.explain.rules.starting")}
      </p>
    </div>
  );
}

/** The question, or nothing while it is not asked. */
export function SequenceExplain(): JSX.Element | null {
  const open = seq.explaining.value;
  if (!open) return null;
  return (
    <Dialog
      title={t("sequences.explain.title")}
      confirm={t("sequences.explain.close")}
      onConfirm={seq.closeExplain}
      onClose={seq.closeExplain}
      width={FORM_WIDTH}
    >
      <ExplainBody answer={open.answer} />
    </Dialog>
  );
}
