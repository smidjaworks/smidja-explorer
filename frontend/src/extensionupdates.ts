// An extension's versions (board 192): the update review of a package of
// an installed extension, the update waiting after Cancel (Review again,
// Forget), and Go back to the version kept. Go holds the package checked
// and swaps the versions; this shows the review and sends the owner's
// choice. extensions.changed brings the list up to date afterwards.

import { signal } from "@preact/signals";
import * as api from "./api";
import type { ExtensionReview } from "./api";
import { failure } from "./apiError";
import { profileOf, textIn, tick } from "./extensionstate";
import { language } from "./i18n";
import { say } from "./notice";

/** The update review open: the package's review, the new permissions ticked, whether Update runs. */
export interface UpdateDialog {
  kind: "update";
  review: ExtensionReview;
  ticked: string[];
  busy: boolean;
}

/** Go back's question: the extension, its version now and the one kept. */
export interface BackDialog {
  kind: "back";
  id: string;
  name: string;
  from: string;
  to: string;
}

export const versionDialog = signal<UpdateDialog | BackDialog | null>(null);

const refusal = failure();
/** Why the last change of a version was refused; null when none was. */
export const versionRefused = refusal.error;
export const dismissVersion = refusal.dismiss;

/** The new permissions the review ticks at first: those the profile offers ticked. */
export const updateTicks = (r: ExtensionReview): string[] =>
  r.newPermissions.filter((p) => ["always", "ticked"].includes(profileOf(p).offered));

/** The extension's name in the app's language. */
export const reviewName = (r: ExtensionReview): string => textIn(r.name, language.value, r.id);

/** Opens the update review of a package read. */
export function openUpdate(review: ExtensionReview): void {
  versionDialog.value = { kind: "update", review, ticked: updateTicks(review), busy: false };
}

/** Review on the page or in the row: the update waiting, read again from Go. */
export const reviewWaiting = (id: string): Promise<boolean> =>
  refusal.run(async () => openUpdate(await api.pendingExtensionUpdate(id)));

/** Ticks a new permission in the update review, or unticks it. */
export function tickUpdate(name: string, on: boolean): void {
  const d = versionDialog.value;
  if (d?.kind === "update") versionDialog.value = { ...d, ticked: tick(d.ticked, name, on) };
}

/** Update: installs the package held, and says so; a refusal is shown on the page. */
export async function confirmUpdate(): Promise<void> {
  const d = versionDialog.value;
  if (d?.kind !== "update" || d.busy) return;
  versionDialog.value = { ...d, busy: true };
  const done = await refusal.run(() => api.updateExtension(d.review.id, d.ticked));
  versionDialog.value = null;
  if (done)
    say({
      kind: "extensionVersion",
      id: d.review.id,
      name: reviewName(d.review),
      version: d.review.version,
      back: false,
    });
}

/** Cancel in the review: the update waits, its package kept until Forget. */
export function cancelUpdate(): void {
  versionDialog.value = null;
}

/** Forget: the update waiting is dropped. */
export const forgetUpdate = (id: string): Promise<boolean> => refusal.run(() => api.forgetExtensionUpdate(id));

/** Asks before going back to the version kept. */
export function startBack(id: string, name: string, from: string, to: string): void {
  versionDialog.value = { kind: "back", id, name, from, to };
}

/** Go back: the versions swapped, and said. */
export async function confirmBack(): Promise<void> {
  const d = versionDialog.value;
  if (d?.kind !== "back") return;
  versionDialog.value = null;
  const done = await refusal.run(() => api.goBackExtension(d.id));
  if (done) say({ kind: "extensionVersion", id: d.id, name: d.name, version: d.to, back: true });
}

export const closeVersionDialog = (): void => {
  versionDialog.value = null;
};
