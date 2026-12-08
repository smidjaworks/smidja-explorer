// Cut, copy and paste (design board 23), through the system's clipboard:
// Ctrl+C and Ctrl+X put the files and folders there as Explorer does, so
// Explorer pastes them, and Ctrl+V pastes what Explorer copied or cut. Cut
// entries are dimmed until they are pasted, Esc is pressed, or the
// clipboard holds something else. When the clipboard takes nothing, what
// was cut or copied is kept here and pastes inside the app only.

import { signal } from "@preact/signals";
import * as api from "./api";
import { live } from "./live";
import { say } from "./notice";
import * as transfers from "./transfers";

/** What was cut or copied in the app, from which folder, and whether it reached the system's clipboard. */
export interface Held extends transfers.Items {
  op: "cut" | "copy";
  system: boolean;
}

export const held = signal<Held | null>(null);

/** What files the system's clipboard holds, as last read: when the window comes to the front and after the app's own copy. */
export const onSystem = signal<api.ClipboardFiles>({ files: 0, cut: false, own: false });

const count = (items: transfers.Items): number => items.files.length + items.dirs.length;

/** Puts the items on the clipboard, and says so; kept in the app alone when the clipboard takes nothing. */
async function hold(op: Held["op"], items: transfers.Items): Promise<void> {
  const n = count(items);
  if (n === 0) return;
  const mine: Held = { op, ...items, system: false };
  held.value = mine;
  let system = true;
  try {
    await api.clipFiles(items.files, items.dirs, op === "cut");
  } catch {
    system = false;
  }
  if (held.value !== mine) return; // cut or copied again meanwhile
  held.value = { ...mine, system };
  if (system) onSystem.value = { files: n, cut: op === "cut", own: true };
  say({ kind: "filesClipped", count: n, cut: op === "cut", appOnly: !system });
}

/** Keeps the items, to be moved where they are pasted. */
export const cut = (items: transfers.Items): Promise<void> => hold("cut", items);

/** Keeps the items, to be copied where they are pasted. */
export const copy = (items: transfers.Items): Promise<void> => hold("copy", items);

/** Whether a paste has files to put: kept in the app, or on the system's clipboard. */
export const canPaste = (): boolean => held.value !== null || onSystem.value.files > 0;

/** Puts what was kept in the app alone into a folder. A cut is pasted once; a copy as often as wanted. */
function pasteKept(now: Held, dest: number): Promise<boolean> {
  if (now.op === "cut") held.value = null;
  return transfers.start(now.op === "cut" ? "move" : "copy", now, dest).then(() => true);
}

/** Puts the files on the clipboard into a folder: false when it holds none. */
export async function paste(dest: number): Promise<boolean> {
  const now = held.value;
  if (now !== null && !now.system) return pasteKept(now, dest);
  const from = now?.op === "cut" ? now.from : undefined;
  const pasted = await transfers.pasteFrom(dest, from);
  if (pasted && now?.op === "cut") held.value = null;
  if (pasted) void read();
  return pasted;
}

/** Esc: a cut is called off. True when there was one. */
export function dropCut(): boolean {
  if (held.value?.op !== "cut") return false;
  held.value = null;
  return true;
}

/** Reads what files the clipboard holds; what the app kept there goes when the clipboard holds something else. */
export async function read(): Promise<void> {
  let now: api.ClipboardFiles;
  try {
    now = await api.clipboardFiles();
  } catch {
    return;
  }
  onSystem.value = now;
  if (held.value?.system === true && !now.own) held.value = null;
}

/** Whether a file is cut, so it is dimmed. */
export const isCutFile = (id: number): boolean => held.value?.op === "cut" && held.value.files.includes(id);
/** Whether a folder is cut. */
export const isCutDir = (id: number): boolean => held.value?.op === "cut" && held.value.dirs.includes(id);

/** The clipboard is read at the start and whenever the window comes to the front: another program may have changed it. */
function listen(): void {
  void read();
  window.addEventListener("focus", () => void read());
}

live("clipboard", { listen });
