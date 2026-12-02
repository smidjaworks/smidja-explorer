// Over the missing files (design boards 18 and 36): files that came back
// matching more than one missing file wait for the owner. The banner counts
// them; Choose asks about one at a time, its candidates a group of radio
// buttons drawn as the Table's rows under its header (board 68): a question
// with one answer, so the arrow keys go round the group as radio buttons do.

import type { JSX } from "preact";
import { useEffect, useRef } from "preact/hooks";
import type { IdentityChoice, MissingFile } from "../api";
import { formatDate, formatSize, t } from "../i18n";
import * as identity from "../identity";
import { Banner, Button, ListRow, TableHead, tableCells, tableTracks, type TableColumn } from "../ui";

type Column = "name" | "folder" | "since";

/** The name, folder and missing since; nothing sorts. */
const columns = (): TableColumn<Column>[] => [
  { key: "name", label: t("identity.col.name"), width: "minmax(0, 2fr)" },
  { key: "folder", label: t("identity.col.folder"), width: "minmax(0, 3fr)", mono: true },
  { key: "since", label: t("identity.col.since"), width: "minmax(0, 1.4fr)" },
];

export interface CandidateRowProps {
  file: MissingFile;
  selected: boolean;
}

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

/** One missing file it could be, a radio button: a click or Space selects it; only the selected one is in the Tab order. */
function CandidateRow({ file, selected }: CandidateRowProps): JSX.Element {
  const onKeyDown = (e: KeyboardEvent): void => {
    if (e.key !== " " && e.key !== "Enter") return;
    e.preventDefault();
    identity.pick(file.id);
  };
  const cols = columns();
  const cells = tableCells([file.name, file.dir, file.missingMs > 0 ? formatDate(file.missingMs) : ""], cols);
  return (
    <div
      class="missing__row ap-ring-inset"
      role="radio"
      aria-checked={selected}
      tabIndex={selected ? 0 : -1}
      aria-label={t("identity.pick", { name: file.name, folder: file.dir })}
      onClick={() => identity.pick(file.id)}
      onKeyDown={onKeyDown}
    >
      <ListRow columns={tableTracks(cols)} cells={cells} selected={selected} />
    </div>
  );
}

/** Whether the focus has fallen to the page: the Choose button or the last candidate went. */
function focusLost(): boolean {
  const now = document.activeElement;
  return now === null || now === document.body;
}

/** Whether the question may take the focus: it is lost, or already in the question around el. */
function focusIsAround(el: HTMLElement): boolean {
  return focusLost() || el.closest(".identity")?.contains(document.activeElement) === true;
}

/** The candidate an arrow key moves to from the one selected, round the list; undefined for another key. */
function stepped(e: KeyboardEvent, ids: readonly number[], picked: number): number | undefined {
  const step = { ArrowDown: 1, ArrowRight: 1, ArrowUp: -1, ArrowLeft: -1 }[e.key];
  if (step === undefined || ids.length === 0) return undefined;
  const at = Math.max(ids.indexOf(picked), 0);
  return ids[(at + step + ids.length) % ids.length];
}

/** The missing files it could be: one radio group, the arrow keys move the selection and the focus with it. The header is drawn only; each radio names its file and folder. */
function Candidates({ choice, picked }: CandidatesProps): JSX.Element {
  const group = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const el = group.current;
    if (el && focusIsAround(el)) el.querySelector<HTMLElement>('[aria-checked="true"]')?.focus();
  }, [picked, choice.file.id]);
  const onKeyDown = (e: KeyboardEvent): void => {
    const next = stepped(
      e,
      choice.candidates.map((c) => c.id),
      picked,
    );
    if (next === undefined) return;
    e.preventDefault();
    identity.pick(next);
  };
  return (
    <div class="identity__candidates">
      <div aria-hidden="true">
        <TableHead columns={columns()} />
      </div>
      <div ref={group} role="radiogroup" aria-label={t("identity.question")} onKeyDown={onKeyDown}>
        {choice.candidates.map((c) => (
          <CandidateRow key={c.id} file={c} selected={c.id === picked} />
        ))}
      </div>
    </div>
  );
}

/** The file that came back, the missing files it could be, and the two answers. */
function Question({ choice }: QuestionProps): JSX.Element {
  const picked = identity.picked.value;
  const path = `${choice.file.dir}\\${choice.file.name}`.replace(/\\\\+/g, "\\");
  return (
    <section class="identity" aria-label={t("identity.question")}>
      <div class="identity__file">
        <span class="identity__name">{choice.file.name}</span>
        <span class="identity__where">{t("identity.where", { path, size: formatSize(choice.file.size) })}</span>
      </div>
      <span>{t("identity.question")}</span>
      <Candidates choice={choice} picked={picked} />
      <div class="identity__actions">
        <Button onClick={() => void identity.chooseNone()}>{t("identity.none")}</Button>
        <Button variant="primary" disabled={picked === 0} onClick={() => void identity.chooseSelected()}>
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
