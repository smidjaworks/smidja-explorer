// An extension dragged in from Explorer (board 189, 3): one
// .smidja-extension, or one extension's folder, held over the window marks
// the whole window as a drop target with the veil Add extension, on any
// tab; a folder under the pointer takes it as any file (its own drop wins).
// Let go, Go hands it back (extensions.dropped) and the Extensions tab
// opens at Installed with Add's review of it (board 190), the same as Add › From a
// file… and Review. One dropped while a dialog of the section is open
// waits behind it, as a second file does (board 190, 7).

import { effect, signal } from "@preact/signals";
import * as api from "./api";
import { addDropped, dialog } from "./extensiondialogs";
import { versionDialog } from "./extensionupdates";
import { live } from "./live";
import { openExtensions } from "./tabs";

/** The way Add takes what is dragged over the window now, when it is one extension; null otherwise. */
export const held = signal<api.ExtensionDropWay | null>(null);

/** Says what a drag from Explorer carries on entering (FileDrag.extension), and that it ended with "". */
export function hold(way: string): void {
  held.value = way === "file" || way === "folder" ? way : null;
}

/** The attributes that make the window take an extension held over it; Go reads data-drop-extension. None for any other drag. */
export const windowDrop = (): Readonly<Record<string, string>> =>
  held.value === null ? {} : { "data-file-drop-target": "", "data-drop-extension": "1" };

/** The extensions dropped and not yet reviewed, in the order they came. */
const waiting: api.ExtensionDrop[] = [];

/** Opens the first one waiting, when no dialog is in the way: the Extensions tab, Add's review. */
function next(): void {
  const d = waiting[0];
  if (d === undefined || dialog.value !== null || versionDialog.value !== null) return;
  waiting.shift();
  openExtensions("installed");
  addDropped(d.way, d.path);
}

/** One extension let go on the window: its review now, or after the dialog open. */
export function dropped(d: api.ExtensionDrop): void {
  waiting.push(d);
  openExtensions("installed");
  next();
}

let stop: (() => void) | null = null;

/** Listens to the extensions dropped, and opens the next one waiting once the dialogs close. */
export function listen(): void {
  stop?.();
  const drops = api.onExtensionDropped(dropped);
  const closed = effect(() => {
    if (dialog.value === null && versionDialog.value === null) next();
  });
  stop = () => {
    drops();
    closed();
  };
}

/** Stops listening and forgets the drops waiting; for the tests. */
export function reset(): void {
  stop?.();
  stop = null;
  waiting.length = 0;
  held.value = null;
}

// Kept up to date with Go (live.ts).
live("extensiondrop", { listen });
