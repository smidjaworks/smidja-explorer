// Dragging the selection onto a folder inside the app (design board 23): a
// folder entry or a folder in the tree. It moves; Ctrl copies. Drops from
// Explorer go to Go by another way.

import { signal } from "@preact/signals";
import * as transfers from "./transfers";

/** Where the dragged items would go, for the label by the pointer. */
export interface Hint {
  x: number;
  y: number;
  op: "copy" | "move";
  count: number;
  dest: string;
}

/** A folder the items can be dropped on. */
export interface Target {
  id: number;
  name: string;
}

export const hint = signal<Hint | null>(null);

/** The type the items travel under, so other drags are not taken for them. */
export const TYPE = "application/x-reflib-items";

let carried: transfers.Items | null = null;

/** What a drag event reads: the keys held, where the pointer is, and the transfer data. */
export interface DragPress {
  ctrlKey: boolean;
  clientX: number;
  clientY: number;
  dataTransfer: DataTransfer | null;
  preventDefault: () => void;
}

/** A drag of these items starts. */
export function begin(event: DragPress, items: transfers.Items): void {
  if (items.files.length + items.dirs.length === 0) return;
  carried = items;
  event.dataTransfer?.setData(TYPE, String(items.files.length + items.dirs.length));
  if (event.dataTransfer) event.dataTransfer.effectAllowed = "copyMove";
}

/** Whether the items may go into a folder: not into one of them, nor where they are. */
const takes = (dest: Target): boolean =>
  carried !== null && !carried.dirs.includes(dest.id) && carried.from !== dest.id;

const opOf = (event: DragPress): "copy" | "move" => (event.ctrlKey ? "copy" : "move");

/** The pointer is over a folder: allow the drop there and say what it would do. */
export function over(event: DragPress, dest: Target): void {
  if (!carried || !takes(dest)) return;
  event.preventDefault();
  const op = opOf(event);
  if (event.dataTransfer) event.dataTransfer.dropEffect = op;
  const count = carried.files.length + carried.dirs.length;
  hint.value = { x: event.clientX, y: event.clientY, op, count, dest: dest.name };
}

/** The pointer left a folder. */
export function leave(): void {
  hint.value = null;
}

/** The items are dropped on a folder. */
export function drop(event: DragPress, dest: Target): void {
  const items = carried;
  if (!items || !takes(dest)) return;
  event.preventDefault();
  const op = opOf(event);
  end();
  void transfers.start(op, items, dest.id);
}

/** The drag ended, dropped or not. */
export function end(): void {
  carried = null;
  hint.value = null;
}
