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
const dateTimes = cached((locale) => new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short" }));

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

/** A day and the time of day, from a time in Unix milliseconds. */
export const dateTimeIn = (locale: string, ms: number): string => dateTimes(locale).format(ms);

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
