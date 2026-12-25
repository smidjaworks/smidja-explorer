// The one module that formats dates, numbers and file sizes (ADR 0030).
// Everything here is pure and takes the locale (`numberIn`). The forms for
// the active language (`formatNumber`), which components call, are in index.ts.

/** Builds a formatter once per locale: constructing an `Intl` object is slow. */
export function cached<T>(make: (locale: string) => T): (locale: string) => T {
  const made = new Map<string, T>();
  return (locale) => {
    let it = made.get(locale);
    if (it === undefined) made.set(locale, (it = make(locale)));
    return it;
  };
}

const numbers = cached((locale) => new Intl.NumberFormat(locale));
const dates = cached((locale) => new Intl.DateTimeFormat(locale, { dateStyle: "medium" }));
const months = cached((locale) => new Intl.DateTimeFormat(locale, { month: "long" }));
const years = cached((locale) => new Intl.DateTimeFormat(locale, { year: "numeric" }));
const monthYears = cached((locale) => new Intl.DateTimeFormat(locale, { month: "long", year: "numeric" }));
const dateTimes = cached((locale) => new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short" }));
const shortDateTimes = cached(
  (locale) => new Intl.DateTimeFormat(locale, { month: "short", day: "numeric", hour: "numeric", minute: "2-digit" }),
);
const times = cached((locale) => new Intl.DateTimeFormat(locale, { hour: "numeric", minute: "2-digit" }));
const dayMonths = cached((locale) => new Intl.DateTimeFormat(locale, { month: "short", day: "numeric" }));
const percents = cached((locale) => new Intl.NumberFormat(locale, { style: "percent", maximumFractionDigits: 0 }));
const clocks = cached(
  (locale) => new Intl.DateTimeFormat(locale, { hour: "numeric", minute: "2-digit", second: "2-digit" }),
);
const moments = cached(
  (locale) =>
    new Intl.DateTimeFormat(locale, {
      day: "numeric",
      month: "long",
      year: "numeric",
      hour: "numeric",
      minute: "2-digit",
      second: "2-digit",
      fractionalSecondDigits: 3,
    }),
);
const longDays = cached(
  (locale) => new Intl.DateTimeFormat(locale, { day: "numeric", month: "long", year: "numeric" }),
);
const weekdays = cached(
  (locale) => new Intl.DateTimeFormat(locale, { weekday: "long", day: "numeric", month: "long" }),
);

/** Units of `Intl`, each 1024 of the one before, as Windows counts them. */
const SIZE_UNITS: readonly string[] = ["byte", "kilobyte", "megabyte", "gigabyte", "terabyte"];
const SIZE_STEP = 1024;

const sizes = cached((locale) =>
  SIZE_UNITS.map(
    (unit, step) =>
      new Intl.NumberFormat(locale, {
        style: "unit",
        unit,
        unitDisplay: step === 0 ? "long" : "short",
        maximumFractionDigits: step === 0 ? 0 : 1,
      }),
  ),
);

const lists = cached((locale) => new Intl.ListFormat(locale, { style: "short", type: "unit" }));
const choices = cached((locale) => new Intl.ListFormat(locale, { style: "long", type: "disjunction" }));
const ands = cached((locale) => new Intl.ListFormat(locale, { style: "long", type: "conjunction" }));

const languageNames = cached(
  (locale) => new Intl.DisplayNames(locale, { type: "language", languageDisplay: "standard" }),
);

/** A language by its BCP 47 tag ("en-GB") as the language `locale` names it: "English (United Kingdom)"; the tag itself when it is not one. */
export function languageNameIn(locale: string, tag: string): string {
  try {
    return languageNames(locale).of(tag) ?? tag;
  } catch {
    return tag;
  }
}

/** Things of which any one will do, or any one is meant: ": or ?". */
export const choicesIn = (locale: string, items: readonly string[]): string => choices(locale).format(items);

const collators = cached((locale) => new Intl.Collator(locale));

/** Two names in the order the language sorts them, A to Z, for names the screen lists in order. */
export const compareIn = (locale: string, a: string, b: string): number => collators(locale).compare(a, b);

/** Names in a row, set apart as the language does it, with no "and". */
export const listIn = (locale: string, items: readonly string[]): string => lists(locale).format(items);

/** Items joined with "and" as the language does it: "A, B and C". */
export const andIn = (locale: string, items: readonly string[]): string => ands(locale).format(items);

/** One piece of a list with "and": an item as given, or the words between items. */
export interface ListPart {
  item: boolean;
  text: string;
}

/** Items joined with "and" as the language does it ("A, B and C"), in pieces, so that each item can be drawn as an element. */
export const andPartsIn = (locale: string, items: readonly string[]): ListPart[] =>
  ands(locale)
    .formatToParts(items)
    .map((p) => ({ item: p.type === "element", text: p.value }));

export const numberIn = (locale: string, value: number): string => numbers(locale).format(value);

/** A day, from a time in Unix milliseconds. */
export const dateIn = (locale: string, ms: number): string => dates(locale).format(ms);

/** The name of the month a time falls in, from a time in Unix milliseconds. */
export const monthIn = (locale: string, ms: number): string => months(locale).format(ms);

/** The year a time falls in, as the language writes it, from a time in Unix milliseconds. */
export const yearIn = (locale: string, ms: number): string => years(locale).format(ms);

/** A month with its year, as the language writes them: "December 2026". */
export const monthYearIn = (locale: string, ms: number): string => monthYears(locale).format(ms);

/** A day and the time of day, from a time in Unix milliseconds. */
export const dateTimeIn = (locale: string, ms: number): string => dateTimes(locale).format(ms);

/** A span of time from one moment to another, the day written once when both fall on it. */
export const spanIn = (locale: string, from: number, to: number): string =>
  to > from ? dateTimes(locale).formatRange(from, to) : dateTimes(locale).format(from);

/** A day of the year and a time of day, without the year: short, for a row of a list. */
export const shortDateTimeIn = (locale: string, ms: number): string => shortDateTimes(locale).format(ms);

/** The time of day alone: "14:31". */
export const timeIn = (locale: string, ms: number): string => times(locale).format(ms);

/** The day and the month alone: "26 Nov". */
export const dayMonthIn = (locale: string, ms: number): string => dayMonths(locale).format(ms);

/** The time of day to the second: "14:31:40", for a row of the file log. */
export const clockIn = (locale: string, ms: number): string => clocks(locale).format(ms);

/** A day and a time to the millisecond: "1 December 2026, 14:22:07.418". */
export const momentIn = (locale: string, ms: number): string => moments(locale).format(ms);

/** A day written out with its year: "1 December 2026". */
export const longDayIn = (locale: string, ms: number): string => longDays(locale).format(ms);

/** The names of the twelve months in lower case, each as a date has it and alone. */
const monthNames = cached((locale): readonly (readonly string[])[] =>
  Array.from({ length: 12 }, (_, m) => {
    const at = new Date(2026, m, 15).getTime();
    const inDate = longDays(locale)
      .formatToParts(at)
      .find((p) => p.type === "month")?.value;
    return [inDate ?? "", months(locale).format(at)].map((name) => name.toLocaleLowerCase(locale));
  }),
);

/** The place of a month by a word for it, 0 for January: its name in a date ("listopadu") or alone ("listopad"), or a start of three letters or more that only one month has; -1 for none. */
function monthOf(locale: string, word: string): number {
  const names = monthNames(locale);
  const want = word.toLocaleLowerCase(locale);
  const exact = names.findIndex((forms) => forms.includes(want));
  if (exact >= 0 || want.length < 3) return exact;
  const starts = names.flatMap((forms, m) => (forms.some((name) => name.startsWith(want)) ? [m] : []));
  return starts.length === 1 ? (starts[0] ?? -1) : -1;
}

/** Whether the language writes the month before the day in a date of numbers. */
const monthFirst = cached((locale) => {
  const parts = new Intl.DateTimeFormat(locale, { day: "numeric", month: "numeric", year: "numeric" }).formatToParts(0);
  return parts.findIndex((p) => p.type === "month") < parts.findIndex((p) => p.type === "day");
});

/** The local midnight of a day of the calendar; null when there is none such, as 30 February. */
function dayAt(year: number, month: number, day: number): number | null {
  const at = new Date(year, month, day);
  return at.getFullYear() === year && at.getMonth() === month && at.getDate() === day ? at.getTime() : null;
}

/**
 * The local midnight of a day as it is typed, null when it is none: with the
 * month's name, as `longDayIn` writes it, in any order; in numbers in the
 * language's order, "5. 11. 2026" the 5th of November in Czech; or the year
 * first, "2026-11-24". The year always has its four digits, so no number is
 * ever guessed to be it.
 */
export function readDayIn(locale: string, text: string): number | null {
  const parts = /^\s*([\p{L}\d]+)[\s.,/-]+([\p{L}\d]+)[\s.,/-]+([\p{L}\d]+)[\s.]*$/u.exec(text)?.slice(1) ?? [];
  const words = parts.filter((p) => /^\p{L}+$/u.test(p));
  const fours = parts.filter((p) => /^\d{4}$/.test(p));
  const rest = parts.filter((p) => /^\d{1,2}$/.test(p)).map(Number);
  const [year] = fours;
  const [a, b] = rest;
  if (parts.length !== 3 || fours.length !== 1 || year === undefined || a === undefined) return null;
  const [word] = words;
  if (word !== undefined) return dayAt(Number(year), monthOf(locale, word), a);
  if (b === undefined) return null;
  if (parts[0] === year || monthFirst(locale)) return dayAt(Number(year), a - 1, b);
  return dayAt(Number(year), b - 1, a);
}

/** A day by the name of its weekday: "Saturday, 29 November". */
export const weekdayIn = (locale: string, ms: number): string => weekdays(locale).format(ms);

/** A range of days, the month and year written once where both ends share them. */
export const dayRangeIn = (locale: string, from: number, to: number): string =>
  to > from ? longDays(locale).formatRange(from, to) : longDays(locale).format(from);

const SECOND = 1000;
const MINUTE = 60 * SECOND;

/** A time left (rounded up, never "0 min" for what is still running) or a time taken (to the nearest). */
export type DurationKind = "left" | "taken";

/** The units a span is written in: milliseconds, seconds, minutes, hours, days. */
export type DurationUnit = "ms" | "s" | "min" | "h" | "d";

/** One unit of a span and how many of it. */
export interface DurationPart {
  readonly unit: DurationUnit;
  readonly value: number;
}

const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;

/** A value rounded the kind's way: up for a time left, to the nearest for a time taken. */
const roundAs = (kind: DurationKind, value: number): number => (kind === "left" ? Math.ceil(value) : Math.round(value));

/** A span under a minute: milliseconds under a second and a tenth under ten seconds for a time taken; whole seconds else. */
function shortParts(ms: number, kind: DurationKind): DurationPart[] | undefined {
  if (kind === "taken" && Math.round(ms) < SECOND) return [{ unit: "ms", value: Math.round(ms) }];
  const tenths = Math.round(ms / 100) / 10;
  if (kind === "taken" && tenths < 10) return [{ unit: "s", value: tenths }];
  const seconds = roundAs(kind, ms / SECOND);
  return seconds < 60 ? [{ unit: "s", value: seconds }] : undefined;
}

/** A larger unit and the next one under it, the smaller left out when it is none. */
const pair = (large: DurationUnit, small: DurationUnit, whole: number, per: number): DurationPart[] =>
  whole % per === 0
    ? [{ unit: large, value: whole / per }]
    : [
        { unit: large, value: Math.floor(whole / per) },
        { unit: small, value: whole % per },
      ];

/**
 * A span of time as its two largest units (board 101): "850 ms", "1.4 s",
 * "45 s", "52 min", "1 h 52 min", "2 h", "1 d 2 h". Seconds only under a
 * minute, minutes alone under an hour, days from 24 hours.
 */
export function durationParts(ms: number, kind: DurationKind): DurationPart[] {
  const span = Math.max(0, ms);
  const short = shortParts(span, kind);
  if (short) return short;
  const minutes = roundAs(kind, span / MINUTE);
  if (minutes < 60) return [{ unit: "min", value: minutes }];
  if (minutes < DAY / MINUTE) return pair("h", "min", minutes, 60);
  return pair("d", "h", roundAs(kind, span / HOUR), 24);
}

/** How a duration's parts are put into words: a unit with its number, and two of them side by side. */
export interface DurationWords {
  unit: (unit: DurationUnit, value: number) => string;
  both: (larger: string, smaller: string) => string;
}

/** A span of time in words, as `durationParts` cuts it. */
export function durationIn(ms: number, kind: DurationKind, words: DurationWords): string {
  const [first, second] = durationParts(ms, kind).map((p) => words.unit(p.unit, p.value));
  return second === undefined ? (first ?? "") : words.both(first ?? "", second);
}

/** How long a video plays, as a player writes it: "0:08", "1:24", "1:02:45"; hours only when there are any, and never "0:00". */
export const lengthIn = (ms: number): string => placeIn(Math.max(SECOND, Math.round(ms / SECOND) * SECOND));

/** A place in a video, as a player writes it: the whole seconds gone, "0:00" at its start. */
export function placeIn(ms: number): string {
  const all = Math.max(0, Math.floor(ms / SECOND));
  const two = (n: number): string => String(n).padStart(2, "0");
  const hours = Math.floor(all / 3600);
  const minutes = Math.floor(all / 60) % 60;
  return hours > 0 ? `${hours}:${two(minutes)}:${two(all % 60)}` : `${minutes}:${two(all % 60)}`;
}

/** A share from 0 to 1 as a whole percentage. */
export const percentIn = (locale: string, share: number): string => percents(locale).format(share);

const points = cached(
  (locale) =>
    new Intl.NumberFormat(locale, { minimumFractionDigits: 1, maximumFractionDigits: 1, signDisplay: "exceptZero" }),
);

/** A weight or a part of a sum, to one place, with its sign: "+2.5", "−1.0", "0.0" (board 127). */
export const pointsIn = (locale: string, value: number): string => points(locale).format(value);

const coordinates = cached(
  (locale) => new Intl.NumberFormat(locale, { minimumFractionDigits: 4, maximumFractionDigits: 4, useGrouping: false }),
);

/** A latitude or a longitude in degrees, to four places: about ten metres. */
export const coordinateIn = (locale: string, degrees: number): string => coordinates(locale).format(degrees);

/** What a binding may name as held, as the registry of commands writes them (commands.ts). */
const HELD: readonly string[] = ["ctrl", "alt", "shift"];

/** The keys the catalogue has a name for, by the code the name is under (key.name.<code>); any other key by its own name in lower case. */
const KEY_CODES: Readonly<Record<string, string>> = {
  ArrowUp: "up",
  ArrowDown: "down",
  ArrowLeft: "left",
  ArrowRight: "right",
  Escape: "esc",
  " ": "space",
  ",": "comma",
  ".": "period",
};

/** The parts of a binding such as ctrl+shift+c: what is held, then the key (which may be + itself). */
export function bindingParts(binding: string): string[] {
  const held: string[] = [];
  let rest = binding;
  for (;;) {
    const next = HELD.find((h) => rest.startsWith(`${h}+`) && rest.length > h.length + 1);
    if (next === undefined) return [...held, rest];
    held.push(next);
    rest = rest.slice(next.length + 1);
  }
}

/**
 * A binding as its keys are written, one text per key: each by the name
 * the language has for it (`name`, by the key's code), else a single
 * character in capitals, else the key's own name (F5).
 */
export function keyPartsIn(binding: string, name: (code: string) => string | undefined): string[] {
  return bindingParts(binding).map((part) => {
    const named = name(Object.hasOwn(KEY_CODES, part) ? (KEY_CODES[part] ?? part) : part.toLowerCase());
    return named ?? (part.length === 1 ? part.toUpperCase() : part);
  });
}

/** A file size: whole bytes, one decimal from kilobytes up. */
export function sizeIn(locale: string, bytes: number): string {
  let value = bytes;
  let step = 0;
  while (value >= SIZE_STEP && step < SIZE_UNITS.length - 1) {
    value /= SIZE_STEP;
    step++;
  }
  return sizes(locale)[step]?.format(value) ?? numberIn(locale, bytes);
}

/**
 * A sentence set inside another after a colon, as the menus and toasts of
 * undo name a step ("Undo: added …"): its first letter in lower case, in
 * the language's rules, unless the first word is in capitals (a name such
 * as "PNG").
 */
export function insideIn(locale: string, text: string): string {
  const first = text.split(/\s/, 1)[0] ?? "";
  if (first.length > 1 && first === first.toLocaleUpperCase(locale)) return text;
  return text.charAt(0).toLocaleLowerCase(locale) + text.slice(1);
}
