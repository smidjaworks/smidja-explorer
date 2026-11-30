// What a model's row says (board 9): its word, its sizes, its progress and
// the line under it, from the codes of modelrows.ts. Every sentence is in
// the catalogue; sizes and counts go through the format module.

import type { Model } from "../api";
import { bytesPerSecond, secondsLeft, type Sample } from "../downloadrate";
import { formatSize, t, textFor } from "../i18n";
import { detailValue, type Look, type RowAction } from "../modelrows";

const STATUS = {
  unsupported: "models.status.unsupported",
  notInstalled: "models.status.notInstalled",
  waiting: "models.status.waiting",
  downloading: "models.status.downloading",
  paused: "models.status.paused",
  diskFull: "models.status.diskFull",
  network: "models.status.network",
  folder: "models.status.folder",
  checking: "models.status.checking",
  checkWorker: "models.status.checking",
  checkPack: "models.status.checking",
  checkCard: "models.status.checking",
  trying: "models.status.checking",
  ready: "models.status.ready",
  active: "models.status.active",
  becomingActive: "models.status.becomingActive",
  badFile: "models.status.failedCheck",
  inTheWay: "models.status.failedCheck",
  failedTest: "models.status.failedTest",
  notLoaded: "models.status.notLoaded",
  loadFailed: "models.status.notLoaded",
  packFile: "models.status.notStarted",
  ortVersion: "models.status.notStarted",
  failed: "models.status.failed",
} as const satisfies Record<Look, string>;

/** The word beside the name. */
export const statusText = (look: Look): string => t(STATUS[look]);

const ACTIONS = {
  download: "models.action.download",
  cancel: "models.action.cancel",
  activate: "models.action.activate",
  downloadAgain: "models.action.downloadAgain",
  tryAgain: "models.action.tryAgain",
  changeFolder: "models.action.changeFolder",
} as const satisfies Record<RowAction, string>;

/** The label of the row's button. */
export const actionText = (action: RowAction): string => t(ACTIONS[action]);

/** The sizes: on disk, and the card's memory when the catalogue estimates it. */
export function sizeText(m: Model): string {
  const size = formatSize(m.sizeBytes);
  if (m.vramMb <= 0) return size;
  return t("models.size.vram", { size, memory: formatSize(m.vramMb * 1024 * 1024) });
}

/** A time left, in seconds, minutes, or hours and minutes. */
export function leftText(seconds: number): string {
  if (seconds < 60) return t("models.left.seconds", { count: seconds });
  const minutes = Math.round(seconds / 60);
  if (minutes < 60) return t("models.left.minutes", { count: minutes });
  return t("models.left.hours", { hours: Math.floor(minutes / 60), minutes: minutes % 60 });
}

/** How far it downloaded, with the speed and the time left once known (Q5). */
function downloadingText(m: Model, samples: readonly Sample[]): string {
  const done = formatSize(m.done);
  const total = formatSize(m.total);
  const speed = bytesPerSecond(samples);
  const left = secondsLeft(samples, m.total);
  if (speed === null || left === null) return t("models.progress.bytes", { done, total });
  return t("models.progress.speed", { done, total, speed: formatSize(speed), left: leftText(left) });
}

const KEPT = {
  paused: "models.progress.paused",
  diskFull: "models.progress.diskFull",
  network: "models.progress.network",
  folder: "models.progress.folder",
} as const;

const CHECKING = {
  checking: "models.progress.checking",
  checkWorker: "models.progress.checkWorker",
  checkPack: "models.progress.checkPack",
  checkCard: "models.progress.checkCard",
  trying: "models.progress.trying",
} as const;

const isKept = (look: Look): look is keyof typeof KEPT => look in KEPT;
const isChecking = (look: Look): look is keyof typeof CHECKING => look in CHECKING;

/** The line under the bar, or undefined when there is no bar. */
export function progressText(look: Look, m: Model, samples: readonly Sample[]): string | undefined {
  if (look === "downloading") return downloadingText(m, samples);
  if (isKept(look)) return t(KEPT[look], { done: formatSize(m.done), total: formatSize(m.total) });
  if (isChecking(look)) return t(CHECKING[look]);
  return undefined;
}

/** The line under a row: what failed, what it waits for, or nothing. `before` names the download it waits for. */
export function bodyText(look: Look, m: Model, before: string): string | undefined {
  const value = detailValue(m.detail);
  switch (look) {
    case "unsupported":
      return t("models.body.unsupported");
    case "waiting":
      return before ? t("models.body.waiting", { name: before }) : t("models.body.waitingPack");
    case "badFile":
      return t("models.body.badFile", { file: value });
    case "inTheWay":
      return t("models.body.inTheWay", { file: value });
    case "failedTest":
      return t("models.body.failedTest");
    case "notLoaded":
      return t("models.body.notLoaded");
    case "loadFailed":
      return t("models.body.loadFailed", { code: value });
    case "packFile":
      return t("models.body.packFile", { file: value });
    case "ortVersion":
      return t("models.body.ortVersion", { version: value });
    case "failed":
      return t("models.body.failed");
    default:
      return m.detail === "unreferenced" ? t("models.body.unreferenced") : undefined;
  }
}

/** A role's name and what it is used for. */
export function roleText(role: string): { name: string; note: string } {
  if (role === "embedder:image") return { name: t("models.role.embedder"), note: t("models.role.embedder.note") };
  if (role === "tagger:image:photo") return { name: t("models.role.photo"), note: t("models.role.photo.note") };
  return { name: t("models.role.tagger"), note: t("models.role.tagger.note") };
}

/** A licence's name: the SPDX ID, or the catalogue's name for one of NVIDIA's. */
export const spdxText = (spdx: string): string => textFor(`models.spdx.${spdx}`) ?? spdx;

/** What a licence part covers: the model itself, or a part of the GPU pack by its name. */
export const partText = (m: Model, part: string): string =>
  m.kind === "runtime" ? (textFor(`models.part.${part}`) ?? part) : m.name;
