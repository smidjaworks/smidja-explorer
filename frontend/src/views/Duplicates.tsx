// The duplicates (design board 12, ADR 0043): a tab of its own, like the
// tag manager. The bar with the count and "Look again"; the groups at the
// left on the Table (board 68), the same file first under its heading, 20 at
// a time; the group chosen at the right (DuplicatesGroup.tsx). Escape closes
// it. The only markup written here is layout.

import type { JSX } from "preact";
import type { DuplicateGroup, DuplicateCopy } from "../api";
import { enabled, handle, run } from "../commands";
import * as dupes from "../duplicates";
import { findSimilarOf } from "../findsimilar";
import { lookInDuplicates } from "../looks";
import { formatNumber, formatSize, t } from "../i18n";
import { wantFind } from "../listfind";
import { commandFor } from "../keymap";
import * as boot from "../boot";
import { closeDuplicates, duplicatesShown } from "../tabs";
import {
  Button,
  GridTile,
  Heading,
  SegmentedControl,
  Table,
  type SegmentOption,
  type TableColumn,
  type TableEmpty,
  type TableGroup,
  type TableRow,
  useWaited,
} from "../ui";
import { allowDelete } from "../settings";
import { pictureProps } from "../picture";
import { BinDialog, BulkDialog, GroupPanel, PickedDialog, RemoveDialog } from "./DuplicatesGroup";
import { ListFind, type FindFilter } from "./ListFind";
import { NsfwHidden } from "./NsfwHidden";
import { Problem } from "./Problem";
import { ToolFailed, ToolState, ToolTab } from "./ToolTab";
import { ShowMore } from "./ShowMore";
import { toolKeys } from "./takesKeys";
import { learnMoreOf } from "./LearnMore";

/** How many cards a row of the group's cards holds as laid out now; 1 when it cannot be told. */
function cardsPerRow(): number {
  const cards = [...document.querySelectorAll<HTMLElement>(".dupes__cards > .dupes__copy")];
  const top = cards[0]?.offsetTop;
  const first = cards.findIndex((c) => c.offsetTop !== top);
  return Math.max(1, first < 0 ? cards.length : first);
}

/** How far each arrow moves the keys among the copies: across, then down a row of cards (board 107). */
const moves: Readonly<Record<"previousCopy" | "nextCopy" | "copyAbove" | "copyBelow", () => number>> = {
  previousCopy: () => -1,
  nextCopy: () => 1,
  copyAbove: () => -cardsPerRow(),
  copyBelow: cardsPerRow,
};

type Move = keyof typeof moves;

/** An arrow: alone it picks the copy that far away, with Shift it stretches the run, with Ctrl it moves the keys only. */
const pickAt =
  (move: Move, how: dupes.CopyMove = "pick") =>
  (): void =>
    dupes.stepCopy(moves[move](), how);

/**
 * What each key does to the group shown (boards 51 and 107): an arrow picks
 * a copy, D, Delete and N answer the copies picked (else the one under the
 * keys), J and K step through the groups, M asks to move the others,
 * Shift+D keeps all, Enter opens the copy under the keys in the look-only viewer (board
 * 57), Shift+S finds similar on it (board 71); the group stays as it was.
 */
handle("dupes", {
  previousCopy: pickAt("previousCopy"),
  nextCopy: pickAt("nextCopy"),
  copyAbove: pickAt("copyAbove"),
  copyBelow: pickAt("copyBelow"),
  "previousCopy.stretch": pickAt("previousCopy", "stretch"),
  "nextCopy.stretch": pickAt("nextCopy", "stretch"),
  "copyAbove.stretch": pickAt("copyAbove", "stretch"),
  "copyBelow.stretch": pickAt("copyBelow", "stretch"),
  "previousCopy.keys": pickAt("previousCopy", "keys"),
  "nextCopy.keys": pickAt("nextCopy", "keys"),
  "copyAbove.keys": pickAt("copyAbove", "keys"),
  "copyBelow.keys": pickAt("copyBelow", "keys"),
  pickAll: dupes.pickAll,
  togglePick: dupes.toggleUnder,
  keep: () => void dupes.keepPicked(),
  bin: dupes.binPicked,
  notDuplicate: () => void dupes.notDuplicatesPicked(),
  nextGroup: () => dupes.stepGroup(1),
  previousGroup: () => dupes.stepGroup(-1),
  moveOthers: dupes.ask,
  keepAll: () => void dupes.keepAll(),
  keepOnly: dupes.keepOnlyPicked,
  open: () => onCursor(lookInDuplicates),
  find: wantFind,
  similar: {
    run: () => {
      const copy = cursorCopy();
      if (copy) void findSimilarOf([copy.row]);
    },
    enabled: () => cursorCopy() !== undefined,
  },
});

/** Calls `act` with the copy under the cursor of the group shown. */
function onCursor(act: (id: number) => void): void {
  const g = dupes.current();
  if (g) act(dupes.cursorCopy(g));
}

/** The copy under the cursor of the group shown, unless it is in the recycle bin: what Shift+S finds similar to. */
function cursorCopy(): DuplicateCopy | undefined {
  const group = dupes.current();
  const copy = group?.copies.find((c) => c.id === dupes.cursorCopy(group));
  return copy && !dupes.isBinned(copy.id) ? copy : undefined;
}

/** Escape unpicks the copies, or goes back when none is picked; Ctrl+ and Ctrl- step the size of the tiles; the keys of a copy act unless a question is open or a key is a field's. */
const onKey = toolKeys({
  close: () => {
    if (!dupes.clearPicks()) closeDuplicates();
  },
  tiles: true,
  act: onCopyKey,
});

/** A key of the copy under the cursor, or Shift+S, which is left alone with no copy to find from. */
function onCopyKey(event: KeyboardEvent): void {
  const command = commandFor("dupes", event);
  const onButton = event.target instanceof HTMLButtonElement;
  if (command === undefined || ((command === "open" || command === "togglePick") && onButton)) return;
  if (command === "similar" && !enabled("dupes", "similar")) return;
  event.preventDefault();
  run("dupes", command);
}

/** The duplicates over the browser while their tab is shown, or nothing. */
export function Duplicates(): JSX.Element | null {
  return duplicatesShown() ? <OpenDuplicates /> : null;
}

/** The open screen. It takes the keyboard while it is open and gives it back after. */
function OpenDuplicates(): JSX.Element {
  return (
    <ToolTab name="dupes" onKey={onKey}>
      <Bar />
      <Problem />
      <Failed />
      <Body />
      <RemoveDialog />
      <BinDialog />
      <PickedDialog />
      <BulkDialog />
    </ToolTab>
  );
}

/** The title with how many groups there are and its lead, Keep the suggested copy in all exact groups while they are shown, and "Look again". */
function Bar(): JSX.Element {
  const list = dupes.groups.value;
  const some = list !== null && list.length > 0;
  return (
    <div class="panel tool__bar">
      <Heading title={t("dupes.title")} {...(some ? { count: t("dupes.count", { count: dupes.total.value }) } : {})}>
        {some ? t("dupes.lead") : null}
      </Heading>
      <span class="dupes__push">
        {dupes.bulkOffered() ? <BulkButton /> : null}
        <LookAgain disabled={list === null} />
      </span>
    </div>
  );
}

/** Keep the suggested copy in all the exact groups shown (board 173): asks once; greyed with its reason while deleting is off. */
function BulkButton(): JSX.Element {
  return (
    <Button
      size="sm"
      variant="primary"
      disabled={!allowDelete()}
      reason={t("toast.deletingOff")}
      onClick={() => void dupes.askBulk()}
    >
      {t("dupes.bulk.button", { count: dupes.total.value })}
    </Button>
  );
}

export interface LookAgainProps {
  disabled: boolean;
}

/** Look again; past the wait of a look, Looking again, as Missing files says it (board 110). */
function LookAgain({ disabled }: LookAgainProps): JSX.Element {
  const looking = useWaited(dupes.looking.value);
  return (
    <Button size="sm" disabled={disabled || dupes.looking.value} onClick={() => void dupes.lookAgain()}>
      {t(looking ? "dupes.lookingAgain" : "dupes.lookAgain")}
    </Button>
  );
}

/** A read of the groups that failed, with Try again: in place of the list while none was read, above it after. */
function Failed(): JSX.Element | null {
  const failed = dupes.loadFailed.value;
  if (!failed) return null;
  return <ToolFailed title={t("dupes.failed")} error={failed} onRetry={() => void dupes.load()} />;
}

/** While the groups are looked for, when there is none, or the list and the group chosen. */
function Body(): JSX.Element | null {
  const list = dupes.groups.value;
  if (list === null) return dupes.loadFailed.value ? null : <ToolState title={t("dupes.looking")} />;
  const group = dupes.current();
  if (!group && dupes.narrowed()) {
    return (
      <div class="tool__body tool__body--wrap">
        <GroupList groups={list} chosen={0} />
      </div>
    );
  }
  if (!group) {
    return (
      <ToolState state="empty" icon="images" title={t("dupes.none")} {...learnMoreOf("duplicates")}>
        <NsfwHidden />
        {t("dupes.noneBody")}
      </ToolState>
    );
  }
  return (
    <div class="tool__body tool__body--wrap">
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
    <section class="panel tool__side dupes__list" aria-label={t("dupes.groups")}>
      <DupesFind />
      <Table
        aria-label={t("dupes.groups")}
        columns={groupColumns()}
        rows={groupLines(groups)}
        draw={groupRow}
        lines={2}
        sort={dupes.list.sort.value}
        onSort={(k, dir) => {
          if (k === "picture") return;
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
      <ShowMore
        left={left}
        page={dupes.PAGE}
        label={(count) => t("dupes.more", { count })}
        onMore={() => void dupes.more()}
      />
    </section>
  );
}

/**
 * The columns: the copy suggested to keep, the copies and the largest copy's
 * size at the right; each sorts. Copies is sized in the type's units, so its
 * header and its sort arrow fit.
 */
const groupColumns = (): TableColumn<dupes.DupSort | "picture">[] => [
  { key: "picture", label: "", width: "calc(2 * var(--thumb-xs))" },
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
    width: "var(--column-short)",
    align: "end",
    mono: true,
    sortable: true,
    first: "descending",
  },
];

export interface GroupThumbProps {
  row: DuplicateCopy["row"];
}

/** The small square picture of the copy suggested to keep, two thumb-xs as a row of two lines holds it (board 173). */
function GroupThumb({ row }: GroupThumbProps): JSX.Element {
  return (
    <span class="dupes__thumb">
      <GridTile ratio="1" alt={row.name} {...pictureProps(row)} />
    </span>
  );
}

/** A kind in the switch. */
function kindOption(kind: dupes.DupKind): SegmentOption<dupes.DupKind> {
  if (kind === "exact") return { value: kind, label: t("dupes.exact") };
  if (kind === "near") return { value: kind, label: t("dupes.near") };
  return { value: kind, label: t("dupes.kind.all") };
}

/** The find over the copies' names, with the Folder filter (the library folders) and the switch of kinds. */
function DupesFind(): JSX.Element {
  const folders = boot.places.value?.library ?? [];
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
    <ListFind
      scope="dupes"
      label={t("dupes.find")}
      text={dupes.list.find.value}
      onText={dupes.findText}
      filters={[folder]}
    >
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

/** One group: the picture of the copy suggested to keep, its name, how many copies, and the largest copy's size. */
function groupRow({ group, kind }: GroupLine): TableRow {
  const kept = group.copies.find((c) => c.id === group.keep) ?? group.copies[0];
  return {
    key: dupes.keyOf(group),
    cells: [
      { text: kept ? <GroupThumb row={kept.row} /> : "" },
      kept?.row.name ?? "",
      formatNumber(group.copies.length),
      formatSize(Math.max(0, ...group.copies.map((c) => c.row.size))),
    ],
    group: kind,
  };
}
