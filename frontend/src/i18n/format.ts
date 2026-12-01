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
const durationUnits = cached((locale) =>
  (["millisecond", "second", "minute"] as const).map(
    (unit) => new Intl.NumberFormat(locale, { style: "unit", unit, unitDisplay: "short", maximumFractionDigits: 1 }),
  ),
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

/** Things of which any one will do, or any one is meant: ": or ?". */
export const choicesIn = (locale: string, items: readonly string[]): string => choices(locale).format(items);

/** Names in a row, set apart as the language does it, with no "and". */
export const listIn = (locale: string, items: readonly string[]): string => lists(locale).format(items);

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

/** A day by the name of its weekday: "Saturday, 29 November". */
export const weekdayIn = (locale: string, ms: number): string => weekdays(locale).format(ms);

/** A range of days, the month and year written once where both ends share them. */
export const dayRangeIn = (locale: string, from: number, to: number): string =>
  to > from ? longDays(locale).formatRange(from, to) : longDays(locale).format(from);

const SECOND = 1000;
const MINUTE = 60 * SECOND;

/** How long something took: milliseconds under a second, then seconds, then minutes, to one place. */
export function durationIn(locale: string, ms: number): string {
  const [millis, seconds, minutes] = durationUnits(locale);
  if (ms < SECOND || !seconds || !minutes) return (millis ?? numbers(locale)).format(Math.round(ms));
  return ms < MINUTE ? seconds.format(ms / SECOND) : minutes.format(ms / MINUTE);
}

/** A share from 0 to 1 as a whole percentage. */
export const percentIn = (locale: string, share: number): string => percents(locale).format(share);

const coordinates = cached(
  (locale) => new Intl.NumberFormat(locale, { minimumFractionDigits: 4, maximumFractionDigits: 4, useGrouping: false }),
);

/** A latitude or a longitude in degrees, to four places: about ten metres. */
export const coordinateIn = (locale: string, degrees: number): string => coordinates(locale).format(degrees);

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
