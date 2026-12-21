// The app's chooser of a library folder or a library file, drawn in a
// Dialog (board 205): the path as Breadcrumbs, a find Field, the rows as
// SidebarRows (a folder's icon or a file's thumbnail, its name, its count)
// and the states of a tab in their place. It never filters: Go sends only
// what may be shown, a page at a time (`onMore`), and only the rows in view
// are drawn. One Tab stop in the rows; the keys are Windows Explorer's list.

import type { CSSProperties, JSX, RefObject } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { Breadcrumbs } from "./Breadcrumbs";
import { chooserStep, isTypedKey, nextNamed, rowWindow, type RowWindow, type Typed } from "./chooserKeys";
import { cx, has } from "./cx";
import { EmptyState } from "./EmptyState";
import { Field } from "./Field";
import { takeFocus } from "./focus";
import { LoadFailed } from "./LoadFailed";
import { SidebarRow, type SidebarRowProps } from "./SidebarRow";
import { TabState } from "./TabState";

/** A row of the chooser, as Go sent it. */
export interface ChooserItem {
  key: string;
  name: string;
  /** Default folder. */
  kind?: "folder" | "file";
  /** At the right in mono: a folder's files. */
  count?: string;
  /** In mute after the name: a found row's folder. */
  detail?: string;
  /** A file's thumbnail, 24 px. */
  src?: string;
  /** The whole path, as the tooltip. */
  title?: string;
}

/** What is in place of the rows: nothing (ready), the first read, nothing found, or a read that failed. No rows while ready is empty. */
export type ChooserState = "ready" | "loading" | "none" | "failed";

/** The chooser's words, in the app's language. */
export interface ChooserWords {
  /** Names the path: Where you are. */
  path: string;
  /** Names the rows: Folders, or Folders and files. */
  list: string;
  loading: string;
  /** No folders here, or No files here. */
  empty: string;
  /** Nothing matches, and what was looked at. */
  none: string;
  noneDetail?: string;
  /** Could not read this folder, why, and Try again. */
  failed: string;
  failedDetail?: string;
  retry: string;
}

export interface ChooserProps {
  /** What is chosen: a folder (only folders are listed), or a file (folders to open, then files). */
  pick?: "folder" | "file";
  /** Where it is, from the top of what may be seen to the folder open. */
  crumbs: readonly string[];
  /** A crumb pressed: go to that folder. */
  onNavigate?: (index: number) => void;
  /** At the end of the path: 1,284 files. */
  badge?: string;
  /** The rows Go sent, in its order. */
  items: readonly ChooserItem[];
  /** The key of the row picked. */
  value?: string;
  /** A row clicked, or the pick moved by the keys. */
  onPick?: (key: string) => void;
  /** A folder opened: double-click, Right, or Enter when files are chosen. */
  onOpen?: (key: string) => void;
  /** Left or Backspace in the rows: the folder above; not called at the top crumb. */
  onUp?: () => void;
  /** Enter on a file or, when folders are chosen, on a folder; a file double-clicked. */
  onChoose?: (key: string) => void;
  /** With it, a find Field beside the path, named so. */
  findLabel?: string;
  query?: string;
  /** The find field typed in; Escape in it with words clears them first. */
  onQuery?: (text: string) => void;
  state?: ChooserState;
  words: ChooserWords;
  /** Try again, in the failed state. */
  onRetry?: () => void;
  /** The rows near the end of those sent are in view: the next page is asked. */
  onMore?: () => void;
  /** One line under the rows in mute: what the chooser is held to. */
  note?: string;
  /** Rows in view before the list scrolls. Default 9. */
  rows?: number;
  /** What is chosen, as the field's label. */
  "aria-label"?: string;
}

/** The rows the keys page by. */
const PAGE = 8;

/** How near the end of the rows sent, in rows, the next page is asked. */
const MORE_WITHIN = 20;

const isFile = (it: ChooserItem | undefined): boolean => it?.kind === "file";

/** The rows of the list's box, as elements. */
const rowsIn = (box: HTMLElement): HTMLElement[] => Array.from(box.querySelectorAll<HTMLElement>(".ap-chooser__row"));

/** The row of a key, when it is drawn. */
const rowOf = (box: HTMLElement, key: string): HTMLElement | undefined =>
  rowsIn(box).find((el) => el.dataset["key"] === key);

export interface RowProps {
  item: ChooserItem;
  picked: boolean;
  tabStop: boolean;
  onPick: ((key: string) => void) | undefined;
  onDouble: (item: ChooserItem) => void;
}

/** One row: a folder with its icon and count, or a file with its thumbnail. */
function Row({ item, picked, tabStop, onPick, onDouble }: RowProps): JSX.Element {
  const lead = isFile(item) ? (
    <span class="ap-chooser__thumb" aria-hidden="true">
      {has(item.src) ? <img src={item.src} alt="" draggable={false} /> : null}
    </span>
  ) : undefined;
  const mark: Pick<SidebarRowProps, "lead" | "icon"> = lead ? { lead } : { icon: "folder" };
  return (
    <SidebarRow
      label={item.name}
      {...mark}
      {...(has(item.detail) ? { note: item.detail } : {})}
      {...(has(item.count) ? { count: item.count } : {})}
      {...(has(item.title) ? { title: item.title } : {})}
      pressed={picked}
      press={{ class: "ap-chooser__row", key: item.key, tabStop, onDoubleClick: () => onDouble(item) }}
      onClick={() => onPick?.(item.key)}
    />
  );
}

export interface StateProps {
  pick: "folder" | "file";
  state: ChooserState;
  words: ChooserWords;
  onRetry: (() => void) | undefined;
}

/** What stands in place of the rows: the first read, a read that failed, nothing found, or an empty folder. */
function InPlace({ pick, state, words, onRetry }: StateProps): JSX.Element {
  if (state === "loading") return <TabState state="loading" title={words.loading} />;
  if (state === "failed") {
    return (
      <LoadFailed title={words.failed} action={words.retry} {...(onRetry ? { onAction: onRetry } : {})}>
        {words.failedDetail}
      </LoadFailed>
    );
  }
  if (state === "none") {
    return (
      <EmptyState plain icon="search" title={words.none}>
        {words.noneDetail}
      </EmptyState>
    );
  }
  return <EmptyState plain icon={pick === "file" ? "image" : "folder"} title={words.empty} />;
}

/** The height of the space standing for rows not drawn: `rows` steps, less the gap the list puts after it. */
function spacer(rows: number, win: RowWindow): CSSProperties {
  return { flex: "none", height: `${Math.max(rows * win.step - win.gap, 0)}px` };
}

/** What the list's box measures of itself: the step from one row to the next, the gap between them, and what is in view. */
interface Measured {
  step: number;
  gap: number;
  top: number;
  height: number;
}

const UNMEASURED: Measured = { step: 0, gap: 0, top: 0, height: 0 };

/** Measures the box: the step and the gap from its first two rows (0 until two are drawn and laid out), its scroll and its height. */
function measure(box: HTMLElement, was: Measured): Measured {
  const [first, second] = rowsIn(box);
  let { step, gap } = was;
  if (first && second && second.offsetTop > first.offsetTop) {
    step = second.offsetTop - first.offsetTop;
    gap = step - first.offsetHeight;
  }
  return { step, gap, top: box.scrollTop, height: box.clientHeight };
}

const same = (a: Measured, b: Measured): boolean =>
  a.step === b.step && a.gap === b.gap && a.top === b.top && a.height === b.height;

/** The list's window: which rows are drawn, kept in step with its scroll. */
function useWindow(box: RefObject<HTMLDivElement | null>, count: number): { win: RowWindow; onScroll: () => void } {
  const [seen, setSeen] = useState<Measured>(UNMEASURED);
  const read = (): void => {
    const el = box.current;
    if (!el) return;
    const now = measure(el, seen);
    if (!same(now, seen)) setSeen(now);
  };
  useLayoutEffect(read);
  return { win: rowWindow(count, seen.step, seen.gap, seen.top, seen.height), onScroll: read };
}

/** Scrolls the box so the row at an index is in view, drawn or not. */
function showRow(box: HTMLElement, at: number, win: RowWindow): void {
  if (win.step <= 0) return;
  const top = at * win.step;
  if (top < box.scrollTop) box.scrollTop = top;
  else if (top + win.step > box.scrollTop + box.clientHeight) box.scrollTop = top + win.step - box.clientHeight;
}

interface ListKeys {
  onKeyDown: (event: KeyboardEvent) => void;
  /** The key of the row the focus goes to once it is drawn. */
  wanted: RefObject<string | null>;
}

/** Enter on the picked row: a folder is opened while files are chosen, anything else is the choice. */
function enter(p: ChooserProps, it: ChooserItem): void {
  if (!isFile(it) && p.pick === "file") p.onOpen?.(it.key);
  else p.onChoose?.(it.key);
}

/** A key on the picked row, opening or choosing it: done, true. */
function actOn(p: ChooserProps, it: ChooserItem, key: string): boolean {
  if (key === "Enter") enter(p, it);
  else if (key === "ArrowRight" && !isFile(it)) p.onOpen?.(it.key);
  else return false;
  return true;
}

/** A key that opens, chooses or goes up: done, true. */
function act(p: ChooserProps, it: ChooserItem | undefined, key: string): boolean {
  if (it && actOn(p, it, key)) return true;
  if ((key !== "ArrowLeft" && key !== "Backspace") || p.crumbs.length <= 1) return false;
  p.onUp?.();
  return true;
}

/** The keys of the rows: the pick moved (and the focus with it, the row scrolled into view), a folder opened, the choice made, the folder above. */
function useListKeys(p: ChooserProps, box: RefObject<HTMLDivElement | null>, win: RowWindow): ListKeys {
  const typed = useRef<Typed>({ text: "", at: 0 });
  const wanted = useRef<string | null>(null);
  const at = p.items.findIndex((it) => it.key === p.value);
  const move = (event: KeyboardEvent, el: HTMLElement): void => {
    let to = chooserStep(event.key, at, p.items.length, PAGE);
    if (to < 0 && isTypedKey(event)) to = nextNamed(p.items, at, typed.current, event.key, Date.now());
    const item = p.items[to];
    if (!item) return;
    event.preventDefault();
    p.onPick?.(item.key);
    showRow(el, to, win);
    // Drawn already, the row takes the focus now; else once the scroll has drawn it.
    wanted.current = takeFocus(rowOf(el, item.key)) ? null : item.key;
    if (to >= p.items.length - 1) p.onMore?.();
  };
  const onKeyDown = (event: KeyboardEvent): void => {
    const el = box.current;
    if (!el || !(event.target instanceof Node) || !el.contains(event.target)) return;
    if (act(p, p.items[at], event.key)) event.preventDefault();
    else move(event, el);
  };
  return { onKeyDown, wanted };
}

/** What the list's box is told of the focus coming and going. */
interface FocusNotes {
  onFocusIn: () => void;
  onFocusOut: (event: FocusEvent) => void;
}

/** The list's one tab stop, the box itself when it has no row. */
const tabStopOf = (box: HTMLElement): HTMLElement =>
  box.querySelector<HTMLElement>('.ap-chooser__row[tabindex="0"]') ?? box;

/** Keeps the focus in the rows: on the row the keys moved to once it is drawn, and, when the rows it was on were replaced, on the tab stop of the new ones (the box itself when there is none). */
function useRowFocus(box: RefObject<HTMLDivElement | null>, wanted: RefObject<string | null>): FocusNotes {
  const within = useRef(false);
  useLayoutEffect(() => {
    const el = box.current;
    if (!el) return;
    const row = wanted.current === null ? undefined : rowOf(el, wanted.current);
    if (row) {
      wanted.current = null;
      takeFocus(row);
      return;
    }
    const on = document.activeElement;
    if (within.current && (on === null || on === document.body || !on.isConnected)) takeFocus(tabStopOf(el));
  });
  return {
    onFocusIn: () => {
      within.current = true;
    },
    // Gone to something outside the rows; a row taken off the page says nothing, or goes nowhere.
    onFocusOut: (event) => {
      const to = event.relatedTarget;
      if (to instanceof Node && !box.current?.contains(to)) within.current = false;
    },
  };
}

/** A new list (another folder, other words) starts at its top, or with the row picked in view. */
function useListStart(box: RefObject<HTMLDivElement | null>, p: ChooserProps, win: RowWindow): void {
  const list = `${p.crumbs.join("/")}\n${p.query ?? ""}`;
  const measured = win.step > 0;
  useLayoutEffect(() => {
    const el = box.current;
    if (!el) return;
    const at = p.items.findIndex((it) => it.key === p.value);
    if (at >= 0) showRow(el, at, win);
    else el.scrollTop = 0;
  }, [list, measured]);
}

/** Asks the next page when the rows near the end of those sent are drawn. */
function useMore(win: RowWindow, count: number, onMore: (() => void) | undefined): void {
  const near = count > 0 && win.end >= count - MORE_WITHIN && win.step > 0;
  useLayoutEffect(() => {
    if (near) onMore?.();
  }, [near, count]);
}

export interface FindProps {
  label: string;
  query: string;
  onQuery: ((text: string) => void) | undefined;
  /** Down from the field: to the rows. */
  onDown: () => void;
  inner: RefObject<HTMLDivElement | null>;
}

/** The find field beside the path: Escape with words clears them and goes no further; Down goes to the rows. */
function Find({ label, query, onQuery, onDown, inner }: FindProps): JSX.Element {
  const onKeyDown = (event: KeyboardEvent): void => {
    if (event.key === "Escape" && query !== "") {
      event.stopPropagation();
      event.preventDefault();
      onQuery?.("");
    } else if (event.key === "ArrowDown") {
      event.preventDefault();
      onDown();
    }
  };
  return (
    <div ref={inner} class="ap-chooser__find" onKeyDown={onKeyDown}>
      <Field search aria-label={label} placeholder={label} value={query} onChange={(text) => onQuery?.(text)} />
    </div>
  );
}

export interface TopProps {
  p: ChooserProps;
  find: RefObject<HTMLDivElement | null>;
  /** Down from the find field: to the rows. */
  toRows: () => void;
}

/** The path with its badge, and the find field beside it. */
function Top({ p, find, toRows }: TopProps): JSX.Element {
  return (
    <div class="ap-chooser__top">
      <div class="ap-chooser__crumbs">
        <Breadcrumbs
          items={p.crumbs}
          aria-label={p.words.path}
          {...(has(p.badge) ? { badge: p.badge } : {})}
          {...(p.onNavigate ? { onNavigate: p.onNavigate } : {})}
        />
      </div>
      {has(p.findLabel) ? (
        <Find label={p.findLabel} query={p.query ?? ""} onQuery={p.onQuery} onDown={toRows} inner={find} />
      ) : null}
    </div>
  );
}

export interface DrawnProps {
  p: ChooserProps;
  win: RowWindow;
}

/** The rows in the window, with the space of those not drawn above and below them. */
function Drawn({ p, win }: DrawnProps): JSX.Element {
  const { items } = p;
  const at = items.findIndex((it) => it.key === p.value);
  const stop = Math.min(Math.max(at, win.start), Math.max(win.end - 1, 0));
  const onDouble = (it: ChooserItem): void => (isFile(it) ? p.onChoose : p.onOpen)?.(it.key);
  return (
    <>
      {win.start > 0 ? <div aria-hidden="true" style={spacer(win.start, win)} /> : null}
      {items.slice(win.start, win.end).map((item, i) => (
        <Row
          key={item.key}
          item={item}
          picked={item.key === p.value}
          tabStop={win.start + i === stop}
          onPick={p.onPick}
          onDouble={onDouble}
        />
      ))}
      {win.end < items.length ? <div aria-hidden="true" style={spacer(items.length - win.end, win)} /> : null}
    </>
  );
}

/** The app's chooser of a library folder or a library file: its path, its find field, its rows or the state in their place, and what it is held to. */
export function Chooser(props: ChooserProps): JSX.Element {
  const { pick = "folder", items, state = "ready", words, note, rows } = props;
  const box = useRef<HTMLDivElement>(null);
  const find = useRef<HTMLDivElement>(null);
  const listed = state === "ready" && items.length > 0;
  const { win, onScroll } = useWindow(box, listed ? items.length : 0);
  const keys = useListKeys(props, box, win);
  const focus = useRowFocus(box, keys.wanted);
  useListStart(box, props, win);
  useMore(win, listed ? items.length : 0, props.onMore);
  const onKeyDown = (event: KeyboardEvent): void => {
    if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "f" && find.current) {
      event.preventDefault();
      takeFocus(find.current.querySelector("input"));
    } else if (!(event.target instanceof HTMLInputElement)) keys.onKeyDown(event);
  };
  const toRows = (): void => {
    if (box.current) takeFocus(tabStopOf(box.current));
  };
  return (
    <div class="ap-chooser" role="group" aria-label={props["aria-label"]} onKeyDown={onKeyDown}>
      <Top p={props} find={find} toRows={toRows} />
      <div
        ref={box}
        class={cx("ap-chooser__list", !listed && "is-state")}
        role="group"
        tabIndex={-1}
        aria-label={words.list}
        aria-busy={state === "loading" || undefined}
        style={rows === undefined ? undefined : { "--ap-chooser-rows": String(rows) }}
        onScroll={onScroll}
        onFocusIn={focus.onFocusIn}
        onFocusOut={focus.onFocusOut}
      >
        {listed ? (
          <Drawn p={props} win={win} />
        ) : (
          <InPlace pick={pick} state={state} words={words} onRetry={props.onRetry} />
        )}
      </div>
      {has(note) ? <span class="ap-chooser__note">{note}</span> : null}
    </div>
  );
}
