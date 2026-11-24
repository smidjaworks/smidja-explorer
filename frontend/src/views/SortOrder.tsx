// Sorting by several keys (design board 26, ADR 0035): the rows of an order,
// each a key and its direction, which the panel behind "More" and the
// default order in Settings share; and the panel itself. The only markup
// written here is layout.

import { signal } from "@preact/signals";
import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { SortBy, SortKey } from "../api";
import { t, type MessageKey } from "../i18n";
import * as ord from "../order";
import * as s from "../state";
import { Button, Menu, Picker, SegmentedControl, type SegmentOption } from "../ui";
import { useTakeFocus } from "../ui/focus";

type Way = "asc" | "desc";
type WayKey = Extract<MessageKey, `sort.way.${string}`>;

/** The panel behind "More" is open. */
export const panelOpen = signal(false);

/** A key's name, such as Added. */
export const keyName = (key: SortKey): string => t(`sort.${key}`);

/** One key with its arrow, such as Kind ↑. */
export const withArrow = (by: SortBy): string =>
  t(by.ascending ? "sort.ascending" : "sort.descending", { name: keyName(by.key) });

/** The order in words, such as "Kind ↑, then Added ↓". */
export function describe(order: readonly SortBy[]): string {
  const [first, second, third] = order.map(withArrow);
  if (first !== undefined && second !== undefined && third !== undefined)
    return t("sort.three", { first, second, third });
  if (first !== undefined && second !== undefined) return t("sort.two", { first, second });
  return first ?? keyName("created");
}

/** The names of the two ways a key runs, named after what it sorts: A to Z, newest first, largest first. */
function wayNames(key: SortKey): { up: WayKey; down: WayKey } {
  if (key === "created" || key === "modified") return { up: "sort.way.oldest", down: "sort.way.newest" };
  if (key === "size") return { up: "sort.way.smallest", down: "sort.way.largest" };
  return { up: "sort.way.az", down: "sort.way.za" };
}

/** The two ways, the key's natural one first. */
function ways(key: SortKey): SegmentOption<Way>[] {
  const names = wayNames(key);
  const up: SegmentOption<Way> = { value: "asc", label: t(names.up) };
  const down: SegmentOption<Way> = { value: "desc", label: t(names.down) };
  return ord.natural(key) ? [up, down] : [down, up];
}

export interface OrderRowsProps {
  order: readonly SortBy[];
  /** Called with the whole order after every change. */
  onChange: (order: SortBy[]) => void;
}

export interface OrderRowProps {
  order: readonly SortBy[];
  row: number;
  by: SortBy;
  onChange: (order: SortBy[]) => void;
}

/** One key of an order: its place, the key, its direction, and the way out for a key after the first. */
function OrderRow({ order, row, by, onChange }: OrderRowProps): JSX.Element {
  const [choosing, setChoosing] = useState(false);
  const pick = (key: SortKey): void => {
    setChoosing(false);
    onChange(ord.setKey(order, row, key));
  };
  return (
    <div class="sort-rows__item">
      <div class="sort-rows__row">
        <span class="sort-rows__place">{t(row === 0 ? "sort.first" : "sort.then")}</span>
        <Picker value={keyName(by.key)} expanded={choosing} onClick={() => setChoosing(!choosing)} />
        <SegmentedControl
          aria-label={t("sort.way")}
          options={ways(by.key)}
          value={by.ascending ? "asc" : "desc"}
          onChange={(way) => onChange(ord.setDirection(order, row, way === "asc"))}
        />
        {row > 0 ? (
          <Button
            variant="plain"
            size="sm"
            icon="close"
            iconOnly
            aria-label={t("sort.remove")}
            onClick={() => onChange(ord.remove(order, row))}
          />
        ) : null}
      </div>
      {choosing ? (
        <Menu
          autoFocus
          aria-label={t("toolbar.sort.label")}
          items={ord.keys.map((key) => ({ value: key, label: keyName(key), active: key === by.key }))}
          onSelect={pick}
          onClose={() => setChoosing(false)}
        />
      ) : null}
    </div>
  );
}

/** The keys of an order, one row each, and "Add a key" while there is room. */
export function OrderRows({ order, onChange }: OrderRowsProps): JSX.Element {
  return (
    <div class="sort-rows">
      {order.map((by, row) => (
        <OrderRow key={`${row}-${by.key}`} order={order} row={row} by={by} onChange={onChange} />
      ))}
      {order.length < ord.MAX_KEYS ? (
        <div class="sort-rows__actions">
          <Button variant="quiet" size="sm" icon="plus" onClick={() => onChange(ord.addKey(order))}>
            {t("sort.add")}
          </Button>
        </div>
      ) : null}
    </div>
  );
}

/** Escape closes the panel. */
function onPanelKey(event: KeyboardEvent): void {
  if (event.key !== "Escape" || event.defaultPrevented) return;
  event.preventDefault();
  panelOpen.value = false;
}

/** The panel behind "More": the open folder's order, and the way back to one key and to the default. */
function SortPanel(): JSX.Element {
  const order = s.order.value;
  const panel = useTakeFocus<HTMLDivElement>();
  return (
    <div
      ref={panel}
      class="sort-panel"
      role="dialog"
      tabIndex={-1}
      aria-label={t("toolbar.sort.label")}
      onKeyDown={onPanelKey}
    >
      <span class="sort-panel__title">{t("toolbar.sort.label")}</span>
      <OrderRows order={order} onChange={s.pickOrder} />
      <div class="sort-rows__actions">
        {order.length > 1 ? (
          <Button variant="quiet" size="sm" onClick={() => s.pickOrder(ord.firstOnly(order))}>
            {t("sort.oneKey")}
          </Button>
        ) : null}
        {s.ownOrder.value ? (
          <Button variant="quiet" size="sm" onClick={s.useDefaultOrder}>
            {t("sort.useDefault")}
          </Button>
        ) : null}
      </div>
    </div>
  );
}

/** "More", or the order in words while it has several keys; it opens the panel under it. */
export function SortMore(): JSX.Element {
  const order = s.order.value;
  const several = order.length > 1;
  return (
    <div class="sort-more">
      <Button variant={several ? "quiet" : "plain"} onClick={() => (panelOpen.value = !panelOpen.value)}>
        {several ? describe(order) : t("sort.more")}
      </Button>
      {panelOpen.value ? (
        <>
          <div class="sort-more__veil" onClick={() => (panelOpen.value = false)} />
          <SortPanel />
        </>
      ) : null}
    </div>
  );
}
