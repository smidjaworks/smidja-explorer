// Browse › Sources' dialogs (board 206): Add a source in two steps (its
// address and key read, then the key's fingerprint to confirm before it is
// trusted), and Rename and Remove a source the owner added. Go checks the address and
// the key; a refusal stays in the dialog. An answer that comes after its
// dialog was closed changes no dialog opened since.

import * as api from "./api";
import type { ApiError } from "./api";
import { patchDialog } from "./dialogpatch";
import { dialogSignal, turns } from "./dialogsession";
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

/** Rename's question, of a source the owner added: the name it had and the one typed. */
export interface RenameSourceDialog {
  kind: "rename";
  id: string;
  was: string;
  name: string;
  error: ApiError | null;
  busy: boolean;
}

export type SourceDialog = AddSourceDialog | TrustSourceDialog | RemoveSourceDialog | RenameSourceDialog;
export const sourceDialog = dialogSignal<SourceDialog>();

/** The dialogs opened: an answer belongs to the one it was asked in. */
const sessions = turns();

/** Opens a dialog, another turn; null closes the one open. */
function open(d: SourceDialog | null): void {
  sessions.next();
  sourceDialog.value = d;
}

export function startAddSource(): void {
  open({ kind: "add", base: "", key: "", error: null, busy: false });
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
  const mine = sessions.mine();
  patchDialog(sourceDialog, "add", () => ({ busy: true }));
  try {
    const c = await api.checkMarketSource(d.base.trim(), d.key.trim());
    if (!mine()) return; // closed meanwhile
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
    if (mine()) patchDialog(sourceDialog, "add", () => ({ busy: false, error: api.toApiError(err) }));
  }
}

/** Adds the source, its key trusted by the fingerprint shown. */
export async function trustSource(): Promise<void> {
  const d = sourceDialog.value;
  if (d?.kind !== "trust" || d.busy) return;
  const mine = sessions.mine();
  patchDialog(sourceDialog, "trust", () => ({ busy: true }));
  try {
    await api.addMarketSource(d.name, d.base, d.key, d.fingerprint);
    if (mine()) open(null);
    await loadState();
  } catch (err) {
    if (mine()) patchDialog(sourceDialog, "trust", () => ({ busy: false, error: api.toApiError(err) }));
  }
}

export function startRemoveSource(id: string, name: string): void {
  open({ kind: "remove", id, name });
}

/** Removes the source; the extensions from it stay. */
export async function confirmRemoveSource(): Promise<void> {
  const d = sourceDialog.value;
  if (d?.kind !== "remove") return;
  open(null);
  await marketChange(() => api.removeMarketSource(d.id));
}

export function startRenameSource(id: string, name: string): void {
  open({ kind: "rename", id, was: name, name, error: null, busy: false });
}

export const typeSourceName = (name: string): void =>
  patchDialog(sourceDialog, "rename", () => ({ name, error: null }));

/** Names the source as typed; a refusal stays in the dialog. */
export async function confirmRenameSource(): Promise<void> {
  const d = sourceDialog.value;
  if (d?.kind !== "rename" || d.busy || d.name.trim() === "") return;
  const mine = sessions.mine();
  patchDialog(sourceDialog, "rename", () => ({ busy: true }));
  try {
    await api.renameMarketSource(d.id, d.name.trim());
    if (mine()) open(null);
    await loadState();
  } catch (err) {
    if (mine()) patchDialog(sourceDialog, "rename", () => ({ busy: false, error: api.toApiError(err) }));
  }
}

export const closeSourceDialog = (): void => open(null);
