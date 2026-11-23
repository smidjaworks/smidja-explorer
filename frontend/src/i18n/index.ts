// The message catalogue for the active language (ADR 0030). Views import
// from here: `t` for a known key, `textFor` and `errorText` for a code that
// came from the Go side.

import { textIn, translate, type Catalogue, type MessageArgs, type MessageKey } from "./catalogue";
import { en } from "./en";
import { dateIn, dateTimeIn, numberIn, sizeIn } from "./format";
import { language, type Language } from "./language";
import type { Values } from "./message";

export type { Catalogue, MessageArgs, MessageKey, MessageValues } from "./catalogue";
export { language, languages, setLanguage, type Language } from "./language";

/** One catalogue per language of the build: a language without one does not compile. */
const catalogues: Readonly<Record<Language, Catalogue>> = { en };

/** The text under a key, with its values. Reads the active language, so a component that calls it follows it. */
export function t<K extends MessageKey>(key: K, ...args: MessageArgs<K>): string {
  const active = language.value;
  return translate(catalogues[active], active, key, ...args);
}

/** The text for a key built from a code, or undefined when the catalogue does not know it. */
export function textFor(key: string, values?: Values): string | undefined {
  const active = language.value;
  return textIn(catalogues[active], active, key, values);
}

/** What an API error carries, as far as its text is concerned. */
export interface CodedError {
  code: string;
  message: string;
  values?: Values;
}

/** The text of an error from its code and values; its own English message for a code the catalogue does not know. */
export const errorText = (err: CodedError): string => textFor(`error.${err.code}`, err.values) ?? err.message;

// Dates, numbers and sizes for the active language. Times are Unix milliseconds.
export const formatNumber = (value: number): string => numberIn(language.value, value);
export const formatDate = (ms: number): string => dateIn(language.value, ms);
export const formatDateTime = (ms: number): string => dateTimeIn(language.value, ms);
export const formatSize = (bytes: number): string => sizeIn(language.value, bytes);
