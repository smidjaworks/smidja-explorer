// The look-alike groups (design board 11, ADR 0047 §7): a tab of its own,
// laid out as the duplicates. At the left the heading with how many groups
// and files, Tighter and Looser with the likeness they need, the order, the
// groups 20 at a time, and how look-alikes differ from duplicates; at the
// right the group chosen (LookalikeGroup.tsx). Without the image
// similarity model, the empty state says where groups come from. Escape
// clears the selection, then closes the tab; I says why the file under the
// cursor is in its group (board 64). Only layout is written here.

import type { JSX } from "preact";
import type { LookalikeGroup, LookalikeOrder } from "../api";
import * as api from "../api";
import { enabled, handle, run } from "../commands";
import { findSimilarOf } from "../findsimilar";
import { t } from "../i18n";
import { commandFor } from "../keymap";
import * as lk from "../lookalikes";
import { lookInLookalikes } from "../looks";
import * as picked from "../pickedfiles";
import { pictureProps } from "../picture";
import { closeLookalikes, lookalikesShown } from "../tabs";
import {
  Button,
  Disclosure,
  GridTile,
  Heading,
  SegmentedControl,
  Table,
  type SegmentOption,
  type TableColumn,
} from "../ui";
import { GroupPanel } from "./LookalikeGroup";
import { NsfwHidden } from "./NsfwHidden";
import { Problem } from "./Problem";
import { NeedsModel, ToolFailed, ToolState, ToolTab } from "./ToolTab";
import { ShowMore } from "./ShowMore";
import { alikeText } from "./similarText";
import { toolKeys } from "./takesKeys";

/** Escape clears the selection, then closes the tab. */
function escape(): void {
  if (!lk.clearSelection()) closeLookalikes();
}

/** The IDs of the files a command acts on: those selected, else the one under the cursor. */
function targetIds(): number[] {
  const picked = lk.selectedFiles();
  const at = lk.files.value?.[lk.selection.value.cursor];
  return (picked.length > 0 ? picked : at ? [at] : []).map((r) => r.id);
}

/** A command on the files selected, else the one under the cursor; not offered with none. */
const onTargets = (act: (files: readonly number[]) => void): { run: () => void; enabled: () => boolean } => ({
  run: () => {
    const files = targetIds();
    if (files.length > 0) act(files);
  },
  enabled: () => targetIds().length > 0,
});

/** The file under the cursor of the group's files, when the cursor is on one. */
const cursorFile = (): api.FileRow | undefined => lk.files.value?.[lk.selection.value.cursor];

/** The cursor is on a file. */
const onFile = (): boolean => cursorFile() !== undefined;

/** What each key does; one that is not offered has nothing to act on, and its key goes on. */
handle("lookalikes", {
  selectAll: lk.selectAll,
  toggle: lk.toggleCursor,
  tags: onTargets(picked.editTags),
  favourite: onTargets(picked.toggleFavourite),
  nsfw: onTargets(picked.toggleNsfw),
  open: { run: openCursor, enabled: onFile },
  similar: { run: findFromCursor, enabled: () => similarRows().length > 0 },
  why: { run: whyCursor, enabled: onFile },
});

/** A key of the tab, used only when its command had something to act on. Space and Enter on a button are the button's. */
function onLookalikeKey(event: KeyboardEvent): void {
  const command = commandFor("lookalikes", event);
  if (command === undefined || !enabled("lookalikes", command)) return;
  if ((command === "toggle" || command === "open") && event.target instanceof HTMLButtonElement) return;
  event.preventDefault();
  run("lookalikes", command);
}

/** The keys of the tab: Escape clears the selection, then closes it; Ctrl+A selects the group's files; Space and Ctrl+Space pick the file under the cursor; T and S tag the files picked or put them in favourites; Enter opens the file under the cursor in the look-only viewer (board 57); Shift+S finds similar; I says why it is in the group; Ctrl+ and Ctrl- step the size of the tiles. */
const onKey = toolKeys({ close: escape, tiles: true, act: onLookalikeKey });

/** The files selected, else the one under the cursor: what Shift+S finds similar to (board 71). */
function similarRows(): readonly api.FileRow[] {
  const picked = lk.selectedFiles();
  const at = cursorFile();
  return picked.length > 0 ? picked : at ? [at] : [];
}

/** Shift+S (board 71): find similar on the files selected, else on the one under the cursor. */
function findFromCursor(): void {
  const rows = similarRows();
  if (rows.length > 0) void findSimilarOf(rows);
}

/** Opens "Why it is here" for the file under the cursor, under its tile, when the cursor is on one. */
function whyCursor(): void {
  const at = cursorFile();
  if (!at) return;
  const tile = document.querySelector(`.lookalikes__group [data-file="${at.id}"]`);
  const box = tile?.getBoundingClientRect();
  lk.openWhy(at.id, box ? { x: box.left, y: box.bottom } : { x: window.innerWidth / 2, y: window.innerHeight / 3 });
}

/** Opens the file under the cursor of the group's files, when the cursor is on one. */
function openCursor(): void {
  const at = cursorFile();
  if (at) lookInLookalikes(at.id);
}

/** The look-alike groups over the browser while their tab is shown, or nothing. */
export function Lookalikes(): JSX.Element | null {
  return lookalikesShown() ? <OpenLookalikes /> : null;
}

/** The open tab. It takes the keyboard while it is open and gives it back after. */
function OpenLookalikes(): JSX.Element {
  return (
    <ToolTab name="lookalikes" onKey={onKey}>
      <Problem />
      <Failed />
      <Body />
    </ToolTab>
  );
}

/** A read of the groups that failed, with Try again: in place of the list while none was read, above it after. */
function Failed(): JSX.Element | null {
  const failed = lk.loadFailed.value;
  if (!failed) return null;
  return <ToolFailed title={t("lookalikes.failed")} error={failed} onRetry={() => void lk.load()} />;
}

/** While the groups are read, without the model, with none yet, or the list and the group chosen. */
function Body(): JSX.Element | null {
  const list = lk.groups.value;
  if (list === null) return lk.loadFailed.value ? null : <ToolState title={t("lookalikes.reading")} />;
  if (lk.failed.value === api.REASON_NO_EMBEDDER) {
    return (
      <NeedsModel title={t("lookalikes.needs")} cardTitle={t("lookalikes.needsCard")}>
        {t("lookalikes.needsBody")}
      </NeedsModel>
    );
  }
  const group = lk.current();
  if (!group) {
    return (
      <ToolState state="empty" icon="layers" title={t("lookalikes.none")}>
        <NsfwHidden />
        {t("lookalikes.noneBody")}
      </ToolState>
    );
  }
  return (
    <div class="tool__body tool__body--wrap">
      <GroupList groups={list} chosen={group.id} />
      <GroupPanel key={group.id} group={group} />
    </div>
  );
}

/** Largest first, or most alike first. */
function orders(): SegmentOption<LookalikeOrder>[] {
  return [
    { value: "largest", label: t("lookalikes.order.largest") },
    { value: "alike", label: t("lookalikes.order.alike") },
  ];
}

export interface GroupListProps {
  groups: readonly LookalikeGroup[];
  /** The ID of the group shown at the right. */
  chosen: number;
}

/** Why Tighter cannot act now: the groups are being made again, or the bar is at its top; "" when it can. */
function tighterWhy(): string {
  if (lk.moving.value) return t("lookalikes.moving");
  return lk.atTightest() ? t("lookalikes.tightest", { alike: alikeText(lk.tau.value) }) : "";
}

/** Why Looser cannot act now, as tighterWhy. */
function looserWhy(): string {
  if (lk.moving.value) return t("lookalikes.moving");
  return lk.atLoosest() ? t("lookalikes.loosest", { alike: alikeText(lk.tau.value) }) : "";
}

/** The heading, Tighter and Looser, the order, the groups read so far, and what look-alikes are. */
function GroupList({ groups, chosen }: GroupListProps): JSX.Element {
  const left = lk.total.value - groups.length;
  const counts = {
    groups: t("lookalikes.groups", { count: lk.total.value }),
    files: t("lookalikes.files", { count: lk.filesInGroups.value }),
  };
  return (
    <section class="panel tool__side lookalikes__list" aria-label={t("lookalikes.title")}>
      <Heading title={t("lookalikes.title")} count={t("lookalikes.count", counts)}>
        {t("lookalikes.body")}
      </Heading>
      <div class="lookalikes__bar">
        <Button size="sm" disabled={tighterWhy() !== ""} reason={tighterWhy()} onClick={() => void lk.tighter()}>
          {t("lookalikes.tighter")}
        </Button>
        <Button size="sm" disabled={looserWhy() !== ""} reason={looserWhy()} onClick={() => void lk.looser()}>
          {t("lookalikes.looser")}
        </Button>
        <span class="lookalikes__tau">{t("lookalikes.bar", { alike: alikeText(lk.tau.value) })}</span>
      </div>
      <SegmentedControl
        fill
        aria-label={t("lookalikes.order.label")}
        options={orders()}
        value={lk.order.value}
        onChange={(o) => void lk.setOrder(o)}
      />
      <div class="lookalikes__groups" role="listbox" aria-label={t("lookalikes.list")}>
        {groups.map((g) => (
          <GroupRow key={g.id} group={g} selected={g.id === chosen} />
        ))}
      </div>
      <ShowMore
        left={left}
        page={lk.PAGE}
        label={(count) => t("lookalikes.more", { count })}
        onMore={() => void lk.more()}
      />
      <Against />
    </section>
  );
}

export interface GroupRowProps {
  group: LookalikeGroup;
  selected: boolean;
}

/** One group: three of its files, how many and how alike, and the name of the file it is named by. A click or Enter shows it. */
function GroupRow({ group, selected }: GroupRowProps): JSX.Element {
  const show = (): void => void lk.choose(group.id);
  const onKeyDown = (e: KeyboardEvent): void => {
    if (e.key !== "Enter" && e.key !== " ") return;
    e.preventDefault();
    show();
  };
  const name = group.show.name;
  return (
    <div
      class={selected ? "lookalikes__row ap-ring is-selected" : "lookalikes__row ap-ring"}
      role="option"
      tabIndex={0}
      aria-selected={selected}
      aria-label={t("lookalikes.choose", { name })}
      onClick={show}
      onKeyDown={onKeyDown}
    >
      <span class="lookalikes__thumbs">
        {[group.show, ...group.others].map((r) => (
          <Thumb key={r.id} row={r} />
        ))}
      </span>
      <span class="lookalikes__what">
        <span class="lookalikes__count">
          {t(lk.isSplit(group, lk.tau.value) ? "lookalikes.row.split" : "lookalikes.row", {
            count: group.size,
            alike: alikeText(group.alike),
          })}
        </span>
        <span class="lookalikes__hint">{name}</span>
      </span>
    </div>
  );
}

export interface ThumbProps {
  row: api.FileRow;
}

/** A small square picture of a file of a group. */
function Thumb({ row }: ThumbProps): JSX.Element {
  const picture = pictureProps(row);
  return <GridTile ratio="1" title={row.name} alt={row.name} {...picture} />;
}

/** The label, the duplicates' column and the look-alikes' of one row of the table. */
type AgainstRow = readonly [string, string, string];

/** The rows of the table: what each finds, by what, what is done with them, what they need. */
const againstRows = (): AgainstRow[] =>
  (["finds", "by", "toDo", "needs"] as const).map((k) => [
    t(`lookalikes.vs.${k}`),
    t(`lookalikes.vs.${k}.duplicates`),
    t(`lookalikes.vs.${k}.lookalikes`),
  ]);

/** The label column, then the two kinds; nothing sorts. */
const againstColumns = (): TableColumn<"what" | "duplicates" | "lookalikes">[] => [
  { key: "what", label: "", width: "var(--column-short)" },
  { key: "duplicates", label: t("lookalikes.vs.duplicates"), width: "minmax(0, 1fr)" },
  { key: "lookalikes", label: t("lookalikes.vs.lookalikes"), width: "minmax(0, 1fr)" },
];

/** How look-alikes differ from duplicates (board 11), folded until asked for. */
function Against(): JSX.Element {
  return (
    <div class="lookalikes__against">
      <Disclosure title={t("lookalikes.vs.title")} defaultOpen={false}>
        <Table
          wrap
          aria-label={t("lookalikes.vs.title")}
          columns={againstColumns()}
          rows={againstRows()}
          draw={(r) => ({ key: r[0], cells: r })}
        />
      </Disclosure>
    </div>
  );
}
