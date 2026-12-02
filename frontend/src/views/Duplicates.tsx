// The duplicates (design board 12, ADR 0043): a tab of its own, like the
// tag manager. The bar with the count and "Look again"; the groups at the
// left, the same file first, 20 at a time; the group chosen at the right
// (DuplicatesGroup.tsx). Escape closes it. The only markup written here is
// layout.

import type { JSX } from "preact";
import { useRef } from "preact/hooks";
import type { DuplicateGroup } from "../api";
import * as dupes from "../duplicates";
import { lookInDuplicates } from "../looks";
import { formatNumber, formatSize, t } from "../i18n";
import { isTyping } from "../keymap";
import { stepByKey } from "../tilesize";
import { focusChosen, headCells, onListKey, type Heading as Column } from "../listview";
import * as s from "../state";
import { closeDuplicates, duplicatesShown } from "../tabs";
import { Button, EmptyState, Heading, ListRow, SegmentedControl, Status, type SegmentOption } from "../ui";
import { BinDialog, GroupPanel, RemoveDialog } from "./DuplicatesGroup";
import { ListFind, NoMatch, type FindFilter } from "./ListFind";
import { Problem } from "./Problem";
import { escapeCloses, questionOpen, useTakesKeys } from "./takesKeys";

/** The suggested copy's name, the copies, the largest copy's size. Every row shares them. */
const COLUMNS = "minmax(0, 1fr) 56px 64px";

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
function onKey(event: KeyboardEvent): void {
  escape(event);
  if (event.defaultPrevented || questionOpen() || isTyping(event.target) || stepByKey(event)) return;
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
      <span class="tagman__title">{t("dupes.title")}</span>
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

/** The groups read so far under the find and the headings, the same file first, and "Show 20 more" while there are more; the arrow keys choose a group. */
function GroupList({ groups, chosen }: GroupListProps): JSX.Element {
  const box = useRef<HTMLElement>(null);
  const exact = groups.filter((g) => g.exact);
  const near = groups.filter((g) => !g.exact);
  const rows = [...exact, ...near];
  const left = dupes.total.value - groups.length;
  const at = rows.findIndex((g) => dupes.keyOf(g) === chosen);
  const onKey = (e: KeyboardEvent): void => {
    if (onListKey(e, rows, at, (g) => dupes.choose(dupes.keyOf(g)))) focusChosen(box.current);
  };
  return (
    <section class="panel dupes__list" aria-label={t("dupes.groups")} ref={box} onKeyDown={onKey}>
      <DupesFind />
      <ListRow header columns={COLUMNS} cells={headCells(headings(), dupes.list, () => void dupes.relist())} />
      {rows.length === 0 ? <NoGroup /> : null}
      {exact.length > 0 ? (
        <GroupRows name={t("dupes.exact")} note={t("dupes.exact.note")} groups={exact} chosen={chosen} />
      ) : null}
      {near.length > 0 ? (
        <GroupRows name={t("dupes.near")} note={t("dupes.near.note")} groups={near} chosen={chosen} />
      ) : null}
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

/** The headings: the copy suggested to keep, the copies, the largest copy's size. */
const headings = (): Column<dupes.DupSort>[] => [
  { label: t("dupes.head.name"), key: "name" },
  { label: t("dupes.head.copies"), key: "copies", first: "descending", mono: true },
  { label: t("dupes.head.size"), key: "size", first: "descending", mono: true },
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
function NoGroup(): JSX.Element {
  const text = dupes.list.find.value.trim();
  return (
    <NoMatch
      icon="images"
      title={text ? t("dupes.noMatch", { text }) : t("dupes.noMatch.filters")}
      {...(text ? { onClear: () => dupes.findText("") } : {})}
    >
      {t("dupes.noMatch.body")}
    </NoMatch>
  );
}

export interface GroupRowsProps {
  name: string;
  note: string;
  groups: readonly DuplicateGroup[];
  chosen: number;
}

/** One kind of group under its header. */
function GroupRows({ name, note, groups, chosen }: GroupRowsProps): JSX.Element {
  return (
    <div class="dupes__kind" role="table" aria-label={name}>
      <Heading level={4} title={name} note={note} sticky />
      {groups.map((g) => (
        <GroupRow key={dupes.keyOf(g)} group={g} selected={dupes.keyOf(g) === chosen} />
      ))}
    </div>
  );
}

export interface GroupRowProps {
  group: DuplicateGroup;
  selected: boolean;
}

/** One group: the copy suggested to keep, how many copies, and its size. A click or Enter shows it. */
function GroupRow({ group, selected }: GroupRowProps): JSX.Element {
  const kept = group.copies.find((c) => c.id === group.keep) ?? group.copies[0];
  const name = kept?.row.name ?? "";
  const show = (): void => dupes.choose(dupes.keyOf(group));
  const onKeyDown = (e: KeyboardEvent): void => {
    if (e.key !== "Enter" && e.key !== " ") return;
    e.preventDefault();
    show();
  };
  const cells = [
    name,
    { text: formatNumber(group.copies.length), mono: true },
    { text: formatSize(Math.max(0, ...group.copies.map((c) => c.row.size))), mono: true },
  ];
  return (
    <div
      class="tagman__row"
      tabIndex={selected ? 0 : -1}
      data-chosen={selected}
      aria-label={t("dupes.choose", { name })}
      onClick={show}
      onKeyDown={onKeyDown}
    >
      <ListRow columns={COLUMNS} cells={cells} selected={selected} />
    </div>
  );
}
