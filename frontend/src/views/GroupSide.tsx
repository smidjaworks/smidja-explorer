// The side of groups at the left of a tool (boards 11 and 241): the heading
// with how many groups and files, Tighter and Looser with the likeness they
// need, the order, the groups read so far, Show more, and what the tool adds
// under them. Look-alikes and Descriptions draw their groups with it, so the
// one pattern has one component. Only layout is written here.

import type { ComponentChildren, JSX } from "preact";
import type { FileRow, LookalikeOrder } from "../api";
import { t } from "../i18n";
import type { Likeness } from "../likeness";
import { pictureProps } from "../picture";
import { Button, GridTile, Heading, SegmentedControl, type SegmentOption } from "../ui";
import { ShowMore } from "./ShowMore";
import { alikeText } from "./similarText";

/** The likeness the groups are made at, and Tighter and Looser on it. */
export interface TauBar {
  /** The likeness two files need to be joined, from 0 to 1. */
  tau: number;
  /** Tighter or Looser is making the groups again. */
  moving: boolean;
  tightest: boolean;
  loosest: boolean;
  onTighter: () => void;
  onLooser: () => void;
}

/** The bar of a tool's likeness, as it is now. */
export const barOf = (alike: Likeness): TauBar => ({
  tau: alike.tau.value,
  moving: alike.moving.value,
  tightest: alike.atTightest(),
  loosest: alike.atLoosest(),
  onTighter: () => void alike.tighter(),
  onLooser: () => void alike.looser(),
});

export interface GroupSideProps {
  title: string;
  /** How many groups and files, in count type beside the title. */
  count: string;
  /** What the groups are, under the title. */
  lead: string;
  bar: TauBar;
  order: LookalikeOrder;
  onOrder: (order: LookalikeOrder) => void;
  /** The listbox's name. */
  listLabel: string;
  /** The rows, GroupRows. */
  children: ComponentChildren;
  /** How many groups are not read yet, and the page "Show more" adds. */
  left: number;
  page: number;
  onMore: () => void;
  /** What the tool adds under the list. */
  foot?: ComponentChildren;
}

/** Why Tighter cannot act now: the groups are being made again, or the bar is at its top; "" when it can. */
function tighterWhy(bar: TauBar): string {
  if (bar.moving) return t("lookalikes.moving");
  return bar.tightest ? t("lookalikes.tightest", { alike: alikeText(bar.tau) }) : "";
}

/** Why Looser cannot act now, as tighterWhy. */
function looserWhy(bar: TauBar): string {
  if (bar.moving) return t("lookalikes.moving");
  return bar.loosest ? t("lookalikes.loosest", { alike: alikeText(bar.tau) }) : "";
}

/** Largest first, or most alike first. */
function orders(): SegmentOption<LookalikeOrder>[] {
  return [
    { value: "largest", label: t("lookalikes.order.largest") },
    { value: "alike", label: t("lookalikes.order.alike") },
  ];
}

export interface TauButtonsProps {
  bar: TauBar;
}

/** Tighter and Looser, each with why it cannot act, and the likeness they need now. */
export function TauButtons({ bar }: TauButtonsProps): JSX.Element {
  const tighter = tighterWhy(bar);
  const looser = looserWhy(bar);
  return (
    <div class="groupside__bar">
      <Button size="sm" disabled={tighter !== ""} reason={tighter} onClick={bar.onTighter}>
        {t("lookalikes.tighter")}
      </Button>
      <Button size="sm" disabled={looser !== ""} reason={looser} onClick={bar.onLooser}>
        {t("lookalikes.looser")}
      </Button>
      <span class="groupside__tau">{t("lookalikes.bar", { alike: alikeText(bar.tau) })}</span>
    </div>
  );
}

/** The side: the heading, Tighter and Looser, the order, the groups, Show more and the tool's foot. */
export function GroupSide(props: GroupSideProps): JSX.Element {
  const { title, count, lead, bar, order, onOrder, listLabel, children, left, page, onMore, foot } = props;
  return (
    <section class="panel tool__side groupside" aria-label={title}>
      <Heading title={title} count={count}>
        {lead}
      </Heading>
      <TauButtons bar={bar} />
      <SegmentedControl
        fill
        aria-label={t("lookalikes.order.label")}
        options={orders()}
        value={order}
        onChange={onOrder}
      />
      <div class="groupside__groups" role="listbox" aria-label={listLabel}>
        {children}
      </div>
      <ShowMore left={left} page={page} label={(n) => t("lookalikes.more", { count: n })} onMore={onMore} />
      {foot}
    </section>
  );
}

export interface GroupRowProps {
  /** The files shown at the row's start, the one the group is named by first; or `lead` in their place. */
  files?: readonly FileRow[];
  lead?: ComponentChildren;
  /** How many and how alike, in count type. */
  count: string;
  /** The muted line under it: the name of the file, or the description, the group is named by. */
  hint: string;
  selected: boolean;
  /** The row's accessible name. */
  label: string;
  onChoose: () => void;
}

/** One group: three of its files, how many and how alike, and what it is named by. A click, Enter or Space chooses it. */
export function GroupRow({ files = [], lead, count, hint, selected, label, onChoose }: GroupRowProps): JSX.Element {
  const onKeyDown = (e: KeyboardEvent): void => {
    if (e.key !== "Enter" && e.key !== " ") return;
    e.preventDefault();
    onChoose();
  };
  return (
    <div
      class={selected ? "groupside__row ap-ring is-selected" : "groupside__row ap-ring"}
      role="option"
      tabIndex={0}
      aria-selected={selected}
      aria-label={label}
      onClick={onChoose}
      onKeyDown={onKeyDown}
    >
      <span class="groupside__thumbs">{lead ?? files.map((r) => <Thumb key={r.id} row={r} />)}</span>
      <span class="groupside__what">
        <span class="groupside__count">{count}</span>
        <span class="groupside__hint" title={hint}>
          {hint}
        </span>
      </span>
    </div>
  );
}

export interface ThumbProps {
  row: FileRow;
}

/** A small square picture of a file of a group. */
function Thumb({ row }: ThumbProps): JSX.Element {
  const picture = pictureProps(row);
  return <GridTile ratio="1" title={row.name} alt={row.name} {...picture} />;
}
