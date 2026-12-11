// Browse › Sources' dialogs (board 206): Add a source in two steps (its
// address and key read, then the key's fingerprint to confirm before it is
// trusted) and Remove a source the owner added. Go checks the address and
// the key; a refusal stays in the dialog.

import { signal } from "@preact/signals";
import * as api from "./api";
import type { ApiError } from "./api";
import { patchDialog } from "./dialogpatch";
import { loadState, marketChange } from "./market";

/** Add's first step: the address and the key typed, why they were refused, whether the check runs. */
export interface AddSourceDialog {
  kind: "add";
  base: string;
  key: string;
  error: ApiError | null;
  busy: boolean;
}

/** Add's second step: the address as kept and the key's fingerprint, to compare with its publisher's. */
export interface TrustSourceDialog {
  kind: "trust";
  name: string;
  base: string;
  key: string;
  fingerprint: string;
  error: ApiError | null;
  busy: boolean;
}

/** Remove's question, of a source the owner added. */
export interface RemoveSourceDialog {
  kind: "remove";
  id: string;
  name: string;
}

export type SourceDialog = AddSourceDialog | TrustSourceDialog | RemoveSourceDialog;
export const sourceDialog = signal<SourceDialog | null>(null);

export function startAddSource(): void {
  sourceDialog.value = { kind: "add", base: "", key: "", error: null, busy: false };
}

export const typeSource = (over: Partial<Pick<AddSourceDialog, "base" | "key">>): void =>
  patchDialog(sourceDialog, "add", () => ({ ...over, error: null }));

/** The name a source is listed by: its address's host, or the address when it has none. */
export function hostOf(base: string): string {
  try {
    return new URL(base).host || base;
  } catch {
    return base;
  }
}

/** Reads the address and the key; the fingerprint follows, to confirm. */
export async function checkSource(): Promise<void> {
  const d = sourceDialog.value;
  if (d?.kind !== "add" || d.busy || d.base.trim() === "" || d.key.trim() === "") return;
  patchDialog(sourceDialog, "add", () => ({ busy: true }));
  try {
    const c = await api.checkMarketSource(d.base.trim(), d.key.trim());
    if (sourceDialog.value?.kind !== "add") return; // closed meanwhile
    sourceDialog.value = {
      kind: "trust",
      name: hostOf(c.base),
      base: c.base,
      key: d.key.trim(),
      fingerprint: c.fingerprint,
      error: null,
      busy: false,
    };
  } catch (err) {
    patchDialog(sourceDialog, "add", () => ({ busy: false, error: api.toApiError(err) }));
  }
}

/** Adds the source, its key trusted by the fingerprint shown. */
export async function trustSource(): Promise<void> {
  const d = sourceDialog.value;
  if (d?.kind !== "trust" || d.busy) return;
  patchDialog(sourceDialog, "trust", () => ({ busy: true }));
  try {
    await api.addMarketSource(d.name, d.base, d.key, d.fingerprint);
    sourceDialog.value = null;
    await loadState();
  } catch (err) {
    patchDialog(sourceDialog, "trust", () => ({ busy: false, error: api.toApiError(err) }));
  }
}

export function startRemoveSource(id: string, name: string): void {
  sourceDialog.value = { kind: "remove", id, name };
}

/** Removes the source; the extensions from it stay. */
export async function confirmRemoveSource(): Promise<void> {
  const d = sourceDialog.value;
  if (d?.kind !== "remove") return;
  sourceDialog.value = null;
  await marketChange(() => api.removeMarketSource(d.id));
}

export const closeSourceDialog = (): void => {
  sourceDialog.value = null;
};
