// What a message is, the types that read its values out of its text, and
// the pure functions that turn it into text. Nothing here knows the
// catalogue, the active language or the DOM.

import { cached, numberIn } from "./format";

export type PluralRule = Intl.LDMLPluralRule;

/** One text per plural form of the language. `other` is the form every language has. */
export type PluralForms = { readonly other: string } & { readonly [R in Exclude<PluralRule, "other">]?: string };

/** A whole sentence with named values (`{path}`), or one sentence per plural form of `{count}`. */
export type Message = string | PluralForms;

export type Value = string | number;
export type Values = Readonly<Record<string, Value>>;

/** The names between braces in a text: `Names<"{a} of {b}">` is `"a" | "b"`. */
export type Names<S extends string> = S extends `${string}{${infer N}}${infer Rest}` ? N | Names<Rest> : never;

/** Every text of a message: the sentence itself, or each of its plural forms. */
export type TextOf<M> = M extends string ? M : M extends PluralForms ? Extract<M[keyof M], string> : never;

/** Every name a message uses, in any of its forms. */
export type NamesOf<M> = Names<TextOf<M>>;

type OwnValues<M> = M extends string
  ? { readonly [N in Names<M>]: Value }
  : { readonly [N in NamesOf<M> | "count"]: N extends "count" ? number : Value };

type Intersect<U> = (U extends unknown ? (u: U) => void : never) extends (i: infer I) => void ? I : never;

/**
 * The values a message takes, read from its text. A message with plural
 * forms always takes `count`, a number. For a union of messages it is every
 * value any of them takes.
 */
export type ValuesOf<M> = Intersect<OwnValues<M>>;

/** What follows the key in a call: nothing for a message without values, else its values. */
export type ArgsOf<M> = [keyof ValuesOf<M>] extends [never] ? [] : [values: ValuesOf<M>];

/** Keeps the exact text of every message, so the types above can read it. */
export function defineMessages<const T extends Readonly<Record<string, Message>>>(messages: T): T {
  return messages;
}

const PLACE = /\{(\w+)\}/g;
const plurals = cached((locale) => new Intl.PluralRules(locale));

/** The plural form the language uses for this count. */
export const pluralForm = (locale: string, count: number): PluralRule => plurals(locale).select(count);

/** The sentence of a message: itself, or the plural form for `count`. */
export function chooseText(message: Message, values: Values, locale: string): string {
  if (typeof message === "string") return message;
  const count = values["count"];
  const form = typeof count === "number" ? pluralForm(locale, count) : "other";
  return message[form] ?? message.other;
}

/** Puts the values in place of their names. Numbers are formatted for the locale; an unknown name stays as written. */
export function interpolate(text: string, values: Values, locale: string): string {
  return text.replace(PLACE, (whole: string, name: string) => {
    const value = values[name];
    if (value === undefined) return whole;
    return typeof value === "number" ? numberIn(locale, value) : value;
  });
}

export function render(message: Message, values: Values, locale: string): string {
  return interpolate(chooseText(message, values, locale), values, locale);
}

/** The names a message uses in any of its forms, each once. */
export function namesOf(message: Message): string[] {
  const texts = typeof message === "string" ? [message] : Object.values(message);
  const names = texts.flatMap((text) => [...text.matchAll(PLACE)].map((match) => match[1] ?? ""));
  return [...new Set(names)];
}
