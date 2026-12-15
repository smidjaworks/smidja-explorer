// The dialogs of Settings › Extensions: Add by a folder, a file or an
// address (boards 189, 194), its path typed or chosen with the system's
// dialog (Choose…, board 205) or dropped on the window (extensiondrop.ts),
// the review before an extension is switched on (board 190), and Remove
// (board 191, 9). A file of one installed opens its update review
// (extensionupdates.ts) in place of Add's; a new file below the least
// level to install gets its review with Install off (board 211), never
// added.

import * as api from "./api";
import type { Extension, ExtensionRun } from "./api";
import { patchDialog } from "./dialogpatch";
import { dialogOpen, dialogSignal, turns, unchanged, whenFree } from "./dialogsession";
import { byId, change, list, load, nameOf, profile } from "./extensionlist";
import { shown } from "./extensionpage";
import { reviewTicks, tick } from "./extensionstate";
import { openUpdate } from "./extensionupdates";
import { t } from "./i18n";
import { say } from "./notice";

/** The ways in of Add (board 189, 5). */
export type AddWay = "folder" | "file" | "address";
export const ADD_WAYS: readonly AddWay[] = ["file", "folder", "address"];

/** Add's dialog: the way, what is typed, why it was refused, whether it runs. */
export interface AddDialog {
  kind: "add";
  way: AddWay;
  value: string;
  error: api.ApiError | null;
  busy: boolean;
}

/**
 * The review (board 190): the extension as it is now (`now`: a changed
 * folder's manifest, not the one agreed before), what is ticked, Switch on
 * after; `fresh` for a new add, whose Cancel removes it; `run` the command
 * it starts and its runtime as checked just now (null for a tool not
 * started by the app). Agree agrees to exactly what is shown, named by
 * `agreeing`; Switch on after stays off while the runtime is not ready. `checks` are what its source
 * says was checked, when it was just downloaded from one (board 209); null
 * otherwise.
 */
export interface ReviewDialog {
  kind: "review";
  id: string;
  now: Extension;
  agreeing: string;
  run: ExtensionRun | null;
  ticked: string[];
  switchOn: boolean;
  fresh: boolean;
  checks: api.MarketCheck[] | null;
}

/** A new file below the least level to install (board 211): its review, read from the package, with Install off; nothing is added. */
export interface BelowDialog {
  kind: "below";
  review: api.ExtensionReview;
}

/** Remove's question (board 191, 9), with what it found ticked to go too or not. */
export interface RemoveDialog {
  kind: "remove";
  id: string;
  drop: boolean;
}

export type Dialog = AddDialog | ReviewDialog | RemoveDialog | BelowDialog;
export const dialog = dialogSignal<Dialog>();

/** Whether the runtime checked for the review is ready, or the app starts no tool: only then may it be switched on. */
export const runReady = (run: ExtensionRun | null): boolean => run === null || run.status === "ready";

/** The runtime and command of the extension reviewed; null for a tool not started by the app. */
const runOf = (e: Extension): ExtensionRun | null => (e.run.runtime === "" ? null : e.run);

/** The Add dialogs opened: an add on its way belongs to the one it was started in. */
const adds = turns();

/** Asks whether the Add dialog open now is still open: Cancel while an add runs takes it away, and another Add is another. */
function addOpen(): () => boolean {
  const mine = adds.mine();
  return () => dialog.value?.kind === "add" && mine();
}

/** Opens Add's dialog for one way in; the folder's field starts with the folder open in the browser. */
export function startAdd(way: AddWay, openFolder = ""): void {
  adds.next();
  dialog.value = { kind: "add", way, value: way === "folder" ? openFolder : "", error: null, busy: false };
}

export const typeAdd = (value: string): void => patchDialog(dialog, "add", () => ({ value, error: null }));

const ADDS: Readonly<Record<AddWay, (value: string) => Promise<Extension>>> = {
  folder: api.addExtensionFolder,
  file: api.addExtensionFile,
  address: api.addExtensionAddress,
};

/** A file of an extension installed already: its update review (board 192) in place of Add's; a new one below the least level, its review with Install off (board 211); false for a new one to add. */
async function updated(path: string, adding: () => boolean): Promise<boolean> {
  const review = await api.reviewExtensionFile(path);
  if (review.case === "new" && review.minLevel === "") return false;
  if (!adding()) return true;
  if (review.case === "new") {
    dialog.value = { kind: "below", review };
    return true;
  }
  dialog.value = null;
  openUpdate(review); // Go holds it as the update waiting either way
  return true;
}

/** Takes a fresh add back: its files go, and what an earlier install of it found stays, as the owner chose when removing that one. */
const takeBack = (id: string): Promise<boolean> => change(() => api.removeExtension(id, false));

/** One just added as it is now, for its review; one that cannot be read is taken back, with the refusal thrown. */
async function addedNow(e: Extension): Promise<api.ExtensionNow> {
  try {
    return await api.reviewExtensionNow(e.id);
  } catch (err) {
    await takeBack(e.id);
    throw err;
  }
}

/** The review of one just added, unless Add was cancelled meanwhile: then it is taken back, as Cancel of its review would. */
async function reviewAdded(e: Extension, adding: () => boolean): Promise<void> {
  await load();
  const now = await addedNow(e);
  if (!adding()) {
    await takeBack(e.id);
    return;
  }
  dialog.value = freshReview(now, null);
}

/** The review of one just added: nothing ticked beyond what the profile offers, Switch on after off. */
const freshReview = ({ extension, agreeing }: api.ExtensionNow, checks: api.MarketCheck[] | null): ReviewDialog => ({
  kind: "review",
  id: extension.id,
  now: extension,
  agreeing,
  run: runOf(extension),
  ticked: reviewTicks(profile.value, extension),
  switchOn: false,
  fresh: true,
  checks,
});

/** The review of one installed from a source (board 209), as a file's, with what the source says was checked: it came in off, and Cancel takes it back. It waits while another dialog is open. */
export async function reviewInstalled(e: Extension, checks: api.MarketCheck[]): Promise<void> {
  await load();
  const now = await addedNow(e);
  await whenFree();
  dialog.value = freshReview(now, checks);
}

/** Adds by the way chosen: the extension comes in off, and the review follows; a refusal stays in the dialog. */
export async function confirmAdd(): Promise<void> {
  const d = dialog.value;
  if (d?.kind !== "add" || d.busy || d.value.trim() === "") return;
  const path = d.value.trim();
  const adding = addOpen();
  patchDialog(dialog, "add", () => ({ busy: true }));
  try {
    if (d.way === "file" && (await updated(path, adding))) return;
    await reviewAdded(await ADDS[d.way](path), adding);
  } catch (err) {
    if (adding()) patchDialog(dialog, "add", () => ({ busy: false, error: api.toApiError(err) }));
  }
}

/** The system's dialog of Choose… for a way: a package filtered to .smidja-extension, or a folder (board 205). */
const CHOOSES: Readonly<Record<Exclude<AddWay, "address">, () => Promise<string>>> = {
  file: () => api.chooseExtensionFile(t("ext.add.file.choose.title"), t("ext.add.file.choose.filter")),
  folder: () => api.chooseExtensionFolder(t("ext.add.folder.choose.title")),
};

/** Choose… beside Add's field (board 205): the system's dialog; the path chosen fills the field and nothing else happens, cancelled leaves it. */
export async function chooseAdd(): Promise<void> {
  const d = dialog.value;
  if (d?.kind !== "add" || d.busy || d.way === "address") return;
  const adding = addOpen();
  try {
    const path = await CHOOSES[d.way]();
    if (path !== "" && adding()) typeAdd(path);
  } catch (err) {
    if (adding()) patchDialog(dialog, "add", () => ({ error: api.toApiError(err) }));
  }
}

/** Whether a drop may open Add now: no dialog open, or Add's not running. */
const free = (): boolean => {
  const d = dialog.value;
  return !dialogOpen() || (d?.kind === "add" && !d.busy);
};

/** One extension dropped on the window (board 189, 3): Add's dialog with its path, reviewed at once as Review would; false while another dialog is open, which stays. */
export function addDropped(way: Exclude<AddWay, "address">, path: string): boolean {
  if (!free()) return false;
  adds.next();
  dialog.value = { kind: "add", way, value: path, error: null, busy: false };
  void confirmAdd();
  return true;
}

/** The extension as it is now; null when it could not be read, its refusal shown in the section. */
async function nowOf(id: string): Promise<api.ExtensionNow | null> {
  const got: api.ExtensionNow[] = [];
  await change(async () => got.push(await api.reviewExtensionNow(id)));
  return got[0] ?? null;
}

/** Opens the review of an extension added, as it is now, unless a dialog was opened while it was read; one that cannot be read (its folder gone, its manifest refused) says why instead: Review on its page, when it changed, its command changed or it asks for more. */
export async function startReview(e: Extension): Promise<void> {
  const same = unchanged();
  const now = await nowOf(e.id);
  if (now === null || !same()) return; // another dialog was opened meanwhile: it stays
  const { extension, agreeing } = now;
  const run = runOf(extension);
  dialog.value = {
    kind: "review",
    id: e.id,
    now: extension,
    agreeing,
    run,
    ticked: reviewTicks(profile.value, extension),
    switchOn: extension.on && runReady(run),
    fresh: false,
    checks: null,
  };
}

/** Ticks a permission in the review, or unticks it. */
export const tickReview = (name: string, on: boolean): void =>
  patchDialog(dialog, "review", (d) => ({ ticked: tick(profile.value, d.ticked, name, on) }));

export const setSwitchOn = (switchOn: boolean): void =>
  patchDialog(dialog, "review", (d) => ({ switchOn: switchOn && runReady(d.run) }));

/** Install or Agree: grants what is ticked, agrees to the manifest and command, switches it on when asked and its runtime is ready, and says so. */
export async function confirmReview(): Promise<void> {
  const d = dialog.value;
  if (d?.kind !== "review") return;
  dialog.value = null;
  const on = d.switchOn && runReady(d.run);
  const done = await change(async () => {
    await api.agreeExtension(d.id, d.ticked, d.agreeing);
    if (on) await api.switchExtension(d.id, true);
  });
  const e = byId(d.id);
  if (done && d.fresh && e) say({ kind: "extensionAdded", id: d.id, name: nameOf(e), on });
}

/** Cancel in the review: a fresh add is taken back, its files with it; a later review changes nothing. */
export async function cancelReview(): Promise<void> {
  const d = dialog.value;
  dialog.value = null;
  if (d?.kind === "review" && d.fresh) await takeBack(d.id);
}

/** A review or Remove of an extension no longer in the list (removed elsewhere): it closes, and a fresh add is taken back. */
export async function dropLost(): Promise<void> {
  const d = dialog.value;
  if (d === null || d.kind === "add" || d.kind === "below" || list.value === null || byId(d.id)) return;
  dialog.value = null;
  if (d.kind === "review" && d.fresh) await takeBack(d.id);
}

/** Asks before removing; what it found stays unless ticked. */
export function startRemove(id: string): void {
  dialog.value = { kind: "remove", id, drop: false };
}

export const setDrop = (drop: boolean): void => patchDialog(dialog, "remove", () => ({ drop }));

/** Removes it, and goes back to the list. */
export async function confirmRemove(): Promise<void> {
  const d = dialog.value;
  if (d?.kind !== "remove") return;
  dialog.value = null;
  if (shown.value === d.id) shown.value = null;
  await change(() => api.removeExtension(d.id, d.drop));
}

export const closeDialog = (): void => {
  dialog.value = null;
};
