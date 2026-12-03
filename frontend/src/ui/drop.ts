// What every drop target shares (DropTarget, a Disclosure with `drop`, a tab
// with `drop`): the drag's handlers, the attributes that let Explorer's files
// land on it, and whether something it takes is over it. Wails marks an
// element that carries data-file-drop-target with the class
// file-drop-target-active while files from Explorer are held over it; that
// means the same as `over`, so it draws ap-drop is-over.

import type { RefObject } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { cx } from "./cx";

/** The class the Wails runtime puts on a file drop target while files from Explorer are over it. */
export const WAILS_DROP_ACTIVE = "file-drop-target-active";

/** The attribute that makes an element a file drop target for the Wails runtime. */
export const WAILS_DROP_TARGET = "data-file-drop-target";

/** The drag's handlers of a drop target, as given. */
export interface DropHandlers {
  onDragEnter?: (event: DragEvent) => void;
  onDragOver?: (event: DragEvent) => void;
  onDragLeave?: (event: DragEvent) => void;
  onDrop?: (event: DragEvent) => void;
}

/** A drop target's state: whether a drag it takes is over it, the attributes for Explorer's files, its handlers. */
export interface DropProps extends DropHandlers {
  /** Something it takes is held over it, as the screen tells from the drag. */
  over?: boolean;
  /** Attributes that let files from Explorer land on it (data-file-drop-target and what Go reads); while Wails marks it, it is over too. */
  files?: Readonly<Record<string, string>>;
}

/** Whether the element carries Wails' mark of files held over it now. */
const marked = (el: HTMLElement | null): boolean => el?.classList.contains(WAILS_DROP_ACTIVE) ?? false;

/** Whether Wails marks the element as having files from Explorer over it; watched only with `watch`. */
export function useFileDropOver(el: RefObject<HTMLElement | null>, watch: boolean): boolean {
  const [over, setOver] = useState<boolean>(false);
  useLayoutEffect(() => {
    const node = el.current;
    if (!watch || !node || typeof MutationObserver === "undefined") return undefined;
    setOver(marked(node));
    const observer = new MutationObserver(() => setOver(marked(node)));
    observer.observe(node, { attributes: true, attributeFilter: ["class"] });
    return () => observer.disconnect();
  }, [watch]);
  return watch && over;
}

/**
 * The classes of the drop state: `ap-drop`, `is-over` while the screen or
 * Wails says so, and Wails' own mark kept while it is there, so a redraw of
 * the class does not take it away (Preact sets the whole class).
 */
export const dropClasses = (over: boolean, wails: boolean): string =>
  cx("ap-drop", (over || wails) && "is-over", wails && WAILS_DROP_ACTIVE);

/** Whether the attributes make a file drop target, so Wails' mark is worth watching. */
export const takesFiles = (files: Readonly<Record<string, string>> | undefined): boolean =>
  files !== undefined && Object.hasOwn(files, WAILS_DROP_TARGET);

/** The handlers to put on the element, only those given. */
export function dropHandlers(drop: DropHandlers | undefined): DropHandlers {
  if (!drop) return {};
  const out: DropHandlers = {};
  if (drop.onDragEnter) out.onDragEnter = drop.onDragEnter;
  if (drop.onDragOver) out.onDragOver = drop.onDragOver;
  if (drop.onDragLeave) out.onDragLeave = drop.onDragLeave;
  if (drop.onDrop) out.onDrop = drop.onDrop;
  return out;
}

/** What an element needs to be a drop target: its ref, whether it is over, its classes, attributes and handlers. */
export interface DropBinding<T extends HTMLElement> {
  ref: RefObject<T | null>;
  /** The screen's over or Wails' mark. */
  over: boolean;
  /** `ap-drop` and the over state; empty when it takes no drop. */
  classes: string;
  attributes: Readonly<Record<string, string>>;
  handlers: DropHandlers;
}

/** Makes an element a drop target as `drop` says; without `drop`, nothing. */
export function useDrop<T extends HTMLElement>(drop: DropProps | undefined): DropBinding<T> {
  const ref = useRef<T>(null);
  const wails = useFileDropOver(ref, takesFiles(drop?.files));
  const own = drop?.over ?? false;
  return {
    ref,
    over: own || wails,
    classes: drop ? dropClasses(own, wails) : "",
    attributes: drop?.files ?? {},
    handlers: dropHandlers(drop),
  };
}
