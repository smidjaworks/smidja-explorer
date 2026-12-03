// The metadata of the file the viewer shows (design board 31): read when
// the file is shown, read again when its thumbnail is made, and the panel's
// folds, which are kept between starts. Read-only: nothing is written to
// the file.

import { signal } from "@preact/signals";
import * as api from "./api";
import { formatCoordinate, formatDateTime, formatList, formatNumber, t, textFor } from "./i18n";
import { latest } from "./latest";
import * as s from "./state";

/** The metadata of one file, as it was read. */
export interface Shown {
  file: number;
  data: api.FileMetadata;
}

/** A fold of the panel that is remembered, closed at first: "view", "metadata" and "collections" are parts of the viewer's panel (board 88); "why" is the fold under the suggestions (board 39), "mergeHelp" is "Merge or other name?" in the tag manager and Review (board 49), "taggers" is "Taggers on this file" in Tags (boards 39, 48 and 88), "note" is the note's fold for a file without a note (board 20). "file" is the one open at first kept as open. */
export type PanelPart = "file" | "view" | "metadata" | "collections" | "why" | "mergeHelp" | "taggers" | "note";

/** The parts open at first (board 88), kept as folded so that a panel stored before them reads as open. */
const FOLDED = {
  source: "sourceFolded",
  description: "descriptionFolded",
  tags: "tagsFolded",
  colours: "coloursFolded",
} as const;
/** A part of the viewer's panel open at first: Source, Description (board 83), Tags, Colours. */
export type OpenPart = keyof typeof FOLDED;

/** The metadata of the file shown; null until it has been read. */
export const shown = signal<Shown | null>(null);
/** Which parts of the panel are open. Until the owner changes them (board 88): File, Source, Tags and Colours open; View, Metadata, Collections, Why, "Merge or other name?", the taggers and the note closed. */
export const panel = signal<api.Panel>({
  file: true,
  view: false,
  metadata: false,
  sourceFolded: false,
  tagsFolded: false,
  collections: false,
  coloursFolded: false,
  descriptionFolded: false,
  navigatorOff: false,
  why: false,
  mergeHelp: false,
  taggers: false,
  note: false,
});
/** Whether "Other fields" is open. It is not kept. */
export const otherOpen = signal(false);

/** A value with a line break, or longer than this, gets its own Copy button. */
export const LONG_CHARS = 80;

/** The file whose metadata is wanted; an answer for another is dropped. */
let wanted: number | undefined;

const reads = latest();

/** Reads the metadata of a file; only the newest read is taken, and only while the file is wanted. */
function fetchFor(id: number): void {
  const take = (data: api.FileMetadata): void => {
    if (wanted === id) shown.value = { file: id, data };
  };
  const fail = (err: unknown): void => {
    if (wanted === id) s.complain(err);
  };
  void reads.read(() => api.fileMetadata(id), take, fail);
}

/** Reads the metadata of the file now shown. */
export function read(id: number): void {
  wanted = id;
  shown.value = null;
  fetchFor(id);
}

/** The viewer closed: nothing is wanted. */
export function forget(): void {
  wanted = undefined;
  shown.value = null;
}

/** Thumbnails were made (thumbs.ready): a file shown before its probe is read again. */
export function thumbsReady(files: readonly number[], all: boolean): void {
  const now = shown.value;
  if (wanted === undefined || now?.file !== wanted || now.data.state !== "not_read") return;
  if (all || files.includes(wanted)) fetchFor(wanted);
}

// ---- the folds ----

/** Takes the folds kept by the last run from the boot information. */
export function startPanel(boot: api.BootInfo | null): void {
  takePanel(boot?.settings.panel);
}

/** Takes the folds kept by the last run; none kept leaves the defaults. */
export function takePanel(kept: api.Panel | undefined): void {
  if (kept) panel.value = { ...kept };
}

/** Opens or folds a part, and keeps it. */
export function setOpen(part: PanelPart, open: boolean): void {
  keep({ ...panel.value, [part]: open });
}

/** N: hides the viewer's navigator, or lets it show again while the picture is larger than the stage; kept with the folds. */
export function setNavigatorOff(off: boolean): void {
  keep({ ...panel.value, navigatorOff: off });
}

/** Whether a part open at first is open: Source, Description, Tags or Colours (boards 83, 88). */
export const partOpen = (part: OpenPart): boolean => !panel.value[FOLDED[part]];

/** Folds Source, Description, Tags or Colours, or opens it; kept with the folds. */
export function setPartOpen(part: OpenPart, open: boolean): void {
  keep({ ...panel.value, [FOLDED[part]]: !open });
}

function keep(next: api.Panel): void {
  panel.value = next;
  api.savePanel(next).catch(s.complain);
}

// ---- text ----

/** Two pieces in a row, set apart as the language does it: "1/250 s · f/4". */
export const joined = (pieces: readonly string[]): string =>
  pieces
    .filter((p) => p !== "")
    .reduce((first, then) => (first === "" ? then : t("viewer.joined", { first, then })), "");

/** The title of a part, by its code. */
export const partTitle = (code: api.MetadataPartCode): string => textFor(`metadata.part.${code}`) ?? code;

/** The name of a field: its plain name when it is a well-known one, else its name in the file. */
export function fieldLabel(f: api.MetadataField): string {
  return f.code === "" ? f.name : (textFor(`metadata.field.${f.code}`) ?? f.name);
}

/** The name of one of the other fields, with where it was read: "Orientation (EXIF)". */
export function otherLabel(f: api.MetadataField): string {
  const origin = textFor(`metadata.origin.${f.origin}`) ?? f.origin.toUpperCase();
  return t("metadata.other.name", { name: f.name, origin });
}

/** An exposure time: "1/250 s" below a second, "2 s" from one up. */
function exposureTime(seconds: number): string {
  if (seconds <= 0) return "";
  if (seconds >= 1) return t("metadata.exposure.seconds", { seconds: formatNumber(round(seconds, 1)) });
  return t("metadata.exposure.fraction", { denominator: String(Math.round(1 / seconds)) });
}

const round = (value: number, places: number): number => Math.round(value * 10 ** places) / 10 ** places;

/** "1/250 s · f/4 · ISO 400 · 50 mm", each part only when the file gives it. */
export function exposureText(e: api.MetadataExposure): string {
  return joined([
    exposureTime(e.seconds),
    e.fNumber > 0 ? t("metadata.exposure.fNumber", { value: formatNumber(round(e.fNumber, 1)) }) : "",
    e.iso > 0 ? t("metadata.exposure.iso", { value: String(e.iso) }) : "",
    e.focalMm > 0 ? t("metadata.exposure.focal", { value: formatNumber(round(e.focalMm, 1)) }) : "",
  ]);
}

/** A place as two numbers: "48.1486, 17.1077". No map; nothing is sent anywhere. */
export const locationText = (f: api.MetadataField): string =>
  t("metadata.location", { lat: formatCoordinate(f.lat), lon: formatCoordinate(f.lon) });

/** The value of a field as the panel shows it: dates and numbers formatted, text as written. */
export function fieldValue(f: api.MetadataField): string {
  switch (f.code) {
    case "exposure":
      return exposureText(f.exposure);
    case "location":
      return locationText(f);
    case "taken":
    case "edited":
      return f.atMs > 0 ? formatDateTime(f.atMs) : f.text;
    default:
      return f.text;
  }
}

/** Whether a value gets "Show all" and its own Copy button. */
export const isLong = (text: string): boolean => text.includes("\n") || text.length > LONG_CHARS;

const line = (name: string, value: string): string => t("metadata.copyLine", { name, value });

/** Everything the panel shows, one "Name: value" line to a field, for the clipboard. */
export function copyAllText(m: api.FileMetadata): string {
  const lines = m.parts.flatMap((p) => p.fields.map((f) => line(fieldLabel(f), fieldValue(f))));
  if (m.keywords.length > 0) lines.push(line(t("metadata.keywords"), formatList(m.keywords)));
  lines.push(...m.other.map((f) => line(otherLabel(f), f.text)));
  return lines.join("\n");
}

/** Puts a text on the clipboard. */
export function copy(text: string): void {
  api.copyText(text).catch(s.complain);
}

/** Copy all: every field of the file shown. */
export function copyAll(): void {
  const now = shown.value;
  if (now && now.file === wanted) copy(copyAllText(now.data));
}
