import type { ComponentChildren, JSX, RefObject } from "preact";
import { useEffect, useId, useRef, useState } from "preact/hooks";
import { Button } from "./Button";
import { cx, has } from "./cx";
import { useDrop, type DropBinding, type DropProps } from "./drop";
import { FaceCutout } from "./FaceCutout";
import { Icon, type IconName } from "./Icon";
import type { RelationPicture } from "./RelationList";
import { SidebarRow } from "./SidebarRow";
import { takeFocus } from "./focus";

/** One row of a ReorderList. */
export interface ReorderItem<K extends string | number> {
  readonly key: K;
  /** A name the user owns, shown as it is. */
  readonly label: string;
  /** Before the label: a pin's icon, a tag's kind. */
  readonly icon?: IconName;
  /** In place of the icon: a tag's picture, or the face a person is recognised by, round at 20 px; with only an `icon`, that icon in the middle of the same 20 px, so the names of a list line up. */
  readonly face?: RelationPicture;
  /** The icon's colour, for a pin the owner coloured; the mute of the list without it. */
  readonly tint?: "cool" | "warm";
  /** After the label, in count type. */
  readonly count?: string;
  /** Show the count as something that needs attention, an alert Badge, as SidebarRow's. */
  readonly alert?: boolean;
  /** A short word at the right, such as Not found. */
  readonly note?: string;
  /** Tooltip, such as the full path. */
  readonly title?: string;
  /** The place the owner is in: drawn as a current row, aria-current. */
  readonly current?: boolean;
  /** A filter turned on, such as a tag or a site of the sidebar: aria-pressed, drawn as a current row. */
  readonly pressed?: boolean;
  /** Cannot be opened now: in mute. */
  readonly muted?: boolean;
  /** The row also takes a drop, as a DropTarget: a collection takes files, a tag tags them; a row of the list dragged over it is never that drop. */
  readonly drop?: DropProps;
  /** The row's own control, after its press and before its cross, such as a MenuButton for how a part opens. */
  readonly end?: ComponentChildren;
}

/** A row the screen draws in place of a press, such as the field of a pin being renamed. */
export interface ReorderEditing<K extends string | number> {
  readonly key: K;
  readonly field: ComponentChildren;
}

export interface ReorderListProps<K extends string | number> {
  /** The rows in the owner's order. */
  items: readonly ReorderItem<K>[];
  /** A drop or Ctrl+Shift+Up or Down: the row `key` goes to position `to`. The screen stores the order. Without it the rows are not dragged. */
  onMove?: (key: K, to: number) => void;
  /** A click, Enter or Space on a row, such as opening a pin. */
  onPress?: (key: K, event: MouseEvent) => void;
  /** Adds a small cross at the end of each row, such as Stop showing first. */
  onRemove?: (key: K) => void;
  /** Names a row's cross by its label. Pass it with onRemove. */
  removeLabel?: (name: string) => string;
  /** How to move a row from the keyboard: in mute under the list and as each row's description. */
  moveHint?: string;
  /** One line in mute when there are no rows. */
  empty?: string;
  /**
   * The drop line the screen keeps for a drag from outside the list (the pins take the app's items and Explorer's
   * files): before the row at that position, the count of rows for after the last; null for none. A drag of a row
   * of the list shows its own line.
   */
  dropAt?: number | null;
  /** A right click on a row, for its menu. */
  onContextMenu?: (key: K, event: MouseEvent) => void;
  /** A middle click on a row, such as opening a pin in a new tab. */
  onMiddleClick?: (key: K) => void;
  /** The keys pressed on a row that the list does not take itself (it takes Ctrl+Shift+Up and Down). */
  onKeyDown?: (key: K, event: KeyboardEvent) => void;
  /** A row drawn by the screen in place of its press. */
  editing?: ReorderEditing<K>;
  /** Names the list. */
  "aria-label": string;
}

/** The middle button's number in a mouse event. */
const MIDDLE = 1;

/** The position Ctrl+Shift+Up or Down moves the row at `at` to among `count`; undefined for another key or past an end. */
export function keyMoveTo(event: KeyboardEvent, at: number, count: number): number | undefined {
  if (!event.ctrlKey || !event.shiftKey || event.altKey) return undefined;
  const to = event.key === "ArrowUp" ? at - 1 : event.key === "ArrowDown" ? at + 1 : -1;
  return to >= 0 && to < count ? to : undefined;
}

/** The position a row at `from` takes when dropped on the line before position `line`. */
export const droppedAt = (from: number, line: number): number => (line > from ? line - 1 : line);

/** A drag of a row within the list: the row dragged and the line it would drop at. */
interface RowDrag {
  from: number | null;
  line: number | null;
  start: (at: number, event: DragEvent, label: string) => void;
  over: (at: number, event: DragEvent) => void;
  drop: (event: DragEvent) => void;
  end: () => void;
}

/** The drop line a drag over the row at `at` shows: above it in its top half, under it in the bottom. */
function lineOver(at: number, event: DragEvent): number {
  const box = event.currentTarget instanceof Element ? event.currentTarget.getBoundingClientRect() : null;
  return box && event.clientY > box.top + box.height / 2 ? at + 1 : at;
}

/** The drag of a row: the line follows the pointer, a drop moves the row there. */
function useRowDrag(move: (from: number, to: number) => void): RowDrag {
  const [from, setFrom] = useState<number | null>(null);
  const [line, setLine] = useState<number | null>(null);
  const end = (): void => {
    setFrom(null);
    setLine(null);
  };
  return {
    from,
    line,
    start: (at, event, label) => {
      setFrom(at);
      if (!event.dataTransfer) return;
      event.dataTransfer.effectAllowed = "move";
      event.dataTransfer.setData("text/plain", label);
    },
    over: (at, event) => {
      if (from === null) return;
      event.preventDefault();
      setLine(lineOver(at, event));
    },
    drop: (event) => {
      if (from === null) return;
      event.preventDefault();
      event.stopPropagation();
      if (line !== null) move(from, droppedAt(from, line));
      end();
    },
    end,
  };
}

/**
 * After a move by the keys, the focus goes to the row moved, wherever it is
 * drawn: once, on the first list the screen gives after the press. A screen
 * that did not move the row (it refused) leaves the focus where it is.
 */
function useFollow<K extends string | number>(
  box: RefObject<HTMLDivElement | null>,
  items: readonly ReorderItem<K>[],
): (key: K) => void {
  const follow = useRef<{ key: K; list: readonly ReorderItem<K>[] } | null>(null);
  useEffect(() => {
    const want = follow.current;
    if (want === null || want.list === items) return;
    follow.current = null;
    const at = items.findIndex((item) => item.key === want.key);
    takeFocus(box.current?.querySelectorAll<HTMLElement>(".ap-reorder__press")[at]);
  });
  return (key) => {
    follow.current = { key, list: items };
  };
}

/** What every row of one list shares. */
interface RowContext<K extends string | number> {
  props: ReorderListProps<K>;
  drag: RowDrag;
  hint: string | undefined;
  keyMove: (at: number, event: KeyboardEvent) => void;
}

export interface ReorderPressProps<K extends string | number> {
  item: ReorderItem<K>;
  at: number;
  x: RowContext<K>;
}

export interface LeadProps<K extends string | number> {
  item: ReorderItem<K>;
}

/** The side of a picture before a row's label; the row's height does not change. */
const FACE = 20;

/** What is before a row's label: a tag's picture or a face, round, else the icon. */
function Lead<K extends string | number>({ item }: LeadProps<K>): JSX.Element | null {
  if (item.face) return <FaceCutout size={FACE} shape="round" {...item.face} />;
  return item.icon ? <Icon name={item.icon} /> : null;
}

/** A row's one press: a SidebarRow with its face or its icon, its label, its note and count, and the list's keys. */
function ReorderPress<K extends string | number>({ item, at, x }: ReorderPressProps<K>): JSX.Element {
  const { onPress, onContextMenu, onMiddleClick } = x.props;
  return (
    <SidebarRow
      label={item.label}
      lead={<Lead item={item} />}
      {...(has(item.count) ? { count: item.count } : {})}
      {...(has(item.note) ? { note: item.note } : {})}
      {...(item.title === undefined ? {} : { title: item.title })}
      {...(item.pressed === undefined ? {} : { pressed: item.pressed })}
      current={item.current === true}
      alert={item.alert === true}
      muted={item.muted === true}
      {...(onPress ? { onClick: (e: MouseEvent) => onPress(item.key, e) } : {})}
      {...(onContextMenu ? { onContextMenu: (e: MouseEvent) => onContextMenu(item.key, e) } : {})}
      press={{
        class: cx("ap-reorder__press", item.tint && `ap-reorder__press--${item.tint}`),
        describedBy: x.hint,
        onKeyDown: (e) => x.keyMove(at, e),
        onMouseDown: onMiddleClick ? (e) => e.button === MIDDLE && e.preventDefault() : undefined,
        onAuxClick: onMiddleClick ? (e) => e.button === MIDDLE && onMiddleClick(item.key) : undefined,
      }}
    />
  );
}

export interface ReorderRowProps<K extends string | number> {
  item: ReorderItem<K>;
  at: number;
  x: RowContext<K>;
}

/** What a row does with a drag. */
interface RowHandlers {
  onDragStart: ((event: DragEvent) => void) | undefined;
  onDragEnter: (event: DragEvent) => void;
  onDragOver: (event: DragEvent) => void;
  onDragLeave: (event: DragEvent) => void;
  onDrop: (event: DragEvent) => void;
  onDragEnd: () => void;
}

/** The drag's handlers of a row: a row of the list dragged moves among them, anything else is the row's own drop. */
function rowHandlers<K extends string | number>(
  at: number,
  label: string,
  x: RowContext<K>,
  own: DropBinding<HTMLLIElement>,
): RowHandlers {
  const mine = (): boolean => x.drag.from !== null;
  return {
    onDragStart: x.props.onMove ? (e: DragEvent) => x.drag.start(at, e, label) : undefined,
    onDragEnter: (e: DragEvent) => (mine() ? undefined : own.handlers.onDragEnter?.(e)),
    onDragOver: (e: DragEvent) => (mine() ? x.drag.over(at, e) : own.handlers.onDragOver?.(e)),
    onDragLeave: (e: DragEvent) => (mine() ? undefined : own.handlers.onDragLeave?.(e)),
    onDrop: (e: DragEvent) => (mine() ? x.drag.drop(e) : own.handlers.onDrop?.(e)),
    onDragEnd: x.drag.end,
  };
}

/** One row: dragged by itself when the list moves rows, its press, its own control, its cross when rows can go, its own drop. */
function ReorderRow<K extends string | number>({ item, at, x }: ReorderRowProps<K>): JSX.Element {
  const { onRemove, removeLabel, editing, onMove } = x.props;
  const own = useDrop<HTMLLIElement>(item.drop);
  if (editing && editing.key === item.key) return <li class="ap-reorder__edit">{editing.field}</li>;
  const name = removeLabel?.(item.label);
  return (
    <li
      ref={own.ref}
      {...own.attributes}
      class={cx("ap-reorder__row", !onMove && "is-fixed", own.classes, x.drag.from === at && "is-dragged")}
      data-reorder-index={at}
      draggable={onMove !== undefined}
      {...rowHandlers(at, item.label, x, own)}
    >
      <ReorderPress item={item} at={at} x={x} />
      {item.end !== undefined && item.end !== null ? <span class="ap-reorder__end">{item.end}</span> : null}
      {onRemove ? (
        <Button
          size="xs"
          variant="plain"
          icon="close"
          iconOnly
          {...(name !== undefined ? { "aria-label": name, title: name } : {})}
          onClick={() => onRemove(item.key)}
        />
      ) : null}
    </li>
  );
}

/** The drop line, as a row of the list. */
const DropLine = (): JSX.Element => <li class="ap-drop-line" aria-hidden="true" />;

export interface ReorderRowsProps<K extends string | number> {
  x: RowContext<K>;
}

/** The rows with the drop line where a drop would go. */
function ReorderRows<K extends string | number>({ x }: ReorderRowsProps<K>): JSX.Element {
  const { items } = x.props;
  const line = x.drag.from !== null ? x.drag.line : (x.props.dropAt ?? null);
  return (
    <ul class="ap-reorder__list" aria-label={x.props["aria-label"]}>
      {items.map((item, at) => [
        line === at ? <DropLine key="|line" /> : null,
        <ReorderRow key={item.key} item={item} at={at} x={x} />,
      ])}
      {line === items.length ? <DropLine key="|line" /> : null}
    </ul>
  );
}

/**
 * A list the owner puts in order: drag a row (the drop line shows where it goes) or Ctrl+Shift+Up and Down on it,
 * the focus going with it. The screen stores the order through onMove(key, to).
 */
export function ReorderList<K extends string | number>(props: ReorderListProps<K>): JSX.Element {
  const { items, onMove, onKeyDown, moveHint, empty } = props;
  const box = useRef<HTMLDivElement>(null);
  const hintId = useId();
  const follow = useFollow(box, items);
  const move = (from: number, to: number): void => {
    const item = items[from];
    if (item && onMove && to !== from && to >= 0 && to < items.length) onMove(item.key, to);
  };
  const drag = useRowDrag(move);
  const keyMove = (at: number, event: KeyboardEvent): void => {
    const item = items[at];
    if (!item) return;
    const to = keyMoveTo(event, at, items.length);
    if (to === undefined) {
      if (!(event.ctrlKey && event.shiftKey && (event.key === "ArrowUp" || event.key === "ArrowDown"))) {
        onKeyDown?.(item.key, event);
      }
      return;
    }
    event.preventDefault();
    follow(item.key);
    move(at, to);
  };
  const hint = items.length > 0 && has(moveHint) ? hintId : undefined;
  const x: RowContext<K> = { props, drag, hint, keyMove };
  return (
    <div ref={box} class="ap-reorder">
      {items.length > 0 || props.dropAt === 0 ? <ReorderRows x={x} /> : null}
      {items.length === 0 && has(empty) ? <span class="ap-reorder__empty">{empty}</span> : null}
      {hint ? (
        <span id={hintId} class="ap-reorder__hint">
          {moveHint}
        </span>
      ) : null}
    </div>
  );
}
