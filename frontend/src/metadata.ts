// The metadata of the file the viewer shows (design board 31): read when
// the file is shown, read again when its thumbnail is made, and the panel's
// folds, which are kept between starts. Read-only: nothing is written to
// the file.

import { effect, signal } from "@preact/signals";
import * as api from "./api";
import { formatCoordinate, formatDateTime, formatList, formatNumber, t, textFor } from "./i18n";
import { fileRead, type OfFile } from "./fileread";
import { inTurn } from "./inturn";
import * as problem from "./problem";
import * as tagging from "./tagging";
import { live } from "./live";

/** The metadata of one file, as it was read. */
export type Shown = OfFile<api.FileMetadata>;

/** A part of the viewer's panel that folds, remembered between starts (boards 88 and 102): "file", "description" (board 83) and "tags" open at first; "view", "metadata", "source", "collections" and "colours" closed; "sequence" (board 117), "location" (board 149), "group" (board 258) and "faces" (board 147) open; "why" is the fold under the suggestions (board 39), "mergeHelp" is "Merge or other name?" in the tag manager and Review (board 49), "taggers" is "Taggers on this file" in Tags (boards 39, 48 and 88), "note" is the note's fold for a file without a note (board 20), all three closed at first; "tagScoring", "tagSuggested", "tagSeries" and "tagFaces" are the tag manager's rarely used sections (board 243), closed at first. */
export type PanelPart = Exclude<keyof api.Panel, "navigator" | "faceBoxes" | "order" | "hidden" | "extensions">;

/** The panel's folds until the owner changes them (board 102): File, Description and Tags open; the rest closed; the navigator shown; the parts in board 88's order, none hidden. */
export const defaultPanel = (): api.Panel => ({
  file: true,
  view: false,
  metadata: false,
  source: false,
  tags: true,
  collections: false,
  colours: false,
  description: true,
  navigator: true,
  why: false,
  mergeHelp: false,
  taggers: false,
  note: false,
  tagScoring: false,
  tagSuggested: false,
  tagSeries: false,
  tagFaces: false,
  sequence: true,
  location: true,
  faces: true,
  group: true,
  faceBoxes: false,
  order: [],
  hidden: [],
  extensions: [],
});

/** Which parts of the panel are open, in which order and which are hidden, and whether the navigator may show. */
export const panel = signal<api.Panel>(defaultPanel());
/** Whether "Other fields" is open. It is not kept. */
export const otherOpen = signal(false);

/** A value with a line break, or longer than this, gets its own Copy button. */
export const LONG_CHARS = 80;

const reader = fileRead(
  (id) => api.fileMetadata(id),
  (err) => problem.complain(err),
);

/** The metadata of the file shown; null until it has been read. */
export const shown = reader.shown;

/** Reads the metadata of the file now shown; only the newest read is taken, and only while the file is wanted. */
export function read(id: number): void {
  void reader.read(id);
}

/** The viewer closed: nothing is wanted. */
export const forget = (): void => reader.forget();

/** Thumbnails were made (thumbs.ready): a file shown before its probe is read again. */
export function thumbsReady(files: readonly number[], all: boolean): void {
  const wanted = reader.wanted();
  const now = shown.value;
  if (wanted === undefined || now?.file !== wanted || now.data.state !== "not_read") return;
  if (all || files.includes(wanted)) void reader.again();
}

/** Whether the metadata gives a place: a position or a name. */
export const hasPlace = (m: api.FileMetadata): boolean =>
  m.place.hasPosition || [m.place.sublocation, m.place.city, m.place.state, m.place.country].some((n) => n !== "");

/** Tags changed: a file with a place is asked again whether it is a photo (board 149). Returns the function that stops it. */
export function start(): () => void {
  return effect(() => {
    void tagging.changes.value;
    const now = shown.peek();
    if (now && now.data.state === "found" && hasPlace(now.data)) void reader.again();
  });
}

// ---- the folds ----

/** Takes the folds kept by the last run from the boot information. */
export function startPanel(boot: api.BootInfo | null): void {
  takePanel(boot?.settings.panel);
}

/** Takes the folds kept by the last run; none kept leaves the defaults. */
export function takePanel(kept: api.Panel | undefined): void {
  if (kept)
    panel.value = { ...kept, order: kept.order ?? [], hidden: kept.hidden ?? [], extensions: kept.extensions ?? [] };
}

/** Whether a part of the panel is open. */
export const isOpen = (part: PanelPart): boolean => panel.value[part];

/** Changes the panel and keeps it: the order, the hidden parts, several folds at once. */
export function change(patch: Partial<api.Panel>): void {
  keep({ ...panel.value, ...patch });
}

/** Opens or folds a part, and keeps it. */
export function setOpen(part: PanelPart, open: boolean): void {
  keep({ ...panel.value, [part]: open });
}

/** N: hides the viewer's navigator, or lets it show again while the picture is larger than the stage; kept with the folds. */
export function setNavigator(shown: boolean): void {
  keep({ ...panel.value, navigator: shown });
}

const saves = inTurn();

function keep(next: api.Panel): void {
  panel.value = next;
  void saves(() => api.savePanel(next));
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

/** A latitude or a longitude with its side in words: "48.1486° N". */
const sideText = (degrees: number, positive: "north" | "east", negative: "south" | "west"): string =>
  t(`metadata.position.${degrees < 0 ? negative : positive}`, { degrees: formatCoordinate(Math.abs(degrees)) });

/** A position as the app writes one everywhere: "48.1486° N, 17.1077° E". No map; nothing is sent anywhere. */
export const positionText = (lat: number, lon: number): string =>
  t("metadata.location", { lat: sideText(lat, "north", "south"), lon: sideText(lon, "east", "west") });

/** The position of the camera's Location field. */
export const locationText = (f: api.MetadataField): string => positionText(f.lat, f.lon);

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
  api.copyText(text).catch(problem.complain);
}

/** Copy all: every field of the file shown. */
export function copyAll(): void {
  const now = shown.value;
  if (now && now.file === reader.wanted()) copy(copyAllText(now.data));
}

// Kept up to date with Go (live.ts).
live("metadata", {
  early: () => void start(), // a file with a place is asked again whether it is a photo (board 149)
  booted: startPanel,
  readAgain: () => thumbsReady([], true),
  onThumbs: thumbsReady,
});
