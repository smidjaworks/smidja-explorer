// What a model's row says (boards 9 and 87): its word, its sizes, its
// progress, the line under it and what the model is; and what a section
// says at its heading. All from the codes of modelrows.ts. Every sentence
// is in the catalogue, but a model's description, which is the catalogue's
// own text when the language has none for it; sizes, counts and lists go
// through the format module.

import type { Model } from "../api";
import { bytesPerSecond, secondsLeft, type Sample } from "../downloadrate";
import { formatList, formatSize, t, textFor, type MessageKey } from "../i18n";
import { detailValue, ROLES, type Look, type Role, type RowAction, type Section, type SectionLook } from "../modelrows";
import type { Tone } from "../ui";

const STATUS = {
  unsupported: "models.status.unsupported",
  notOffered: "models.status.notOffered",
  notInstalled: "models.status.notInstalled",
  filesInPlace: "models.status.filesInPlace",
  someInPlace: "models.status.notInstalled",
  blocked: "models.status.blocked",
  waiting: "models.status.waiting",
  downloading: "models.status.downloading",
  takingInPlace: "models.status.checking",
  paused: "models.status.paused",
  diskFull: "models.status.diskFull",
  network: "models.status.network",
  folder: "models.status.folder",
  checking: "models.status.checking",
  checkWorker: "models.status.checking",
  checkPack: "models.status.checking",
  checkCard: "models.status.checking",
  checkServer: "models.status.checking",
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

/** The files of a model found in place, by size. */
const placed = (m: Model): Model["files"] => m.files.filter((f) => f.found === "in_place");

/** The word beside the name; with some files got by hand, how many are in place. */
export function statusText(look: Look, m: Model): string {
  if (look === "someInPlace")
    return t("models.status.someInPlace", { placed: placed(m).length, count: m.files.length });
  return t(STATUS[look]);
}

const ACTIONS = {
  download: "models.action.download",
  accept: "models.action.accept",
  showFiles: "models.action.showFiles",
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
  checkServer: "models.progress.checkServer",
  trying: "models.progress.trying",
} as const;

const isKept = (look: Look): look is keyof typeof KEPT => look in KEPT;
const isChecking = (look: Look): look is keyof typeof CHECKING => look in CHECKING;

/** The line under the bar, or undefined when there is no bar. */
export function progressText(look: Look, m: Model, samples: readonly Sample[]): string | undefined {
  if (look === "downloading") return downloadingText(m, samples);
  if (look === "takingInPlace") return t("models.progress.inPlace");
  if (isKept(look)) return t(KEPT[look], { done: formatSize(m.done), total: formatSize(m.total) });
  if (isChecking(look)) return t(CHECKING[look]);
  return undefined;
}

/** The lines under a row that name nothing. */
const PLAIN_BODY = {
  unsupported: "models.body.unsupported",
  notOffered: "models.body.notOffered",
  filesInPlace: "models.body.filesInPlace",
  failedTest: "models.body.failedTest",
  notLoaded: "models.body.notLoaded",
  failed: "models.body.failed",
} as const;

const isPlainBody = (look: Look): look is keyof typeof PLAIN_BODY => look in PLAIN_BODY;

/** The line under a row: what failed, what it waits for, or nothing. `before` names the download it waits for. */
export function bodyText(look: Look, m: Model, before: string): string | undefined {
  if (isPlainBody(look)) return t(PLAIN_BODY[look]);
  const value = detailValue(m.detail);
  switch (look) {
    case "someInPlace":
      return someText(m);
    case "blocked":
      return t("models.body.inTheWay", { file: m.inTheWay });
    case "waiting":
      return before ? t("models.body.waiting", { name: before }) : t("models.body.waitingPack");
    case "badFile":
      return t("models.body.badFile", { file: value });
    case "inTheWay":
      return t("models.body.inTheWay", { file: value });
    case "loadFailed":
      return t("models.body.loadFailed", { code: value });
    case "packFile":
      return t("models.body.packFile", { file: value });
    case "ortVersion":
      return t("models.body.ortVersion", { version: value });
    default:
      return m.detail === "unreferenced" ? t("models.body.unreferenced") : undefined;
  }
}

/** With some files got by hand: what is still downloaded, and how much. */
function someText(m: Model): string {
  const rest = m.files.filter((f) => f.found !== "in_place");
  const size = formatSize(rest.reduce((sum, f) => sum + f.size, 0));
  return t("models.body.someInPlace", { count: rest.length, rest: formatList(rest.map((f) => f.name)), size });
}

/** What the model is: the language's own text for it, else the catalogue's (ADR 0047 §11). */
export const aboutText = (m: Model): string => textFor(`models.about.${m.id}`) ?? m.about;

/** A section's name, what it gives, and what waits without it. */
export function sectionText(s: Section): { title: string; lead: string; waits: string } {
  return {
    title: t(`models.section.${s.id}.title`),
    lead: t(`models.section.${s.id}.lead`),
    waits: t(`models.section.${s.id}.waits`),
  };
}

/** A section's status at its heading: its tone, word and the few words after it. */
export function sectionStatus(look: SectionLook): { tone: Tone; word: string; detail: string } {
  switch (look.kind) {
    case "failed": {
      const detail = t(look.test ? "models.section.failedTest" : "models.section.notLoaded", { name: look.name });
      return { tone: "warn", word: t("models.section.failed"), detail };
    }
    case "on": {
      const detail = look.downloading
        ? t("models.section.busy", { name: look.downloading })
        : t("models.section.active", { count: look.names.length, names: formatList(look.names) });
      return { tone: "ok", word: t("models.section.on"), detail };
    }
    case "downloading":
      return {
        tone: "idle",
        word: t("models.section.downloading"),
        detail: t("models.section.busy", { name: look.name }),
      };
    default:
      return { tone: "idle", word: t("models.section.off"), detail: t("models.section.none") };
  }
}

/** A role's name and note in the catalogue; the art tagger's for any other. */
const ROLE_TEXT = {
  "embedder:image": ["models.role.embedder", "models.role.embedder.note"],
  "embedder:text": ["models.role.text", "models.role.text.note"],
  "tagger:image:photo": ["models.role.photo", "models.role.photo.note"],
  "captioner:image": ["models.role.captioner", "models.role.captioner.note"],
  "tagger:image": ["models.role.tagger", "models.role.tagger.note"],
} as const satisfies Record<Role, readonly [MessageKey, MessageKey]>;

/** A role's name and what it is used for. */
export function roleText(role: string): { name: string; note: string } {
  const [name, note] = ROLE_TEXT[ROLES.find((r) => r === role) ?? "tagger:image"];
  return { name: t(name), note: t(note) };
}

/** A licence's name: the SPDX ID, or the catalogue's name for one of NVIDIA's. */
export const spdxText = (spdx: string): string => textFor(`models.spdx.${spdx}`) ?? spdx;

/** What a licence part covers: the model itself, or a part of the GPU pack by its name. */
export const partText = (m: Model, part: string): string =>
  m.kind === "runtime" ? (textFor(`models.part.${part}`) ?? part) : m.name;

const SUMMARIES = [
  "models.licence.apache2",
  "models.licence.mit",
  "models.licence.nvidiaCuda",
  "models.licence.nvidiaCudnn",
] as const;

/** A licence's plain line, by the catalogue's key; for one the app does not know, a line that says to read it. */
export function summaryText(key: string): string {
  return t(SUMMARIES.find((k) => k === key) ?? "models.licence.other");
}

/** The warning of a licence the catalogue would not offer in one click; empty for none. */
export function noteText(note: string): string {
  if (note === "") return "";
  return t(note === "non_commercial" ? "models.note.nonCommercial" : "models.note.unclear");
}
