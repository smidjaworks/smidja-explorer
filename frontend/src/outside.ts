// Search with an image from outside the library (ADR 0055, design board 72).
// Three ways in, one result: a drop on the search field or the button after
// it (the window's drop hands the paths to Go, which sends
// similar.outside), Ctrl+V with a picture on the clipboard when nothing is
// cut or copied in the app, and the popover's "Choose a file…". Each opens
// find similar's tab (board 25) with the image as its header; a file the
// library has alone is a plain Find similar on it. Go holds the image in
// memory until the tab is closed; nothing of it is stored unless the owner
// saves it, and then the tab is the saved file's Find similar.

import { signal } from "@preact/signals";
import type { Point } from "./ui";
import * as api from "./api";
import * as clip from "./clipboard";
import { cardOff } from "./findsimilar";
import { t } from "./i18n";
import { say } from "./notice";
import { savedAs } from "./similar";
import * as s from "./state";
import * as problem from "./problem";
import { openOutside, openSimilar } from "./tabs";
import { live } from "./live";

/** Why an image cannot be searched with now, a reason code; "" when it can. Until Go has said, there is no model. */
export const blocked = signal<string>(api.REASON_NO_EMBEDDER);

/** Why an image cannot be searched with, as the UI words it: no supported graphics card, as Find similar says it (board 71); no model; undefined when it can. */
export type OutsideBlock = "noCard" | "noModel";

/** Why an image cannot be searched with now; the card's reason first, since no model runs without one. */
export function block(): OutsideBlock | undefined {
  if (cardOff()) return "noCard";
  return blocked.value === "" ? undefined : "noModel";
}

/** Where the popover of the button after the search field is open, under the button; null while it is closed. */
export const popover = signal<Point | null>(null);

/** The reasons of a search with an outside image that the UI words. */
export const REASON_NO_PICTURE = "no_picture";
export const REASON_NOT_IMAGE = "not_image";
export const REASON_TOO_MANY = "too_many";
/** A BMP from outside the library: the worker reads one only through the stand-in the app makes of a library file (ADR 0056). */
export const REASON_NOT_SEARCHED = "not_searched";

/** Asks Go whether an image can be searched with now. */
export async function loadBlocked(): Promise<void> {
  try {
    blocked.value = await api.outsideReady();
  } catch {
    blocked.value = api.REASON_NO_EMBEDDER;
  }
}

let stops: (() => void)[] = [];

/** Listens to the drops on the search field and to the models, which make it possible or not. */
export function listen(): void {
  stops.forEach((stop) => stop());
  stops = [api.onOutsideDropped(dropped), api.onModelsChanged(() => void loadBlocked())];
  void loadBlocked();
}

/** An image held: its tab, or find similar on its files when the library has every one of them. */
export function take(img: api.OutsideImage): void {
  popover.value = null;
  const here = s.location.value?.dir;
  const from = { dir: here?.id ?? 0, dirName: here?.name ?? "" };
  if (img.outside === 0 && img.files.length > 0) {
    void api.forgetOutside(img.id).catch(() => undefined);
    openSimilar({ files: img.files, name: img.name, rows: [], ...from });
    return;
  }
  openOutside(img, from);
}

/** Says why nothing was taken; a reason the toast does not word is the window's problem. */
function refuse(reason: string, err?: unknown): void {
  if (reason === api.REASON_NO_EMBEDDER) say({ kind: "imageSearch", refusal: cardOff() ? "noCard" : "noModel" });
  else if (reason === REASON_NOT_IMAGE) say({ kind: "imageSearch", refusal: "notImage" });
  else if (reason === REASON_NOT_SEARCHED) say({ kind: "imageSearch", refusal: "notSearched" });
  else if (reason === REASON_TOO_MANY) say({ kind: "imageSearch", refusal: "tooMany" });
  else if (err !== undefined) problem.complain(err);
}

/** Files were dropped on the search field or its button. */
export function dropped(d: api.OutsideDrop): void {
  if (d.reason === "") take(d.image);
  else refuse(d.reason);
}

/** Whether Ctrl+V searches with a picture: nothing is cut or copied in the app (board 23 pastes that). */
export const pastesPicture = (): boolean => !clip.canPaste();

/** Ctrl+V: the picture on the clipboard opens its tab. False when the clipboard holds none, for the caller to say so. */
export async function paste(): Promise<boolean> {
  try {
    take(await api.pasteImage());
  } catch (err) {
    const reason = api.toApiError(err).reason ?? "";
    if (reason === REASON_NO_PICTURE) return false;
    refuse(reason, err);
  }
  return true;
}

/** "Choose a file…": the system's dialog, then the tab; nothing when cancelled. */
export async function choose(): Promise<void> {
  try {
    const img = await api.chooseImage(t("outside.choose.title"), t("outside.choose.filter"));
    if (img.id !== 0) take(img);
  } catch (err) {
    refuse(api.toApiError(err).reason ?? "", err);
  }
}

/** A file name's stamp of a moment, "2026-12-02 1402": digits only, the same in every language. */
export function stamp(ms: number): string {
  const d = new Date(ms);
  const two = (n: number): string => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())} ${two(d.getHours())}${two(d.getMinutes())}`;
}

/** "Save it to a folder…": the folder dialog, then a new file there; the toast says where, and the tab becomes the saved file's (board 72). A save that fails leaves the tab as it was. */
export async function save(img: api.OutsideImage): Promise<void> {
  await problem.attempt(async () => {
    const name = t("outside.save.name", { stamp: stamp(img.atMs) });
    const saved = await api.saveOutside(img.id, t("outside.save.title"), name);
    if (saved.path === "") return;
    say({ kind: "imageSaved", name: saved.name, folder: saved.folder, dir: saved.dir });
    await savedAs(img.id, { file: saved.file, name: saved.name });
  });
}

/** Shows the folder a saved image went to. */
export function showSaved(folder: string, dir: number): void {
  if (dir > 0) void s.openDir(dir);
  else void s.openPath(folder);
}

/** Stops listening; for the tests. */
export function reset(): void {
  stops.forEach((stop) => stop());
  stops = [];
  blocked.value = api.REASON_NO_EMBEDDER;
  popover.value = null;
}

// Kept up to date with Go (live.ts).
live("outside", { listen });
