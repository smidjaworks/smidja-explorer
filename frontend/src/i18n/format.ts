// The one module that formats dates, numbers and file sizes (ADR 0030).
// Each format has a pure form that takes the locale (`numberIn`) and a form
// for the active language (`formatNumber`), which components call.

import { language } from "./language";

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
const dateTimes = cached((locale) => new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short" }));

/** Units of `Intl`, each 1024 of the one before, as Windows counts them. */
const SIZE_UNITS: readonly string[] = ["byte", "kilobyte", "megabyte", "gigabyte", "terabyte"];
const SIZE_STEP = 1024;

export const numberIn = (locale: string, value: number): string => numbers(locale).format(value);

/** A day, from a time in Unix milliseconds. */
export const dateIn = (locale: string, ms: number): string => dates(locale).format(ms);

/** A day and the time of day, from a time in Unix milliseconds. */
export const dateTimeIn = (locale: string, ms: number): string => dateTimes(locale).format(ms);

/** A file size: whole bytes, one decimal from kilobytes up. */
export function sizeIn(locale: string, bytes: number): string {
  let value = bytes;
  let step = 0;
  while (value >= SIZE_STEP && step < SIZE_UNITS.length - 1) {
    value /= SIZE_STEP;
    step++;
  }
  return new Intl.NumberFormat(locale, {
    style: "unit",
    unit: SIZE_UNITS[step] ?? "byte",
    unitDisplay: step === 0 ? "long" : "short",
    maximumFractionDigits: step === 0 ? 0 : 1,
  }).format(value);
}

export const formatNumber = (value: number): string => numberIn(language.value, value);
export const formatDate = (ms: number): string => dateIn(language.value, ms);
export const formatDateTime = (ms: number): string => dateTimeIn(language.value, ms);
export const formatSize = (bytes: number): string => sizeIn(language.value, bytes);
