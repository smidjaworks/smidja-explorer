import type { ComponentChildren, JSX } from "preact";
import { useEffect, useRef } from "preact/hooks";
import { takeFocus } from "./focus";

export interface StripProps<T> {
  /** The tiles in their order. */
  items: readonly T[];
  /** A key that stays with an item. */
  itemKey: (item: T) => string | number;
  /** Names an item's button: the file's name; undefined while it is on its way. */
  itemName: (item: T) => string | undefined;
  /** The item shown: chosen, and kept in view. */
  isCurrent: (item: T) => boolean;
  /** The tile of an item, a GridTile at the strip's one height: selected when current, with a caption or dashed when offered as its screen says. */
  renderTile: (item: T, current: boolean) => ComponentChildren;
  /** A click, or Left and Right from a tile: show this item. */
  onShow: (item: T) => void;
  /** Centre the tiles when they take less than the width, as the viewer's strip does. */
  centred?: boolean;
  /** What the strip shows. */
  "aria-label": string;
}

/** The index Left or Right leads to from `at`; -1 for another key or past an end. */
export function stripStep(key: string, at: number, count: number): number {
  const next = key === "ArrowLeft" ? at - 1 : key === "ArrowRight" ? at + 1 : -1;
  return next >= 0 && next < count ? next : -1;
}

/** A row of tiles of one height that scrolls sideways, the one shown chosen and kept in view; Left and Right move along it. */
export function Strip<T>({
  items,
  itemKey,
  itemName,
  isCurrent,
  renderTile,
  onShow,
  centred = false,
  "aria-label": ariaLabel,
}: StripProps<T>): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const at = items.findIndex(isCurrent);
  useEffect(() => {
    box.current?.querySelector<HTMLElement>(".ap-strip__thumb[aria-current=true]")?.scrollIntoView?.({
      block: "nearest",
      inline: "nearest",
    });
  }, [at, items.length]);
  const onKeyDown = (event: KeyboardEvent, from: number): void => {
    const next = stripStep(event.key, from, items.length);
    const item = items[next];
    if (next < 0 || item === undefined) return;
    event.preventDefault();
    event.stopPropagation();
    onShow(item);
    takeFocus(box.current?.querySelectorAll<HTMLElement>(".ap-strip__thumb")[next]);
  };
  return (
    <div ref={box} class={centred ? "ap-strip ap-strip--centred" : "ap-strip"} role="group" aria-label={ariaLabel}>
      {items.map((item, i) => {
        const current = i === at;
        return (
          <button
            key={itemKey(item)}
            type="button"
            class="ap-strip__thumb"
            aria-label={itemName(item)}
            aria-current={current}
            onClick={() => onShow(item)}
            onKeyDown={(e) => onKeyDown(e, i)}
          >
            {renderTile(item, current)}
          </button>
        );
      })}
    </div>
  );
}
