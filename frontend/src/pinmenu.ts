// The menu of a pin (design board 34, "The pin's menu"), the one of a pin
// whose folder or file is gone, and the icon picker the menu opens under
// the pin.

import { signal } from "@preact/signals";
import type * as api from "./api";
import * as pins from "./pins";
import type { Point } from "./popup";

export type PinCommand =
  "open" | "newTab" | "reveal" | "copyPath" | "icon" | "rename" | "up" | "down" | "unpin" | "lookAgain" | "pointAt";

/** An open menu or picker: where, and on which pin. */
export interface OnPin {
  at: Point;
  pin: api.Pin;
}

export const menu = signal<OnPin | null>(null);
/** The icon picker, opened from the menu under the pin. */
export const picker = signal<OnPin | null>(null);

export function open(pin: api.Pin, at: Point): void {
  menu.value = { at, pin };
}

export function close(): void {
  menu.value = null;
}

export function closePicker(): void {
  picker.value = null;
}

/** Whether a pin's target cannot be reached: its menu is the one for a pin whose folder is gone. */
export const isAway = (pin: api.Pin): boolean => pin.away !== "";

/** The commands of the menu on a pin, in the order of the board; "-" divides. */
export function commandsFor(pin: api.Pin): readonly (PinCommand | "-")[] {
  if (isAway(pin)) return ["lookAgain", "pointAt", "-", "icon", "rename", "-", "unpin"];
  return ["open", "newTab", "reveal", "copyPath", "-", "icon", "rename", "up", "down", "-", "unpin"];
}

/** Whether a command does nothing for this pin now: Move up on the first, Move down on the last. */
export function isIdle(pin: api.Pin, command: PinCommand): boolean {
  const at = pins.list.value.findIndex((p) => p.id === pin.id);
  if (command === "up") return at <= 0;
  if (command === "down") return at < 0 || at === pins.list.value.length - 1;
  return false;
}

const commands: Readonly<Record<PinCommand, (on: OnPin) => unknown>> = {
  open: ({ pin }) => pins.open(pin),
  newTab: ({ pin }) => pins.openInNewTab(pin),
  reveal: ({ pin }) => pins.reveal(pin),
  copyPath: ({ pin }) => pins.copyPath(pin),
  icon: (on) => (picker.value = on),
  rename: ({ pin }) => (pins.renaming.value = pin.id),
  up: ({ pin }) => pins.moveBy(pin, -1),
  down: ({ pin }) => pins.moveBy(pin, 1),
  unpin: ({ pin }) => pins.unpin(pin),
  lookAgain: ({ pin }) => pins.lookAgain(pin),
  pointAt: ({ pin }) => pins.pointAt(pin),
};

/** Runs a command on the pin of the menu and closes it. */
export function run(command: PinCommand): void {
  const on = menu.value;
  close();
  if (on) void commands[command](on);
}
