// The message catalogue for the active language (ADR 0030). Views import
// from here: `t` for a known key, `textFor` and `errorText` for a code that
// came from the Go side.

import { formsIn, textIn, translate, type Catalogue, type MessageArgs, type MessageKey } from "./catalogue";
import { cs } from "./cs";
import { en } from "./en";
import {
  choicesIn,
  clockIn,
  dayRangeIn,
  durationIn,
  type DurationKind,
  longDayIn,
  momentIn,
  weekdayIn,
  coordinateIn,
  dateIn,
  insideIn,
  keyPartsIn,
  languageNameIn,
  lengthIn,
  placeIn,
  dateTimeIn,
  compareIn,
  listIn,
  andIn,
  andPartsIn,
  type ListPart,
  monthIn,
  monthYearIn,
  numberIn,
  percentIn,
  pointsIn,
  readDayIn,
  shortDateTimeIn,
  sizeIn,
  timeIn,
  dayMonthIn,
  spanIn,
  yearIn,
} from "./format";
import { language, type Language } from "./language";
import { linuxCs } from "./linux/cs";
import { linuxEn } from "./linux/en";
import type { Values } from "./message";
import { system, type System } from "./system";

export type { ListPart } from "./format";
export type { Catalogue, MessageArgs, MessageKey, MessageValues } from "./catalogue";
export { setSystem, system, type System } from "./system";
export {
  asChoice,
  language,
  languageChoices,
  languageOf,
  languages,
  setLanguage,
  type Language,
  type LanguageChoice,
} from "./language";

/**
 * One catalogue per system and language of the build: a language without
 * one does not compile. On Linux a text that names a thing of Windows's is
 * the override's (linux/), every other the language's own.
 */
const catalogues: Readonly<Record<System, Readonly<Record<Language, Catalogue>>>> = {
  windows: { en, cs },
  linux: { en: { ...en, ...linuxEn }, cs: { ...cs, ...linuxCs } },
};

/** The catalogue on screen: the active language's, as the system the app runs on writes it. */
const active = (): Catalogue => catalogues[system.value][language.value];

/** The text under a key, with its values. Reads the active language and system, so a component that calls it follows them. */
export function t<K extends MessageKey>(key: K, ...args: MessageArgs<K>): string {
  return translate(active(), language.value, key, ...args);
}

/** The first names as a list, and how many more there are of total: "a.jpg, b.jpg and 3 more". */
export function namesAndMore(names: readonly string[], total: number): string {
  const list = formatList(names);
  const more = total - names.length;
  return more > 0 && names.length > 0 ? t("list.andMore", { names: list, count: more }) : list;
}

/** The text for a key built from a code, or undefined when the catalogue does not know it. */
export function textFor(key: string, values?: Values): string | undefined {
  return textIn(active(), language.value, key, values);
}

/** The plural forms of a message in the active language, for Go to fill in. */
export function formsFor(key: MessageKey): Readonly<Record<string, string>> {
  return formsIn(active(), key);
}

/** What an API error carries, as far as its text is concerned. */
export interface CodedError {
  code: string;
  reason?: string;
  message: string;
  values?: Values;
}

/**
 * The text of an error: the sentence for its reason, else the one for its
 * code, else its own English message when the catalogue knows neither.
 */
export function errorText(err: CodedError): string {
  const values = counted(err.values);
  const byReason = err.reason ? textFor(`error.${err.reason}`, values) : undefined;
  return byReason ?? textFor(`error.${err.code}`, values) ?? err.message;
}

/** The values that are a size in bytes: the room a copy needs and what the drive has free. */
const SIZES = ["need", "free"];

/**
 * Go sends every value as text; a count comes back a number, so its sentence
 * takes its plural form and digit grouping, and a size is written as one.
 */
function counted(values: Values | undefined): Values | undefined {
  if (!values) return values;
  const out: Record<string, Values[string]> = { ...values };
  for (const [key, value] of Object.entries(values)) {
    if (typeof value !== "string" || !/^\d+$/.test(value)) continue;
    if (key === "count") out[key] = Number(value);
    if (SIZES.includes(key)) out[key] = formatSize(Number(value));
  }
  return out;
}

// Dates, numbers and sizes for the active language. Times are Unix milliseconds.
export const formatNumber = (value: number): string => numberIn(language.value, value);
export const formatDate = (ms: number): string => dateIn(language.value, ms);
export const formatMonth = (ms: number): string => monthIn(language.value, ms);
export const formatYear = (ms: number): string => yearIn(language.value, ms);
export const formatMonthYear = (ms: number): string => monthYearIn(language.value, ms);
export const formatDateTime = (ms: number): string => dateTimeIn(language.value, ms);
/** A binding of the registry of commands (commands.ts) as the keys to press, one text per key: ["Ctrl", "Shift", "C"]. */
export const formatKeyParts = (binding: string): string[] => keyPartsIn(binding, (code) => textFor(`key.name.${code}`));

/** A binding as the hint beside a command: "Ctrl Shift C". The one place a key hint is written from its binding. */
export const formatKey = (binding: string): string => formatKeyParts(binding).join(" ");

/** Several hints in a row, as the key help writes the keys of one line: "Left, Right". */
export const formatKeys = (hints: readonly string[]): string =>
  hints.reduce((keys, key) => (keys === "" ? key : t("key.list", { keys, key })), "");

export const formatAnd = (items: readonly string[]): string => andIn(language.value, items);
export const formatList = (items: readonly string[]): string => listIn(language.value, items);
/** Items joined with "and" in the app's language, in pieces, each item to be drawn as an element: "A, B and C". */
export const formatAndParts = (items: readonly string[]): ListPart[] => andPartsIn(language.value, items);
/** Two names in the app's language's order (Č after C in Czech), not the system's. */
export const compareText = (a: string, b: string): number => compareIn(language.value, a, b);
export const formatChoices = (items: readonly string[]): string => choicesIn(language.value, items);
export const formatSize = (bytes: number): string => sizeIn(language.value, bytes);
export const formatCoordinate = (degrees: number): string => coordinateIn(language.value, degrees);
export const formatSpan = (from: number, to: number): string => spanIn(language.value, from, to);
export const formatShortDateTime = (ms: number): string => shortDateTimeIn(language.value, ms);
export const formatTime = (ms: number): string => timeIn(language.value, ms);
export const formatDayMonth = (ms: number): string => dayMonthIn(language.value, ms);
/** A language by its BCP 47 tag, named in the active language: "angličtina (Spojené království)". */
export const formatLanguageName = (tag: string): string => languageNameIn(language.value, tag);
/** How long a video plays: "1:24", "1:02:45". */
export const formatLength = (ms: number): string => lengthIn(ms);
/** A place in a video, "3:42". */
export const formatPlace = (ms: number): string => placeIn(ms);

export const formatPercent = (share: number): string => percentIn(language.value, share);
/** A weight or a part of a sum, to one place, with its sign (board 127). */
export const formatPoints = (value: number): string => pointsIn(language.value, value);
/** A sentence set inside another after a colon: its first letter as the language writes it there. */
export const inside = (text: string): string => insideIn(language.value, text);
// The file log's times (board 62).
export const formatClock = (ms: number): string => clockIn(language.value, ms);
export const formatMoment = (ms: number): string => momentIn(language.value, ms);
export const formatLongDay = (ms: number): string => longDayIn(language.value, ms);
/** The day typed, as formatLongDay writes it or in numbers in the language's order; null when it is none. */
export const readDay = (text: string): number | null => readDayIn(language.value, text);
export const formatWeekday = (ms: number): string => weekdayIn(language.value, ms);
export const formatDayRange = (from: number, to: number): string => dayRangeIn(language.value, from, to);
/** A span of time in its two largest units (board 101): a time left rounded up, a time taken to the nearest. */
export const formatDuration = (ms: number, kind: DurationKind = "taken"): string =>
  durationIn(ms, kind, {
    unit: (unit, value) => t(`duration.${unit}`, { count: value }),
    both: (larger, smaller) => t("duration.both", { larger, smaller }),
  });
