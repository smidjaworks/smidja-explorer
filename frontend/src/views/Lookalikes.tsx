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
import { findSimilarOf, isFindKey } from "../findsimilar";
import { t } from "../i18n";
import { isTyping } from "../keymap";
import { stepByKey } from "../tilesize";
import * as lk from "../lookalikes";
import { lookInLookalikes } from "../looks";
import { failedPictures, pictureFailed, pictureUrl } from "../picture";
import * as sel from "../selection";
import { closeLookalikes, lookalikesShown } from "../tabs";
import {
  Button,
  Disclosure,
  EmptyState,
  GridTile,
  Heading,
  SegmentedControl,
  Status,
  Table,
  type SegmentOption,
  type TableColumn,
} from "../ui";
import { GroupPanel } from "./LookalikeGroup";
import { Problem } from "./Problem";
import { alikeText } from "./similarText";
import { questionOpen, useTakesKeys } from "./takesKeys";

/** The keys of the tab: Escape clears the selection, then closes it; Ctrl+A selects the group's files; Enter opens the file under the cursor in the look-only viewer (board 57); Shift+S finds similar; I says why it is in the group; Ctrl+ and Ctrl- step the size of the tiles. */
function onKey(event: KeyboardEvent): void {
  if (event.defaultPrevented || questionOpen() || isTyping(event.target) || stepByKey(event)) return;
  if (event.key === "Escape") {
    event.preventDefault();
    if (sel.size(lk.selection.value) > 0) lk.selection.value = sel.clear(lk.selection.value);
    else closeLookalikes();
  } else if (event.key.toLowerCase() === "a" && event.ctrlKey && !event.altKey && !event.shiftKey) {
    event.preventDefault();
    lk.selectAll();
  } else if (event.key === "Enter" && !event.ctrlKey && !(event.target instanceof HTMLButtonElement) && openCursor()) {
    event.preventDefault();
  } else if (isFindKey(event) && findFromCursor()) {
    event.preventDefault();
  } else if (event.key.toLowerCase() === "i" && !event.ctrlKey && !event.altKey && !event.metaKey && whyCursor()) {
    event.preventDefault();
  }
}

/** Shift+S (board 71): find similar on the files selected, else on the one under the cursor. */
function findFromCursor(): boolean {
  const picked = lk.selectedFiles();
  const at = lk.files.value?.[lk.selection.value.cursor];
  const rows = picked.length > 0 ? picked : at ? [at] : [];
  if (rows.length > 0) void findSimilarOf(rows);
  return rows.length > 0;
}

/** Opens "Why it is here" for the file under the cursor, under its tile, when the cursor is on one. */
function whyCursor(): boolean {
  const at = lk.files.value?.[lk.selection.value.cursor];
  if (!at) return false;
  const tile = document.querySelector(`.lookalikes__group [data-file="${at.id}"]`);
  const box = tile?.getBoundingClientRect();
  lk.openWhy(at.id, box ? { x: box.left, y: box.bottom } : { x: window.innerWidth / 2, y: window.innerHeight / 3 });
  return true;
}

/** Opens the file under the cursor of the group's files, when the cursor is on one. */
function openCursor(): boolean {
  const at = lk.files.value?.[lk.selection.value.cursor];
  if (at) lookInLookalikes(at.id);
  return at !== undefined;
}

/** The look-alike groups over the browser while their tab is shown, or nothing. */
export function Lookalikes(): JSX.Element | null {
  return lookalikesShown() ? <OpenLookalikes /> : null;
}

/** The open tab. It takes the keyboard while it is open and gives it back after. */
function OpenLookalikes(): JSX.Element {
  const root = useTakesKeys(onKey);
  return (
    <div class="tagman lookalikes" ref={root} tabIndex={-1}>
      <Problem />
      <Body />
    </div>
  );
}

/** While the groups are read, without the model, with none yet, or the list and the group chosen. */
function Body(): JSX.Element {
  const list = lk.groups.value;
  if (list === null) {
    return (
      <div class="panel dupes__state">
        <Status>{t("lookalikes.reading")}</Status>
      </div>
    );
  }
  const group = lk.current();
  if (!group) {
    const noModel = lk.failed.value === api.REASON_NO_EMBEDDER;
    return (
      <div class="panel dupes__state">
        <EmptyState plain icon="layers" title={t("lookalikes.none")}>
          {t(noModel ? "lookalikes.noModel" : "lookalikes.noneBody")}
        </EmptyState>
      </div>
    );
  }
  return (
    <div class="tagman__body lookalikes__body">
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

/** The heading, Tighter and Looser, the order, the groups read so far, and what look-alikes are. */
function GroupList({ groups, chosen }: GroupListProps): JSX.Element {
  const left = lk.total.value - groups.length;
  const counts = {
    groups: t("lookalikes.groups", { count: lk.total.value }),
    files: t("lookalikes.files", { count: lk.filesInGroups.value }),
  };
  return (
    <section class="panel lookalikes__list" aria-label={t("lookalikes.title")}>
      <Heading title={t("lookalikes.title")} count={t("lookalikes.count", counts)}>
        {t("lookalikes.body")}
      </Heading>
      <div class="lookalikes__bar">
        <Button size="sm" onClick={() => void lk.tighter()}>
          {t("lookalikes.tighter")}
        </Button>
        <Button size="sm" onClick={() => void lk.looser()}>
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
      <div class="lookalikes__groups" role="list" aria-label={t("lookalikes.list")}>
        {groups.map((g) => (
          <GroupRow key={g.id} group={g} selected={g.id === chosen} />
        ))}
      </div>
      {left > 0 ? (
        <span class="dupes__more">
          <Button variant="plain" size="sm" onClick={() => void lk.more()}>
            {t("lookalikes.more", { count: Math.min(left, lk.PAGE) })}
          </Button>
        </span>
      ) : null}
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
      class={selected ? "lookalikes__row is-selected" : "lookalikes__row"}
      role="listitem"
      tabIndex={0}
      aria-current={selected}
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
  const src = pictureUrl(row, failedPictures.value);
  return (
    <GridTile
      ratio="1"
      title={row.name}
      alt={row.name}
      {...(src === undefined ? {} : { src, onPictureError: () => pictureFailed(src) })}
    />
  );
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
  { key: "what", label: "", width: "72px" },
  { key: "duplicates", label: t("lookalikes.vs.duplicates"), width: "minmax(0, 1fr)" },
  { key: "lookalikes", label: t("lookalikes.vs.lookalikes"), width: "minmax(0, 1fr)" },
];

/** How look-alikes differ from duplicates (board 11), folded until asked for. */
function Against(): JSX.Element {
  return (
    <div class="lookalikes__against">
      <Disclosure title={t("lookalikes.vs.title")} defaultOpen={false}>
        <Table
          aria-label={t("lookalikes.vs.title")}
          columns={againstColumns()}
          rows={againstRows()}
          draw={(r) => ({ key: r[0], cells: r })}
        />
      </Disclosure>
    </div>
  );
}
