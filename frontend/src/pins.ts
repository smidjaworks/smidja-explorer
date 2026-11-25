// The pins of the sidebar (design board 34, ADR 0041): folders and files the
// owner keeps at hand, in their order, each with a name and an icon of their
// own. Go keeps them and says when they change (pins.changed); this module
// holds the list, works out what a key or a drop means, and runs the calls.

import { signal } from "@preact/signals";
import * as api from "./api";
import { t } from "./i18n";
import type { KeyPress } from "./keymap";
import { latest } from "./latest";
import { say } from "./notice";
import * as s from "./state";
import * as tabs from "./tabs";
import type { Items } from "./transfers";
import type { IconName, IconTint } from "./ui";
import * as viewer from "./viewer";

/** The icons a pin may take, as the design system offers them. */
export const pinIcons = [
  "folder",
  "star",
  "heart",
  "bookmark",
  "pin",
  "image",
  "images",
  "palette",
  "brush",
  "pencil",
  "user",
  "users",
  "camera",
  "film",
  "book",
  "flag",
  "tag",
  "box",
  "home",
  "download",
  "cloud",
  "sparkle",
  "eye",
  "layers",
] as const satisfies readonly IconName[];

export type PinIcon = (typeof pinIcons)[number];

/** The colours of a pin's icon: the text colour, slate and clay. */
export const pinTints = ["ink", "cool", "warm"] as const satisfies readonly IconTint[];

/** A folder or a file that can be pinned, by its row. */
export interface Target {
  kind: "dir" | "file";
  id: number;
}

/** What Ctrl+D does: pin the targets without a pin, or, when every one has one, unpin them all. */
export type Toggle = { op: "pin"; targets: readonly Target[] } | { op: "unpin"; pins: readonly number[] };

// ---- what is shown ----

/** The pins, in the owner's order. */
export const list = signal<readonly api.Pin[]>([]);
/** A pin was ever made: until then the section shows where pins go. */
export const used = signal(false);
/** The pin whose name is a field (F2, or Rename the pin); null while none. */
export const renaming = signal<number | null>(null);
/** Where the drop line is while something is dragged over the pins: before the pin at that position. */
export const dropLine = signal<number | null>(null);
/** The pin dragged within the section, which a drop moves; null for anything else. */
export const dragged = signal<number | null>(null);

// ---- pure ----

/** What a key does on a pin that has the focus. */
export type PinKey = "rename" | "up" | "down" | "unpin" | "previous" | "next";

/** The icon a pin may take of this name, or undefined. */
export const pinIconOf = (name: string): PinIcon | undefined => pinIcons.find((icon) => icon === name);

/** The icon a pin is drawn with: its own, or the one a new pin takes. */
export function iconOf(pin: api.Pin): PinIcon {
  return pinIconOf(pin.icon) ?? (pin.kind === "file" ? "image" : "folder");
}

/** The colour of a pin's icon; ink for one the sidebar does not offer. */
export function tintOf(pin: api.Pin): IconTint {
  return pinTints.find((tint) => tint === pin.tint) ?? "ink";
}

/** The name a pin shows: its own, or its folder's or file's. */
export const labelOf = (pin: api.Pin): string => pin.label || pin.name;

/** The pin of a folder or file, if it has one. */
export function pinFor(pins: readonly api.Pin[], target: Target): api.Pin | undefined {
  return pins.find((p) => p.kind === target.kind && (target.kind === "dir" ? p.dir : p.file) === target.id);
}

/** What Ctrl+D does to some targets; with none, nothing is pinned. */
export function toggle(pins: readonly api.Pin[], targets: readonly Target[]): Toggle {
  const found = targets.map((target) => pinFor(pins, target));
  const had = found.filter((p): p is api.Pin => p !== undefined);
  if (targets.length > 0 && had.length === targets.length) return { op: "unpin", pins: had.map((p) => p.id) };
  return { op: "pin", targets: targets.filter((_, i) => found[i] === undefined) };
}

/** Whether a pin is of the open folder: the toolbar's button is filled and its row current. */
export function isHere(pin: api.Pin, here: api.Location | null): boolean {
  if (pin.kind !== "dir" || !here) return false;
  return pin.dir !== 0 ? pin.dir === here.dir.id : pin.path.toLowerCase() === here.dir.path.toLowerCase();
}

const pinKeys: Readonly<Record<string, PinKey>> = {
  F2: "rename",
  Delete: "unpin",
  "ctrl+d": "unpin",
  "ctrl+shift+ArrowUp": "up",
  "ctrl+shift+ArrowDown": "down",
  ArrowUp: "previous",
  ArrowDown: "next",
};

/** What a key press does on a pin that has the focus (board 34), or undefined for one it does not take. */
export function pinKeyFor({ key, ctrlKey, altKey, shiftKey }: KeyPress): PinKey | undefined {
  if (altKey || (shiftKey && !ctrlKey)) return undefined;
  const name = `${ctrlKey ? "ctrl+" : ""}${shiftKey ? "shift+" : ""}${key.length === 1 ? key.toLowerCase() : key}`;
  return Object.hasOwn(pinKeys, name) ? pinKeys[name] : undefined;
}

/** The position a drop on a row of a pin goes to: before it in its upper half, after it in its lower half. */
export function dropAt(index: number, top: number, height: number, y: number): number {
  return y < top + height / 2 ? index : index + 1;
}

/** The position a pin at `from` takes when it is dropped on the line before position `line`. */
export const movedTo = (from: number, line: number): number => (line > from ? line - 1 : line);

/** The last part of a path, or the path of a drive. */
export function baseName(path: string): string {
  const trimmed = path.replace(/\\+$/, "");
  const cut = trimmed.lastIndexOf("\\");
  return cut < 0 ? path : trimmed.slice(cut + 1);
}

/** The targets among items dragged in the app: their folders, then their files. */
export const targetsOf = (items: Items): Target[] => [
  ...items.dirs.map((id): Target => ({ kind: "dir", id })),
  ...items.files.map((id): Target => ({ kind: "file", id })),
];

// ---- reading ----

const reads = latest();

/** Reads the pins; only the newest answer is taken. */
export function load(): Promise<void> {
  return reads.read(
    api.pins,
    (got) => {
      list.value = got.pins ?? [];
      used.value = got.used;
    },
    s.complain,
  );
}

let listening = false;

/** Reads the pins, and again whenever they change. */
export function start(): void {
  void load();
  if (listening) return;
  listening = true;
  api.onPinsChanged(() => void load());
}

/** Runs a call that changes the pins, then reads them; a refusal shows as the window's problem. */
async function change(call: () => Promise<unknown>): Promise<void> {
  try {
    await call();
  } catch (err) {
    s.complain(err);
  }
  await load();
}

// ---- pinning ----

/** Pins folders and files from position `at` on, in their order; the end by default. */
export function pinAll(targets: readonly Target[], at: number = list.value.length): Promise<void> {
  return change(async () => {
    for (const [i, target] of targets.entries()) {
      await (target.kind === "dir" ? api.pinDir(target.id, at + i) : api.pinFile(target.id, at + i));
    }
  });
}

/** Ctrl+D, the toolbar's pin button or the menu: pins the targets, or unpins them when all have pins. */
export function togglePinned(targets: readonly Target[]): Promise<void> {
  const next = toggle(list.value, targets);
  if (next.op === "pin") return pinAll(next.targets);
  return change(async () => {
    for (const id of next.pins) await api.unpin(id);
  });
}

export const unpin = (pin: api.Pin): Promise<void> => change(() => api.unpin(pin.id));

// ---- changing a pin ----

/** Enter, or leaving the field: the pin being renamed gets its own name; empty gives it its folder's or file's again. Nothing once the field was closed. */
export function finishRename(pin: api.Pin, label: string): Promise<void> {
  if (renaming.value !== pin.id) return Promise.resolve();
  renaming.value = null;
  return label.trim() === labelOf(pin) ? Promise.resolve() : change(() => api.renamePin(pin.id, label));
}

/** Escape in the field: the pin keeps its name. */
export function cancelRename(): void {
  renaming.value = null;
}

/** Changes the icon and its tint; the row shows the choice at once. */
export function setIcon(pin: api.Pin, icon: PinIcon, tint: IconTint): Promise<void> {
  list.value = list.value.map((p) => (p.id === pin.id ? { ...p, icon, tint } : p));
  return change(() => api.setPinIcon(pin.id, icon, tint));
}

/** Move up (-1) or Move down (1); the ends stop it. */
export function moveBy(pin: api.Pin, by: -1 | 1): Promise<void> {
  const at = list.value.findIndex((p) => p.id === pin.id);
  const to = at + by;
  if (at < 0 || to < 0 || to >= list.value.length) return Promise.resolve();
  return change(() => api.movePin(pin.id, to));
}

/** A drop on the section: a pin dragged within it is moved to the line, anything else pinned there. */
export function dropOn(line: number, items: Items | null): Promise<void> {
  const moving = dragged.value;
  endDrag();
  if (moving !== null) {
    const from = list.value.findIndex((p) => p.id === moving);
    return from < 0 ? Promise.resolve() : change(() => api.movePin(moving, movedTo(from, line)));
  }
  return items ? pinAll(targetsOf(items), line) : Promise.resolve();
}

/** The drag over the section ended, dropped or not. */
export function endDrag(): void {
  dragged.value = null;
  dropLine.value = null;
}

/** Look again: the target is linked again once it is back, and the pins are read again. */
export const lookAgain = (pin: api.Pin): Promise<void> => change(() => api.lookAgainPin(pin.id));

/** "Point it at another folder": the owner picks a folder, which the pin then opens. */
export async function pointAt(pin: api.Pin): Promise<void> {
  let path = "";
  try {
    path = await api.pickFolder(t("pins.pointAt.title"));
  } catch (err) {
    s.complain(err);
  }
  if (path) await change(() => api.pointPinAt(pin.id, path));
}

// ---- opening ----

/**
 * A folder pin opens the folder; a file pin opens the file in the viewer, among the files of its folder.
 * The pins are read again after, so a target found gone shows "Not found".
 */
export async function open(pin: api.Pin): Promise<void> {
  try {
    if (pin.kind === "dir") {
      await s.openPath(pin.path);
      return;
    }
    await s.openPath(s.parentPath(pin.path));
    showFile(pin);
  } finally {
    void load();
  }
}

/** Middle click or the menu: the pin opens in a new tab. */
export async function openInNewTab(pin: api.Pin): Promise<void> {
  if (pin.kind === "dir") {
    await tabs.openFolder(pin.path, labelOf(pin));
    return;
  }
  const folder = s.parentPath(pin.path);
  await tabs.openFolder(folder, baseName(folder));
  showFile(pin);
}

/** The pinned file in the viewer, when the open folder lists it. */
function showFile(pin: api.Pin): void {
  if (pin.file !== 0 && s.ids.value.includes(pin.file)) viewer.open(pin.file);
}

/** Alt+1 to Alt+9: opens the pin at that number, if there is one. */
export function openNumbered(n: number): void {
  const pin = list.value[n - 1];
  if (pin) void open(pin);
}

export function reveal(pin: api.Pin): void {
  if (pin.kind === "dir" && pin.dir !== 0) void s.revealDir(pin.dir);
  else if (pin.file !== 0) void s.revealFile(pin.file);
}

export async function copyPath(pin: api.Pin): Promise<void> {
  const files = pin.kind === "file" && pin.file !== 0 ? [pin.file] : [];
  const dirs = pin.kind === "dir" && pin.dir !== 0 ? [pin.dir] : [];
  if (files.length + dirs.length > 0 && (await s.copyPaths(files, dirs))) say({ kind: "copied", count: 1 });
}
