// The rows of the Models tab (board 9): which models each role lists, and
// how a model's state reads, as codes the view turns into words: the row's
// colour, its word beside the name, its button and the line under it. The
// names are the catalogue's; nothing here knows any one model (ADR 0047 §15).

import type { Model } from "./api";
import type { DownloadState } from "./ui";

/** The roles of phase 4, in the order the tab shows them. */
export const ROLES = ["embedder:image", "tagger:image", "tagger:image:photo"] as const;
export type Role = (typeof ROLES)[number];

/** The role of the tagger the comparison is about (board 47). */
export const TAGGER: Role = "tagger:image";

/** How a model's state reads. */
export type Look =
  | "unsupported"
  | "notInstalled"
  | "waiting"
  | "downloading"
  | "paused"
  | "diskFull"
  | "network"
  | "folder"
  | "checking"
  | "checkWorker"
  | "checkPack"
  | "checkCard"
  | "trying"
  | "ready"
  | "active"
  | "becomingActive"
  | "badFile"
  | "inTheWay"
  | "failedTest"
  | "notLoaded"
  | "loadFailed"
  | "packFile"
  | "ortVersion"
  | "failed";

/** The one button a row has beside pause and resume. */
export type RowAction = "download" | "cancel" | "activate" | "downloadAgain" | "tryAgain" | "changeFolder";

const PAUSED: Readonly<Record<string, Look>> = { disk_full: "diskFull", network: "network", folder: "folder" };

const FAILED: Readonly<Record<string, Look>> = {
  sha256: "badFile",
  file_in_the_way: "inTheWay",
  load: "loadFailed",
  pack_file: "packFile",
  ort_version: "ortVersion",
};

/** The part of a detail code before its first colon: "sha256" of "sha256:model.onnx". */
const codeOf = (detail: string): string => detail.split(":")[0] ?? "";

/** What a detail code names after its first colon: the file, the worker's code, the version. */
export function detailValue(detail: string): string {
  const at = detail.indexOf(":");
  return at < 0 ? "" : detail.slice(at + 1);
}

function checkingLook(m: Model): Look {
  if (m.kind === "runtime") return "trying";
  if (m.detail === "waiting_worker") return "checkWorker";
  if (m.detail === "waiting_runtime") return "checkPack";
  return codeOf(m.detail) === "waiting" ? "checkCard" : "checking";
}

function readyLook(m: Model, role: string | null): Look {
  if (role !== null && m.active.includes(role)) return "active";
  if (role !== null && m.pending.includes(role)) return "becomingActive";
  return "ready";
}

/** How a model reads in a role (null outside one); "queued" is a download waiting in Go's queue behind another. */
export function lookOf(m: Model, role: string | null): Look {
  if (!m.supported) return "unsupported";
  switch (m.state) {
    case "":
      return "notInstalled";
    case "queued":
      return "waiting";
    case "downloading":
      return "downloading";
    case "paused":
      return PAUSED[m.detail] ?? "paused";
    case "checking":
      return checkingLook(m);
    case "ready":
      return readyLook(m, role);
    case "failed_check":
      return "failedTest";
    case "disabled":
      return "notLoaded";
    default:
      return FAILED[codeOf(m.detail)] ?? "failed";
  }
}

const STATES: Readonly<Record<Look, DownloadState>> = {
  unsupported: "waiting",
  notInstalled: "waiting",
  waiting: "waiting",
  downloading: "downloading",
  paused: "paused",
  diskFull: "paused",
  network: "paused",
  folder: "paused",
  checking: "checking",
  checkWorker: "checking",
  checkPack: "checking",
  checkCard: "checking",
  trying: "checking",
  ready: "done",
  active: "done",
  becomingActive: "done",
  badFile: "failed",
  inTheWay: "failed",
  failedTest: "failed",
  notLoaded: "failed",
  loadFailed: "failed",
  packFile: "failed",
  ortVersion: "failed",
  failed: "failed",
};

/** The colour of the row's word and bar. */
export const stateOf = (look: Look): DownloadState => STATES[look];

const ACTIONS: Partial<Record<Look, RowAction>> = {
  notInstalled: "download",
  waiting: "cancel",
  diskFull: "changeFolder",
  badFile: "downloadAgain",
  inTheWay: "downloadAgain",
  failedTest: "downloadAgain",
  loadFailed: "downloadAgain",
  packFile: "downloadAgain",
  ortVersion: "downloadAgain",
  failed: "downloadAgain",
  notLoaded: "tryAgain",
};

/** The row's button: a ready model not in the role is made active; the pack has none. */
export function actionOf(look: Look, m: Model): RowAction | null {
  if (look === "ready") return m.kind === "model" ? "activate" : null;
  return ACTIONS[look] ?? null;
}

/** How far the bar is, from 0 to 100: the bytes while it downloads, full while it is checked. */
export function percentOf(m: Model): number {
  if (m.state === "checking") return 100;
  return m.total > 0 ? Math.min(100, Math.round((m.done / m.total) * 100)) : 0;
}

/** Whether the model is on this computer, in any state. */
export const installed = (m: Model): boolean => m.state !== "";

/** Whether Remove is offered: installed, not working, and in no role (the active model of a role stays). */
export function removable(m: Model): boolean {
  const busy = m.state === "downloading" || m.state === "checking";
  return installed(m) && !busy && m.active.length === 0 && m.pending.length === 0;
}

/** The models a role lists, in the catalogue's order. */
export const modelsIn = (list: readonly Model[], role: Role): Model[] =>
  list.filter((m) => m.kind === "model" && m.roles.includes(role));

/** The models of the catalogue, and how many of them are installed. */
export function countOf(list: readonly Model[]): { installed: number; total: number } {
  const all = list.filter((m) => m.kind === "model");
  return { installed: all.filter(installed).length, total: all.length };
}

/** The bytes the installed models and pack take: the catalogue's sizes. */
export const usedBytes = (list: readonly Model[]): number =>
  list.filter(installed).reduce((sum, m) => sum + m.sizeBytes, 0);

/** The model active in a role, if any. */
export const activeIn = (list: readonly Model[], role: string): Model | undefined =>
  list.find((m) => m.active.includes(role));

/** The model a role is switching to, if any. */
export const pendingIn = (list: readonly Model[], role: string): Model | undefined =>
  list.find((m) => m.pending.includes(role));
