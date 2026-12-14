// The menu of a pin (design board 34, "The pin's menu"), the one of a pin
// whose folder or file is gone, and the icon picker the menu opens under
// the pin.

import { isTop } from "./folderpath";
import { signal } from "@preact/signals";
import type * as api from "./api";
import { handle, type CommandId } from "./commands";
import * as pins from "./pins";
import { menuState } from "./menus";
import * as nsfw from "./nsfw";
import type { Point } from "./ui";
import { takeFocus } from "./ui/focus";

/** What the menu runs, and what a key does on a pin: the commands of a pin (commands.ts). */
export type PinCommand = CommandId<"pin">;

/** An open menu or picker: where, and on which pin. */
export interface OnPin {
  at: Point;
  pin: api.Pin;
}

/** What a pin's commands act on: the pin; where its menu is open, under which the icon picker opens; the row a key was pressed on, from which the focus steps. */
export interface PinTarget {
  pin: api.Pin;
  at?: Point;
  row?: EventTarget | null;
}

export const { menu, open, close } = menuState<{ pin: api.Pin }>();
/** The icon picker, opened from the menu under the pin. */
export const picker = signal<OnPin | null>(null);

export function closePicker(): void {
  picker.value = null;
}

/** Whether a pin's target cannot be reached: its menu is the one for a pin whose folder is gone. */
export const isAway = (pin: api.Pin): boolean => pin.away !== "";

/** The commands of the menu on a pin, in the order of the board; "-" divides. */
export function commandsFor(pin: api.Pin): readonly (PinCommand | "-")[] {
  if (isAway(pin)) return ["lookAgain", "pointAt", "-", "icon", "rename", "-", "unpin"];
  const marks = pin.kind === "dir" && pin.dir !== 0 ? (["nsfw", "-"] as const) : [];
  return ["open", "newTab", "reveal", "copyPath", "-", "icon", "rename", "up", "down", "-", ...marks, "unpin"];
}

/** Whether a pin can be marked NSFW: a folder that is there, not a drive. */
export const canMark = (pin: api.Pin): boolean =>
  pin.kind === "dir" && pin.dir !== 0 && !isAway(pin) && !isTop(pin.path);

/** A pinned folder as its NSFW mark is drawn and changed. */
export const markable = (pin: api.Pin): nsfw.Markable & { parent?: number } => ({
  id: pin.dir,
  name: pin.name,
  nsfw: pin.nsfw,
  nsfwBy: pin.nsfwBy,
  ...(canMark(pin) ? {} : { parent: 0 }),
});

/** Whether a command does nothing for this pin now: Move up on the first, Move down on the last. */
export function isIdle(pin: api.Pin, command: PinCommand): boolean {
  const at = pins.list.value.findIndex((p) => p.id === pin.id);
  if (command === "up") return at <= 0;
  if (command === "down") return at < 0 || at === pins.list.value.length - 1;
  return false;
}

/** Moves the focus to the row of the pin above or below the one a key was pressed on. */
function focusBeside(press: EventTarget | null | undefined, by: -1 | 1): void {
  if (!(press instanceof HTMLElement)) return;
  const all = Array.from(press.closest(".ap-reorder")?.querySelectorAll<HTMLElement>(".ap-reorder__press") ?? []);
  takeFocus(all[all.indexOf(press) + by]);
}

/** Opens the icon picker where the pin's menu was. */
function pickIcon({ pin, at }: PinTarget): void {
  if (at) picker.value = { at, pin };
}

handle("pin", {
  rename: ({ pin }) => void (pins.renaming.value = pin.id),
  unpin: ({ pin }) => void pins.unpin(pin),
  up: { run: ({ pin }) => void pins.moveBy(pin, -1), enabled: ({ pin }) => !isIdle(pin, "up") },
  down: { run: ({ pin }) => void pins.moveBy(pin, 1), enabled: ({ pin }) => !isIdle(pin, "down") },
  nsfw: {
    run: ({ pin }) => void nsfw.toggleDirs([markable(pin)]),
    enabled: ({ pin }) => canMark(pin) && nsfw.above(markable(pin)) === null,
  },
  previous: ({ row }) => focusBeside(row, -1),
  next: ({ row }) => focusBeside(row, 1),
  open: ({ pin }) => void pins.open(pin),
  newTab: ({ pin }) => void pins.openInNewTab(pin),
  reveal: ({ pin }) => void pins.reveal(pin),
  copyPath: ({ pin }) => void pins.copyPath(pin),
  icon: pickIcon,
  lookAgain: ({ pin }) => void pins.lookAgain(pin),
  pointAt: ({ pin }) => void pins.pointAt(pin),
});
