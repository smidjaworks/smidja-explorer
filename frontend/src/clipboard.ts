// Cut, copy and paste inside the app (design board 23). The clipboard of
// the system is left alone: Ctrl+X, Ctrl+C and Ctrl+V work inside the app
// only. Cut entries are dimmed until they are pasted or Esc is pressed.

import { signal } from "@preact/signals";
import * as transfers from "./transfers";

/** What was cut or copied, and from which folder. */
export interface Held extends transfers.Items {
  op: "cut" | "copy";
}

export const held = signal<Held | null>(null);

/** Keeps the items, to be moved where they are pasted. */
export function cut(items: transfers.Items): void {
  if (items.files.length + items.dirs.length > 0) held.value = { op: "cut", ...items };
}

/** Keeps the items, to be copied where they are pasted. */
export function copy(items: transfers.Items): void {
  if (items.files.length + items.dirs.length > 0) held.value = { op: "copy", ...items };
}

/** Whether a paste has anything to put. */
export const canPaste = (): boolean => held.value !== null;

/** Puts what was cut or copied into a folder. A cut is pasted once; a copy as often as wanted. */
export function paste(dest: number): Promise<void> {
  const now = held.value;
  if (!now) return Promise.resolve();
  if (now.op === "cut") held.value = null;
  return transfers.start(now.op === "cut" ? "move" : "copy", now, dest);
}

/** Esc: a cut is called off. True when there was one. */
export function dropCut(): boolean {
  if (held.value?.op !== "cut") return false;
  held.value = null;
  return true;
}

/** Whether a file is cut, so it is dimmed. */
export const isCutFile = (id: number): boolean => held.value?.op === "cut" && held.value.files.includes(id);
/** Whether a folder is cut. */
export const isCutDir = (id: number): boolean => held.value?.op === "cut" && held.value.dirs.includes(id);
