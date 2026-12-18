// The types the English catalogue gives every other language, and the pure
// lookups over a catalogue.

import { en } from "./en";
import { namesOf, render, type ArgsOf, type NamesOf, type PluralForms, type Values, type ValuesOf } from "./message";

export type English = typeof en;
export type MessageKey = keyof English;

/** The values the message under a key takes. */
export type MessageValues<K extends MessageKey> = ValuesOf<English[K]>;

/** What follows the key in `t(key, ...)`. */
export type MessageArgs<K extends MessageKey> = ArgsOf<English[K]>;

/** Every key of the English catalogue, each with a message of the same form. */
export type Catalogue = { readonly [K in MessageKey]: English[K] extends string ? string : PluralForms };

/**
 * Fails a message that names a value the English one does not take, one
 * that leaves out a value English names, and a key English does not have.
 */
export type Checked<T extends Partial<Catalogue>> = {
  readonly [K in keyof T]: K extends MessageKey
    ? [NamesOf<T[K]>] extends [keyof MessageValues<K>]
      ? [NamesOf<English[K]>] extends [NamesOf<T[K]>]
        ? T[K]
        : `A value "${K}" names in English is left out here`
      : `A value named here is not one "${K}" takes`
    : "This key is not in the English catalogue";
};

/**
 * Declares another language. A missing key, an extra key, an unknown value
 * name or a value left out does not compile. Keeps the exact text, as `en` does.
 */
export function defineLanguage<const T extends Catalogue>(messages: T & Checked<T>): T {
  return messages;
}

/**
 * Declares the texts of one language that differ on one system (ADR 0030):
 * some keys of the catalogue, each checked as `defineLanguage` checks a
 * whole one. `t` reads them in place of the language's own on that system.
 */
export function defineOverrides<const T extends Partial<Catalogue>>(messages: T & Checked<T>): T {
  return messages;
}

export const isMessageKey = (key: string): key is MessageKey => Object.hasOwn(en, key);

/** The text of a message in one catalogue. The pure form of `t`. */
export function translate<K extends MessageKey>(
  catalogue: Catalogue,
  locale: string,
  key: K,
  ...args: MessageArgs<K>
): string;
// The one place the exact types are let go: the checker cannot follow
// MessageArgs<K> for an open K, so the body takes the values as plain Values.
// Every caller is checked against the signature above.
export function translate(catalogue: Catalogue, locale: string, key: MessageKey, values: Values = {}): string {
  return render(catalogue[key], values, locale);
}

/**
 * The text for a key built from a code that came from outside (an error
 * code, a state). Undefined when the catalogue has no such key or the
 * message needs a value that was not given: the caller then shows what it has.
 */
export function textIn(catalogue: Catalogue, locale: string, key: string, values: Values = {}): string | undefined {
  if (!isMessageKey(key)) return undefined;
  const message = catalogue[key];
  if (namesOf(message).some((name) => values[name] === undefined)) return undefined;
  return render(message, values, locale);
}

/**
 * A message as its plural forms, for a text another program fills in (the
 * tray's menu, which Go shows): a sentence alone is the form `other`.
 */
export function formsIn(catalogue: Catalogue, key: MessageKey): Readonly<Record<string, string>> {
  const message = catalogue[key];
  if (typeof message === "string") return { other: message };
  return Object.fromEntries(Object.entries(message).filter((e): e is [string, string] => typeof e[1] === "string"));
}
