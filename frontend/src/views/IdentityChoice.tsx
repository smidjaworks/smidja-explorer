// Over the missing files (design boards 18 and 36): files that came back
// matching more than one missing file wait for the owner. The banner counts
// them; Choose asks about one at a time, its candidates a Table with one
// row chosen (board 100): a click, Up and Down choose the one it is.

import { joinPath } from "../folderpath";
import type { JSX } from "preact";
import { useEffect, useRef } from "preact/hooks";
import type { IdentityChoice, MissingFile } from "../api";
import { formatDate, formatSize, t } from "../i18n";
import * as identity from "../identity";
import { Banner, Button, Table, type TableColumn, type TableRow } from "../ui";
import { focusLost, takeFocus } from "../ui/focus";

type Column = "name" | "folder" | "since";

/** The name, folder and missing since; nothing sorts. */
const columns = (): TableColumn<Column>[] => [
  { key: "name", label: t("identity.col.name"), width: "minmax(0, 2fr)" },
  { key: "folder", label: t("identity.col.folder"), width: "minmax(0, 3fr)", mono: true },
  { key: "since", label: t("identity.col.since"), width: "minmax(0, 1.4fr)" },
];

export interface QuestionProps {
  choice: IdentityChoice;
}

export interface IdentityChoicesProps {
  /** The question closed and the focus fell to the page: where it goes now. */
  onClosed: () => void;
}

export interface CandidatesProps {
  choice: IdentityChoice;
  picked: number;
}

/** One missing file it could be, as a row: its name, folder and since when it is missing. */
const drawCandidate = (file: MissingFile): TableRow => ({
  key: file.id,
  cells: [file.name, file.dirPath, file.missingMs > 0 ? formatDate(file.missingMs) : ""],
});

/** Whether the question may take the focus: it is lost, or already in the question around el. */
function focusIsAround(el: HTMLElement): boolean {
  return focusLost() || el.closest(".identity")?.contains(document.activeElement) === true;
}

/** The missing files it could be: one row chosen, a click or Up and Down choose another; the chosen row takes the focus when the question opens, and from the answers while they are off. */
function Candidates({ choice, picked }: CandidatesProps): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const settling = identity.settling.value;
  useEffect(() => {
    const el = box.current;
    if (el && focusIsAround(el)) takeFocus(el.querySelector<HTMLElement>('[aria-selected="true"]'));
  }, [picked, choice.file.id, settling]);
  return (
    <div ref={box} class="identity__candidates">
      <Table
        aria-label={t("identity.question")}
        columns={columns()}
        rows={choice.candidates}
        draw={drawCandidate}
        chosen={picked}
        onChoose={(c) => identity.pick(c.id)}
      />
    </div>
  );
}

/** The second click of a double click is no answer: the next question may be under the pointer by then. */
function firstClickOnly(event: MouseEvent): void {
  if (event.detail > 1) event.stopPropagation();
}

/** The file that came back, the missing files it could be, and the two answers. */
function Question({ choice }: QuestionProps): JSX.Element {
  const picked = identity.picked.value;
  const settling = identity.settling.value;
  const path = joinPath(choice.file.dirPath, choice.file.name);
  return (
    <section class="identity" aria-label={t("identity.question")}>
      <div class="identity__file">
        <span class="identity__name">{choice.file.name}</span>
        <span class="identity__where">{t("identity.where", { path, size: formatSize(choice.file.size) })}</span>
      </div>
      <span>{t("identity.question")}</span>
      <Candidates choice={choice} picked={picked} />
      <div class="identity__actions" onClickCapture={firstClickOnly}>
        <Button disabled={settling} onClick={() => void identity.chooseNone()}>
          {t("identity.none")}
        </Button>
        <Button variant="primary" disabled={settling || picked === 0} onClick={() => void identity.chooseSelected()}>
          {t("identity.chosen")}
        </Button>
      </div>
    </section>
  );
}

/** The files waiting for a choice: the banner with Choose, or the question about the first; nothing while none waits. When the question closes with the focus in it, onClosed places the focus. */
export function IdentityChoices({ onClosed }: IdentityChoicesProps): JSX.Element | null {
  const asked = useRef<boolean>(false);
  const asking = identity.current.value !== null;
  useEffect(() => {
    const closed = asked.current && !asking;
    asked.current = asking;
    if (closed && focusLost()) onClosed();
  }, [asking]);
  const waiting = identity.choices.value;
  if (waiting.length === 0) return null;
  const now = identity.current.value;
  if (now) return <Question choice={now} />;
  return (
    <Banner action={t("identity.choose")} onAction={identity.ask}>
      {t("identity.banner", { count: waiting.length })}
    </Banner>
  );
}
