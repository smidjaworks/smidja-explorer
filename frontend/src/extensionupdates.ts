// An extension's versions (board 192): the update review of a package of
// an installed extension, the update waiting after Cancel (Review again,
// Forget), and Go back to the version kept. Go holds the package checked
// and swaps the versions; this shows the review and sends the owner's
// choice. A refusal is shown over the tab as every change's
// (extensionlist.ts); extensions.changed brings the list up to date.

import * as api from "./api";
import type { ExtensionReview } from "./api";
import { patchDialog } from "./dialogpatch";
import { dialogSignal, unchanged } from "./dialogsession";
import { change, ownText, profile } from "./extensionlist";
import { offeredTicks, tick } from "./extensionstate";
import { say } from "./notice";

/** The source and item an update was downloaded from (board 210): Install and Cancel go to the market. */
export interface MarketOrigin {
  source: string;
  name: string;
}

/** The update review open: the package's review, the new permissions ticked, whether Update runs; `market` when it came from a source. */
export interface UpdateDialog {
  kind: "update";
  review: ExtensionReview;
  ticked: string[];
  busy: boolean;
  market: MarketOrigin | null;
}

/** Go back's question: the extension, its version now and the one kept. */
export interface BackDialog {
  kind: "back";
  id: string;
  name: string;
  from: string;
  to: string;
}

export const versionDialog = dialogSignal<UpdateDialog | BackDialog>();

/** The new permissions the review ticks at first: those the profile offers ticked, as Install's review ticks what is new. */
export const updateTicks = (r: ExtensionReview): string[] => offeredTicks(profile.value, r.newPermissions);

/** Opens the update review of a package read, from a file or a source. */
export function openUpdate(review: ExtensionReview, market: MarketOrigin | null = null): void {
  versionDialog.value = { kind: "update", review, ticked: updateTicks(review), busy: false, market };
}

/** Installs the update held: Go's Update for a file's, the market's Install for a source's. */
const installUpdate = (d: UpdateDialog): Promise<unknown> =>
  d.market === null
    ? api.updateExtension(d.review.id, d.ticked)
    : api.installMarketItem(d.market.source, d.market.name, d.ticked);

/** Review on the page or in the row: the update waiting, read again from Go; a dialog opened while it was read stays. */
export const reviewWaiting = (id: string): Promise<boolean> =>
  change(async () => {
    const same = unchanged();
    const review = await api.pendingExtensionUpdate(id);
    if (same()) openUpdate(review);
  });

/** Whether the update review open is of this package. */
const reviews = (r: ExtensionReview): boolean =>
  versionDialog.value?.kind === "update" && versionDialog.value.review === r;

/** Ticks a new permission in the update review, or unticks it. */
export const tickUpdate = (name: string, on: boolean): void =>
  patchDialog(versionDialog, "update", (d) => ({ ticked: tick(profile.value, d.ticked, name, on) }));

/** Update: installs the package held, and says so; a refusal is shown over the tab. */
export async function confirmUpdate(): Promise<void> {
  const d = versionDialog.value;
  if (d?.kind !== "update" || d.busy) return;
  versionDialog.value = { ...d, busy: true };
  const done = await change(() => installUpdate(d));
  if (reviews(d.review)) versionDialog.value = null; // another opened meanwhile stays
  if (done)
    say({
      kind: "extensionVersion",
      id: d.review.id,
      name: ownText(d.review.name, d.review.id),
      version: d.review.version,
      back: false,
    });
}

/** Cancel in the review: a file's update waits, its package kept until Forget; a source's download is dropped (board 209). */
export function cancelUpdate(): void {
  const d = versionDialog.value;
  versionDialog.value = null;
  if (d?.kind === "update" && d.market !== null) {
    const { source, name } = d.market;
    void change(() => api.cancelMarketItem(source, name));
  }
}

/** Forget: the update waiting is dropped. */
export const forgetUpdate = (id: string): Promise<boolean> => change(() => api.forgetExtensionUpdate(id));

/** Asks before going back to the version kept. */
export function startBack(id: string, name: string, from: string, to: string): void {
  versionDialog.value = { kind: "back", id, name, from, to };
}

/** Go back: the versions swapped, and said. */
export async function confirmBack(): Promise<void> {
  const d = versionDialog.value;
  if (d?.kind !== "back") return;
  versionDialog.value = null;
  const done = await change(() => api.goBackExtension(d.id));
  if (done) say({ kind: "extensionVersion", id: d.id, name: d.name, version: d.to, back: true });
}

export const closeVersionDialog = (): void => {
  versionDialog.value = null;
};
