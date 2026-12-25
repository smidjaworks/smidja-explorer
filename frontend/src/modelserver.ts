// The model server's block in Settings › Models (board 84): who runs the
// server the description and text models run in, the app (llama-server)
// or the owner's own on this computer; its address and Check; each model
// in a role on it and its live state (server.changed); Stop, Start, and
// Start again after it ended twice; the owner's API key, kept by Go and
// never sent back. Go refuses an address not on this computer; the field
// says why.

import { signal } from "@preact/signals";
import * as api from "./api";
import { errorText } from "./i18n";
import * as problem from "./problem";

/** The block as Go last sent it; null until read. */
export const status = signal<api.ServerStatus | null>(null);

/** Who the owner chose to run it, before an address of their own is set; null to follow Go. */
export const chosen = signal<api.ServerKind | null>(null);

/** The address typed in the field. */
export const typed = signal("");

/** Why the address typed was refused; "" for none. */
export const refused = signal("");

/** The API key typed for the owner's server; cleared once kept. */
export const keyTyped = signal("");

/** Who runs the server as shown: the owner's choice, else Go's. */
export const kindShown = (): api.ServerKind => chosen.value ?? status.value?.kind ?? "app";

/** Takes the block Go sent, unless an older one; the owner's address in the field once it is set. */
function took(st: api.ServerStatus): void {
  if (status.value && st.rev < status.value.rev) return;
  status.value = st;
  if (st.kind === "own") typed.value = st.address;
}

/** How often the block is read while a server runs: its memory on the card changes without an event. */
const POLL_MS = 5000;

/** How many screens follow the block now, and how the one following stops (null while none does). */
let followers = 0;
let stopFollowing: (() => void) | null = null;

/** Hears server.changed and reads the memory while a server runs: once, however many screens follow. */
function startFollowing(): () => void {
  const off = api.onServerChanged(took);
  const timer = setInterval(() => {
    if (anyUp()) void load();
  }, POLL_MS);
  return () => {
    off();
    clearInterval(timer);
  };
}

/**
 * Follows the block while it is shown: each server.changed, and its memory while one runs. The status bar, the
 * Queue and Models may follow at once; they share one listener and one timer, each reading the block as it opens.
 * Returns the function that stops it.
 */
export function follow(): () => void {
  void load();
  followers += 1;
  stopFollowing ??= startFollowing();
  let stopped = false;
  return () => {
    if (stopped) return;
    stopped = true;
    followers -= 1;
    if (followers > 0) return;
    stopFollowing?.();
    stopFollowing = null;
  };
}

/** Whether one of the app's servers runs or starts. */
export const anyUp = (): boolean =>
  (status.value?.models ?? []).some((m) => m.state === "running" || m.state === "starting");

/** The model that speaks for the server where one line says how it is: one that failed, else one that is up, else the first; undefined with none. */
export const speaking = (st: api.ServerStatus): api.ServedModelState | undefined =>
  st.models.find((m) => m.state === "failed") ?? st.models.find((m) => m.state !== "stopped") ?? st.models[0];

/** The memory the app's servers hold on the card now, in MB; 0 when none runs or it is not known. */
export const memoryMB = (): number =>
  (status.value?.models ?? []).reduce((sum, m) => sum + (m.state === "running" && m.memoryMb > 0 ? m.memoryMb : 0), 0);

/** Reads the block; a failure leaves it as it was (the servers are not set up in a check without them). */
export async function load(): Promise<void> {
  try {
    took(await api.server());
  } catch {
    // the block shows its last state
  }
}

/** The refusals of an address, shown under the field; any other failure is the window's problem. */
const FIELD_REASONS: readonly string[] = [api.REASON_NOT_LOOPBACK, api.REASON_SERVER_ADDRESS];

/** Run by the app or Your own server: the app's at once; the owner's once its address is checked. */
export async function choose(kind: api.ServerKind): Promise<void> {
  refused.value = "";
  if (kind === "own") {
    chosen.value = "own";
    return;
  }
  if (status.value?.kind === "own") await problem.attempt(async () => took(await api.setServer("")));
  chosen.value = null;
}

/** Check: sets the address typed as the owner's server and asks it its models. */
export async function check(): Promise<void> {
  refused.value = "";
  try {
    took(await api.setServer(typed.value));
    took(await api.checkServer());
    chosen.value = null;
  } catch (err: unknown) {
    const e = api.toApiError(err);
    if (e.reason !== undefined && FIELD_REASONS.includes(e.reason)) refused.value = errorText(e);
    else problem.complain(err);
  }
}

/** Start again: a server that ended by itself twice may start, and the descriptions go on. */
export async function startAgain(): Promise<void> {
  if (await problem.attempt(() => api.startServerAgain())) await load();
}

/** Stop: the app's servers end now and start again with the next batch. */
export async function stop(): Promise<void> {
  await problem.attempt(async () => took(await api.stopServer()));
}

/** Start: the app's servers of the models in roles start now; server.changed says how it goes. */
export async function start(): Promise<void> {
  await problem.attempt(async () => took(await api.startServer()));
}

/** Open the log folder: llama-server's output is in the app's log. */
export async function openLog(): Promise<void> {
  await problem.attempt(() => api.showLog());
}

/** Keeps the key typed for the owner's server ("" forgets it) and clears the field. */
export async function saveKey(): Promise<void> {
  const key = keyTyped.value;
  if (await problem.attempt(async () => took(await api.setServerKey(key)))) keyTyped.value = "";
}
