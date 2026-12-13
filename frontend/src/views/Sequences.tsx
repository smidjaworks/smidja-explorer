// The Sequences tab (design board 125, ADR 0061 §4): a tab of its own,
// laid out as the duplicates. The bar with how many are suggested and,
// while the finding works, that it is still looking; the suggestions at the
// left on the Table, the surest first, 20 at a time, with the find and the
// Folder picker (board 50); the one chosen at the right
// (SequencesChosen.tsx). Escape closes it. Only layout is written here.

import type { JSX } from "preact";
import type * as api from "../api";
import { handle, run } from "../commands";
import { formatNumber, t } from "../i18n";
import { wantFind } from "../listfind";
import { commandFor } from "../keymap";
import * as sl from "../seqlist";
import { closeSequences, sequencesShown } from "../tabs";
import { Heading, Status, Table, type TableColumn, type TableEmpty, type TableRow } from "../ui";
import * as v from "../viewer";
import { ListFind, type FindFilter } from "./ListFind";
import { NsfwHidden } from "./NsfwHidden";
import { Problem } from "./Problem";
import { ChosenPanel, openFilmAt, sureText } from "./SequencesChosen";
import { ShowMore } from "./ShowMore";
import { ToolFailed, ToolState, ToolTab } from "./ToolTab";
import { toolKeys } from "./takesKeys";
import { lastPart } from "../folderpath";
import { learnMoreOf } from "./LearnMore";

/** What each key does to the list and the sequence shown (board 125). */
handle("sequences", {
  previous: () => sl.stepSequence(-1),
  next: () => sl.stepSequence(1),
  previousStep: () => sl.moveCursor(-1),
  nextStep: () => sl.moveCursor(1),
  confirm: () => void sl.confirm(),
  reject: () => void sl.reject(),
  notStep: () => void sl.notStep(),
  open: openFilmAt,
  find: wantFind,
});

/** A key of the tab; none while the film lies over it, and Enter and the arrows on a button are the button's. */
function onSequenceKey(event: KeyboardEvent): void {
  if (v.isOpen()) return;
  const command = commandFor("sequences", event);
  if (command === undefined) return;
  if (command === "open" && event.target instanceof HTMLButtonElement) return;
  event.preventDefault();
  run("sequences", command);
}

/** Escape closes the tab; the keys of the list act unless a question is open or a key is a field's. */
const onKey = toolKeys({ close: closeSequences, tiles: true, act: onSequenceKey });

/** The Sequences tab over the browser while it is shown, or nothing. */
export function Sequences(): JSX.Element | null {
  return sequencesShown() ? <OpenSequences /> : null;
}

/** The open screen. It takes the keyboard while it is open and gives it back after. */
function OpenSequences(): JSX.Element {
  return (
    <ToolTab name="seqs" onKey={onKey}>
      <Bar />
      <Problem />
      <Failed />
      <Body />
    </ToolTab>
  );
}

/** The title, how many are suggested, and the finding still at work. */
function Bar(): JSX.Element {
  const list = sl.groups.value;
  return (
    <div class="panel tool__bar">
      <Heading title={t("sequences.title")} />
      {list && list.length > 0 ? <span class="hint">{t("sequences.summary", { count: sl.count.value })}</span> : null}
      <span class="dupes__push">
        <StillLooking />
      </span>
    </div>
  );
}

/** While the Sequences line of the Queue works: still looking, with how many folders so far. */
function StillLooking(): JSX.Element | null {
  const line = sl.looking();
  if (!line || (sl.groups.value?.length ?? 0) === 0) return null;
  return <Status>{lookingText(line)}</Status>;
}

/** How far the finding is, in words. */
function lookingText(line: api.JobStatus): string {
  if (line.total <= 0) return t("sequences.stillLooking");
  return t("sequences.stillLooking.folders", { done: formatNumber(line.done), total: formatNumber(line.total) });
}

/** A read that failed, with Try again: in place of the list while none was read, above it after. */
function Failed(): JSX.Element | null {
  const failed = sl.loadFailed.value;
  if (!failed) return null;
  return <ToolFailed title={t("sequences.failed")} error={failed} onRetry={() => void sl.load()} />;
}

/** While the list is read, still looking with none yet, none to answer, or the list and the sequence chosen. */
function Body(): JSX.Element | null {
  const list = sl.groups.value;
  if (list === null) return sl.loadFailed.value ? null : <ToolState title={t("sequences.loading")} />;
  const chosen = sl.current();
  if (!chosen && sl.narrowed()) {
    return (
      <div class="tool__body tool__body--wrap">
        <SuggestionList groups={list} chosen={0} />
      </div>
    );
  }
  if (!chosen) return <NoneYet />;
  return (
    <div class="tool__body tool__body--wrap">
      <SuggestionList groups={list} chosen={sl.keyOf(chosen)} />
      <ChosenPanel key={sl.keyOf(chosen)} suggestion={chosen} />
    </div>
  );
}

/** Nothing listed: still looking while the finding works, else none to answer. */
function NoneYet(): JSX.Element {
  const line = sl.looking();
  if (line) {
    return (
      <ToolState title={t("sequences.lookingFor")}>
        {line.total > 0
          ? t("sequences.lookingFor.body", { done: formatNumber(line.done), total: formatNumber(line.total) })
          : t("sequences.lookingFor.bodyNoCount")}
      </ToolState>
    );
  }
  return (
    <ToolState state="empty" icon="film" title={t("sequences.none")} {...learnMoreOf("sequences")}>
      <NsfwHidden />
      {t("sequences.noneBody")}
    </ToolState>
  );
}

export interface SuggestionListProps {
  groups: readonly api.SuggestedSequence[];
  /** The key of the suggestion shown at the right. */
  chosen: number;
}

/** Shows a suggestion at the right. */
const show = (g: api.SuggestedSequence): void => sl.choose(sl.keyOf(g));

/** The suggestions read so far under the find, and "Show 20 more" while there are more; the arrow keys choose one. */
function SuggestionList({ groups, chosen }: SuggestionListProps): JSX.Element {
  const left = sl.total.value - groups.length;
  return (
    <section class="panel tool__side dupes__list seqs__list" aria-label={t("sequences.list")}>
      <SequencesFind />
      <Table
        aria-label={t("sequences.list")}
        columns={columns()}
        rows={groups}
        draw={row}
        sort={sl.list.sort.value}
        onSort={(k, dir) => {
          sl.list.press(k, dir);
          void sl.relist();
        }}
        chosen={chosen}
        onChoose={show}
        onOpen={show}
        empty={noMatch()}
        onEmptyAction={() => sl.findText("")}
        sticky
      />
      <ShowMore
        left={left}
        page={sl.PAGE}
        label={(count) => t("sequences.more", { count })}
        onMore={() => void sl.more()}
      />
    </section>
  );
}

/** The columns: the name, the folder, the steps and how sure; each sorts, the counts and how sure most first. */
const columns = (): TableColumn<sl.SeqSort>[] => [
  { key: "name", label: t("sequences.head.name"), width: "minmax(0, 1fr)", sortable: true },
  { key: "folder", label: t("sequences.head.folder"), width: "minmax(0, 1fr)", mono: true, sortable: true },
  {
    key: "steps",
    label: t("sequences.head.steps"),
    width: "8ch",
    align: "end",
    mono: true,
    sortable: true,
    first: "descending",
  },
  { key: "sure", label: t("sequences.head.sure"), width: "12ch", sortable: true, first: "descending" },
];

/** One suggestion: its name, its folder's name, how many steps, how sure. */
const row = (g: api.SuggestedSequence): TableRow => ({
  key: sl.keyOf(g),
  cells: [g.sequence.name, lastPart(g.folder), formatNumber(g.sequence.steps.length), sureText(g.sure)],
});

/** The last part of a folder's path, as the list shows it. */

/** The find over the names and folders, with the Folder picker of the folders that have a suggestion. */
function SequencesFind(): JSX.Element {
  const folder: FindFilter = {
    label: t("sequences.filter.folder"),
    value: sl.list.filters.value.folder,
    options: [
      { value: "", label: t("sequences.filter.anyFolder") },
      ...sl.folders.value.map((f) => ({
        value: f.path,
        label: t("sequences.filter.oneFolder", { path: f.path, number: formatNumber(f.count) }),
        chip: f.path,
      })),
    ],
    onChange: (p) => void sl.setFolder(p),
    mono: true,
  };
  return (
    <ListFind
      scope="sequences"
      label={t("sequences.find")}
      text={sl.list.find.value}
      onText={sl.findText}
      filters={[folder]}
    />
  );
}

/** Nothing the find and the folder keep: what was looked for, and "Clear the find". */
function noMatch(): TableEmpty {
  const text = sl.list.find.value.trim();
  return {
    title: text ? t("sequences.noMatch", { text }) : t("sequences.noMatch.filters"),
    body: t("sequences.noMatch.body"),
    ...(text ? { action: t("list.clearFind") } : {}),
  };
}
