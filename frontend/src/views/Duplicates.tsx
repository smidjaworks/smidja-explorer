// The duplicates (design board 12, ADR 0043): a tab of its own, like the
// tag manager. The bar with the count and "Look again"; the groups at the
// left on the Table (board 68), the same file first under its heading, 20 at
// a time; the group chosen at the right (DuplicatesGroup.tsx). Escape closes
// it. The only markup written here is layout.

import type { JSX } from "preact";
import type { DuplicateGroup } from "../api";
import * as dupes from "../duplicates";
import { findSimilarOf, isFindKey } from "../findsimilar";
import { lookInDuplicates } from "../looks";
import { formatNumber, formatSize, t } from "../i18n";
import { isTyping } from "../keymap";
import { stepByKey } from "../tilesize";
import * as s from "../state";
import { closeDuplicates, duplicatesShown } from "../tabs";
import {
  Button,
  EmptyState,
  Heading,
  SegmentedControl,
  Status,
  Table,
  type SegmentOption,
  type TableColumn,
  type TableEmpty,
  type TableGroup,
  type TableRow,
} from "../ui";
import { BinDialog, GroupPanel, RemoveDialog } from "./DuplicatesGroup";
import { ListFind, type FindFilter } from "./ListFind";
import { Problem } from "./Problem";
import { escapeCloses, questionOpen, useTakesKeys } from "./takesKeys";

/** What each key does to the group shown (board 51): Left and Right choose a copy, K keeps it, Delete moves it to the bin, N says not a duplicate, Up and Down show another group, Enter opens the copy in the look-only viewer (board 57). */
const copyKeys: Readonly<Record<string, () => void>> = {
  ArrowLeft: () => dupes.moveCursor(-1),
  ArrowRight: () => dupes.moveCursor(1),
  ArrowUp: () => dupes.stepGroup(-1),
  ArrowDown: () => dupes.stepGroup(1),
  k: () => onCursor((id) => void dupes.keep(id)),
  Delete: () => onCursor(dupes.askBin),
  n: () => onCursor((id) => void dupes.notDuplicate(id)),
  Enter: () => onCursor(lookInDuplicates),
};

/** Calls `act` with the copy under the cursor of the group shown. */
function onCursor(act: (id: number) => void): void {
  const g = dupes.current();
  if (g) act(dupes.cursorCopy(g));
}

const escape = escapeCloses(closeDuplicates);

/** Escape goes back; Ctrl+ and Ctrl- step the size of the tiles; the keys of a copy act unless a question is open, a key is a field's, or a modifier is held. */
/** Shift+S (board 71): find similar on the copy under the cursor; the group stays as it was. */
function findCursor(event: KeyboardEvent): void {
  const group = dupes.current();
  const copy = group?.copies.find((c) => c.id === dupes.cursorCopy(group));
  if (!copy || dupes.isBinned(copy.id)) return;
  event.preventDefault();
  void findSimilarOf([copy.row]);
}

function onKey(event: KeyboardEvent): void {
  escape(event);
  if (event.defaultPrevented || questionOpen() || isTyping(event.target) || stepByKey(event)) return;
  if (isFindKey(event)) return findCursor(event);
  if (event.ctrlKey || event.altKey || event.metaKey || event.shiftKey) return;
  const act = copyKeys[event.key.length === 1 ? event.key.toLowerCase() : event.key];
  if (!act || (event.key === "Enter" && event.target instanceof HTMLButtonElement)) return;
  event.preventDefault();
  act();
}

/** The duplicates over the browser while their tab is shown, or nothing. */
export function Duplicates(): JSX.Element | null {
  return duplicatesShown() ? <OpenDuplicates /> : null;
}

/** The open screen. It takes the keyboard while it is open and gives it back after. */
function OpenDuplicates(): JSX.Element {
  const root = useTakesKeys(onKey);
  return (
    <div class="tagman dupes" ref={root} tabIndex={-1}>
      <Bar />
      <Problem />
      <Body />
      <RemoveDialog />
      <BinDialog />
    </div>
  );
}

/** The title, how many groups there are, and "Look again". */
function Bar(): JSX.Element {
  const list = dupes.groups.value;
  return (
    <div class="panel tagman__bar dupes__bar">
      <Heading title={t("dupes.title")} />
      {list && list.length > 0 ? <span class="hint">{t("dupes.summary", { count: dupes.total.value })}</span> : null}
      <span class="dupes__push">
        <Button size="sm" disabled={list === null} onClick={() => void dupes.lookAgain()}>
          {t("dupes.lookAgain")}
        </Button>
      </span>
    </div>
  );
}

/** While the groups are looked for, when there is none, or the list and the group chosen. */
function Body(): JSX.Element {
  const list = dupes.groups.value;
  if (list === null) {
    return (
      <div class="panel dupes__state">
        <Status>{t("dupes.looking")}</Status>
      </div>
    );
  }
  const group = dupes.current();
  if (!group && dupes.narrowed()) {
    return (
      <div class="tagman__body dupes__body">
        <GroupList groups={list} chosen={0} />
      </div>
    );
  }
  if (!group) {
    return (
      <div class="panel dupes__state">
        <EmptyState plain icon="images" title={t("dupes.none")}>
          {t("dupes.noneBody")}
        </EmptyState>
      </div>
    );
  }
  return (
    <div class="tagman__body dupes__body">
      <GroupList groups={list} chosen={dupes.keyOf(group)} />
      <GroupPanel key={dupes.keyOf(group)} group={group} />
    </div>
  );
}

export interface GroupListProps {
  groups: readonly DuplicateGroup[];
  /** The key of the group shown at the right. */
  chosen: number;
}

/** A group as the table lists it, under its kind's heading. */
interface GroupLine {
  group: DuplicateGroup;
  kind: TableGroup;
}

/** The groups in the order drawn: the same file first, each under its kind's heading. */
function groupLines(groups: readonly DuplicateGroup[]): GroupLine[] {
  const exact: TableGroup = { key: "exact", title: t("dupes.exact"), note: t("dupes.exact.note") };
  const near: TableGroup = { key: "near", title: t("dupes.near"), note: t("dupes.near.note") };
  return [
    ...groups.filter((g) => g.exact).map((group) => ({ group, kind: exact })),
    ...groups.filter((g) => !g.exact).map((group) => ({ group, kind: near })),
  ];
}

/** Shows a group at the right. */
const show = (l: GroupLine): void => dupes.choose(dupes.keyOf(l.group));

/** The groups read so far under the find and the headings, the same file first, and "Show 20 more" while there are more; the arrow keys choose a group. */
function GroupList({ groups, chosen }: GroupListProps): JSX.Element {
  const left = dupes.total.value - groups.length;
  return (
    <section class="panel dupes__list" aria-label={t("dupes.groups")}>
      <DupesFind />
      <Table
        aria-label={t("dupes.groups")}
        columns={groupColumns()}
        rows={groupLines(groups)}
        draw={groupRow}
        sort={dupes.list.sort.value}
        onSort={(k, dir) => {
          dupes.list.press(k, dir);
          void dupes.relist();
        }}
        chosen={chosen}
        onChoose={show}
        onOpen={show}
        empty={noGroup()}
        onEmptyAction={() => dupes.findText("")}
        sticky
      />
      {left > 0 ? (
        <span class="dupes__more">
          <Button variant="plain" size="sm" onClick={() => void dupes.more()}>
            {t("dupes.more", { count: Math.min(left, dupes.PAGE) })}
          </Button>
        </span>
      ) : null}
    </section>
  );
}

/**
 * The columns: the copy suggested to keep, the copies and the largest copy's
 * size at the right; each sorts. Copies is sized in the type's units, so its
 * header and its sort arrow fit.
 */
const groupColumns = (): TableColumn<dupes.DupSort>[] => [
  { key: "name", label: t("dupes.head.name"), width: "minmax(0, 1fr)", sortable: true },
  {
    key: "copies",
    label: t("dupes.head.copies"),
    width: "9ch",
    align: "end",
    mono: true,
    sortable: true,
    first: "descending",
  },
  {
    key: "size",
    label: t("dupes.head.size"),
    width: "64px",
    align: "end",
    mono: true,
    sortable: true,
    first: "descending",
  },
];

/** A kind in the switch. */
function kindOption(kind: dupes.DupKind): SegmentOption<dupes.DupKind> {
  if (kind === "exact") return { value: kind, label: t("dupes.exact") };
  if (kind === "near") return { value: kind, label: t("dupes.near") };
  return { value: kind, label: t("dupes.kind.all") };
}

/** The find over the copies' names, with the Folder filter (the library folders) and the switch of kinds. */
function DupesFind(): JSX.Element {
  const folders = s.places.value?.library ?? [];
  const folder: FindFilter = {
    label: t("dupes.filter.folder"),
    value: dupes.list.filters.value.folder,
    options: [
      { value: "", label: t("dupes.filter.anyFolder") },
      ...folders.map((d) => ({ value: d.path, label: d.path })),
    ],
    onChange: (v) => void dupes.setFilter("folder", v),
    mono: true,
  };
  return (
    <ListFind label={t("dupes.find")} text={dupes.list.find.value} onText={dupes.findText} filters={[folder]}>
      <SegmentedControl
        options={dupes.DUP_KINDS.map(kindOption)}
        value={dupes.kindShown()}
        aria-label={t("dupes.kinds")}
        onChange={(k) => void dupes.setFilter("kind", k)}
      />
    </ListFind>
  );
}

/** Nothing the find, the kind and the folder keep: what was looked for, and "Clear the find". */
function noGroup(): TableEmpty {
  const text = dupes.list.find.value.trim();
  return {
    title: text ? t("dupes.noMatch", { text }) : t("dupes.noMatch.filters"),
    body: t("dupes.noMatch.body"),
    ...(text ? { action: t("list.clearFind") } : {}),
  };
}

/** One group: the copy suggested to keep, how many copies, and the largest copy's size. */
function groupRow({ group, kind }: GroupLine): TableRow {
  const kept = group.copies.find((c) => c.id === group.keep) ?? group.copies[0];
  return {
    key: dupes.keyOf(group),
    cells: [
      kept?.row.name ?? "",
      formatNumber(group.copies.length),
      formatSize(Math.max(0, ...group.copies.map((c) => c.row.size))),
    ],
    group: kind,
  };
}
