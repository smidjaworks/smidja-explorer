// The rows of Settings › Models (boards 9 and 87): the sections by purpose and
// the roles in each, which models each role lists, and how a model's state
// reads, as codes the view turns into words: the row's colour, its word
// beside the name, its button and the line under it, and each section's
// status. The names are the catalogue's; nothing here knows any one model
// (ADR 0047 §15).

import type { Model } from "./api";
import type { DownloadState } from "./ui";

/** The roles the tab lists: phase 4's in the worker, phase 5's text and description models in the model server (board 84), and the face models' (board 146). */
export const ROLES = [
  "embedder:image",
  "embedder:text",
  "tagger:image",
  "tagger:image:photo",
  "captioner:image",
  "detector:face",
  "recogniser:face",
] as const;
export type Role = (typeof ROLES)[number];

/** A purpose the tab groups roles by (board 87): its roles, in two columns. */
export interface Section {
  id: "finding" | "tagging" | "describing" | "meaning" | "faces";
  roles: readonly Role[];
}

/**
 * The sections in the owner's order (boards 87 and 99): Describing
 * pictures with the description model and the model server, drawn even
 * while the catalogue offers no description model, so the tab says so;
 * then Search by meaning, the text model, a kind of model of its own that
 * reads what the description model writes (owner, 2026-12-03); then Faces,
 * the models that find and recognise faces (board 146, ADR 0065 §2).
 */
export const SECTIONS: readonly Section[] = [
  { id: "finding", roles: ["embedder:image"] },
  { id: "tagging", roles: ["tagger:image", "tagger:image:photo"] },
  { id: "describing", roles: ["captioner:image"] },
  { id: "meaning", roles: ["embedder:text"] },
  { id: "faces", roles: ["detector:face", "recogniser:face"] },
];

/** The section drawn with no model to offer: it says none is offered yet. */
const ALWAYS: Section["id"] = "describing";

/** The role of the tagger the comparison is about (board 47). */
export const TAGGER: Role = "tagger:image";

/** How a model's state reads. */
export type Look =
  | "unsupported"
  | "notOffered"
  | "notInstalled"
  | "filesInPlace"
  | "someInPlace"
  | "blocked"
  | "waiting"
  | "takingInPlace"
  | "downloading"
  | "paused"
  | "diskFull"
  | "needsFiles"
  | "network"
  | "folder"
  | "checking"
  | "checkWorker"
  | "checkPack"
  | "checkCard"
  | "checkServer"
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
export type RowAction =
  "download" | "accept" | "showFiles" | "cancel" | "activate" | "downloadAgain" | "tryAgain" | "changeFolder";

/** The detail of a download that takes files all in place: nothing is fetched. */
const IN_PLACE = "in_place";

/** A model that ran on the owner's own server with none of its files here waits for them once that server is unset (board 175). */
const PAUSED: Readonly<Record<string, Look>> = {
  disk_full: "diskFull",
  network: "network",
  folder: "folder",
  needs_files: "needsFiles",
};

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
  if (m.detail === "waiting_server") return "checkServer";
  return codeOf(m.detail) === "waiting" ? "checkCard" : "checking";
}

function readyLook(m: Model, role: string | null): Look {
  if (role !== null && m.active.includes(role)) return "active";
  if (role !== null && m.pending.includes(role)) return "becomingActive";
  return "ready";
}

/** A model not installed: its files got by hand, found by size (board 87), or nothing yet. */
function notInstalledLook(m: Model): Look {
  if (m.inTheWay !== "") return "blocked";
  if (m.inPlace === "all") return "filesInPlace";
  return m.inPlace === "some" ? "someInPlace" : "notInstalled";
}

/** How a model reads in a role (null outside one); "queued" is a download waiting in Go's queue behind another. */
export function lookOf(m: Model, role: string | null): Look {
  if (!m.supported) return m.served ? "notOffered" : "unsupported";
  switch (m.state) {
    case "":
      return notInstalledLook(m);
    case "queued":
      return "waiting";
    case "downloading":
      return m.detail === IN_PLACE ? "takingInPlace" : "downloading";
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
  notOffered: "waiting",
  notInstalled: "waiting",
  filesInPlace: "waiting",
  someInPlace: "waiting",
  blocked: "failed",
  waiting: "waiting",
  downloading: "downloading",
  takingInPlace: "checking",
  paused: "paused",
  diskFull: "paused",
  needsFiles: "paused",
  network: "paused",
  folder: "paused",
  checking: "checking",
  checkWorker: "checking",
  checkPack: "checking",
  checkCard: "checking",
  checkServer: "checking",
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
  filesInPlace: "accept",
  someInPlace: "download",
  blocked: "showFiles",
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

/** Whether the row's button is the primary one: Accept on files in place, or the download of a role's recommended model while the role has none (board 87). */
export function primaryOf(action: RowAction | null, m: Model, role: string | null, list: readonly Model[]): boolean {
  if (action === "accept") return true;
  if (action !== "download" || !m.default) return false;
  return role === null || activeIn(list, role) === undefined;
}

/** How far the bar is, from 0 to 100: the bytes while it downloads, full while it is checked. */
export function percentOf(m: Model): number {
  if (m.state === "checking" || m.detail === IN_PLACE) return 100;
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

/** The role of the description model, and of the text model that embeds what it writes (ADR 0059 §4). */
export const CAPTIONER: Role = "captioner:image";
export const TEXT: Role = "embedder:text";

/**
 * The text model to offer when descriptions are written but none embeds
 * them (boards 96 and 99): a description model active, no text model
 * active or becoming active, and one offered; the recommended one first.
 * Null otherwise.
 */
export function textModelMissing(list: readonly Model[]): Model | null {
  if (activeIn(list, CAPTIONER) === undefined) return null;
  if (activeIn(list, TEXT) !== undefined || pendingIn(list, TEXT) !== undefined) return null;
  const offered = modelsIn(list, TEXT).filter((m) => m.supported);
  return offered.find((m) => m.default) ?? offered[0] ?? null;
}

/** A role's models as Settings › Models shows them (board 99): the active one and any under way first; the rest folded. */
export interface RoleRows {
  shown: Model[];
  others: Model[];
}

/** A model under way in a role: switching to it, or its download queued, running, paused or checked. */
const underWay = (m: Model, role: Role): boolean =>
  m.pending.includes(role) || BUSY.includes(m.state) || m.state === "paused";

/** A role's rows: the active model and those under way first and open, the rest under "Other choices"; with no active model every choice shows (rules 5 and 6). */
export function roleRows(list: readonly Model[], role: Role): RoleRows {
  const all = modelsIn(list, role);
  if (!all.some((m) => m.active.includes(role))) return { shown: all, others: [] };
  const first = (m: Model): boolean => m.active.includes(role) || underWay(m, role);
  return { shown: all.filter(first), others: all.filter((m) => !first(m)) };
}

/** The models of a section's roles in the catalogue, each once. */
const sectionModels = (list: readonly Model[], s: Section): Model[] =>
  list.filter((m) => m.kind === "model" && s.roles.some((r) => m.roles.includes(r)));

/** The sections that have models to offer, in order, and Describing pictures always. */
export const sectionsOf = (list: readonly Model[]): Section[] =>
  SECTIONS.filter((s) => s.id === ALWAYS || sectionModels(list, s).length > 0);

/** The roles of a section that list a model, and the description model's always (it says none is offered). */
export const rolesShown = (list: readonly Model[], s: Section): Role[] =>
  s.roles.filter((r) => s.id === ALWAYS || modelsIn(list, r).length > 0);

/** A section's status at its heading (board 87): a role whose active model fails, on, downloading, or off. */
export type SectionLook =
  | { kind: "failed"; name: string; test: boolean }
  | { kind: "on"; names: readonly string[]; downloading: string }
  | { kind: "downloading"; name: string }
  | { kind: "off" };

/** A download under way; a paused one is said only while nothing of the section is active. */
const BUSY: readonly string[] = ["queued", "downloading", "checking"];

/** An active model that does not work: it failed its test or could not be loaded. */
const broken = (m: Model): boolean => m.state === "failed_check" || m.state === "disabled" || m.state === "failed";

/** A model as a section's status names it: its short name (board 60), else its name. */
const shortOf = (m: Model): string => m.shortName || m.name;

/** How a section stands: what its roles' models do now, by their short names. */
export function sectionLook(list: readonly Model[], s: Section): SectionLook {
  const models = sectionModels(list, s);
  const active = models.filter((m) => s.roles.some((r) => m.active.includes(r)));
  const failing = active.find(broken);
  if (failing) return { kind: "failed", name: shortOf(failing), test: failing.state === "failed_check" };
  const busy = models.find((m) => BUSY.includes(m.state));
  if (active.length > 0) return { kind: "on", names: active.map(shortOf), downloading: busy ? shortOf(busy) : "" };
  const waiting = busy ?? models.find((m) => m.state === "paused");
  return waiting ? { kind: "downloading", name: shortOf(waiting) } : { kind: "off" };
}
