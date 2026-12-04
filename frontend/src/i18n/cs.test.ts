// Tests of the Czech catalogue against the English one: the same keys, the
// same values in every message, and the plural forms Czech needs.

import { describe, expect, it } from "vitest";
import { translate, type English, type MessageKey } from "./catalogue";
import { cs } from "./cs";
import { en } from "./en";
import { namesOf, type Message } from "./message";

type Czech = typeof cs;

/** The keys whose Czech plural lacks a form `Intl.PluralRules("cs")` chooses. */
type WithoutForms = {
  [K in MessageKey]: English[K] extends string
    ? never
    : Czech[K] extends { one: string; few: string; many: string; other: string }
      ? never
      : K;
}[MessageKey];

/** The keys where one catalogue has a sentence and the other plural forms. */
type OtherShape = {
  [K in MessageKey]: English[K] extends string
    ? Czech[K] extends string
      ? never
      : K
    : Czech[K] extends string
      ? K
      : never;
}[MessageKey];

const forms = (message: Message): string[] => (typeof message === "string" ? [] : Object.keys(message).sort());
const sortedNames = (message: Message): string[] => namesOf(message).sort();
const czech: Readonly<Record<string, Message>> = cs;
const entries = (): [string, Message, Message][] =>
  Object.entries(en).map(([key, message]): [string, Message, Message] => [key, message, czech[key] ?? ""]);

describe("the Czech catalogue", () => {
  it("has every plural form Czech needs, and a sentence where English has one (checked by the type check)", () => {
    const complete: [WithoutForms] extends [never] ? true : false = true;
    const sameShape: [OtherShape] extends [never] ? true : false = true;
    expect(complete && sameShape).toBe(true);
  });

  it("has exactly the keys of the English one, in its order", () => {
    expect(Object.keys(cs)).toEqual(Object.keys(en));
  });

  it("names the same values as English in every message", () => {
    const differ = entries().filter(([, e, c]) => sortedNames(e).join() !== sortedNames(c).join());
    expect(differ.map(([key]) => key)).toEqual([]);
  });

  it("gives each counted message exactly the plural forms of Intl.PluralRules for cs", () => {
    const needed = [...new Intl.PluralRules("cs").resolvedOptions().pluralCategories].sort();
    expect(needed).toEqual(["few", "many", "one", "other"]);
    const differ = entries().filter(([, e, c]) => typeof e !== "string" && forms(c).join() !== needed.join());
    expect(differ.map(([key]) => key)).toEqual([]);
  });

  it("has no empty text", () => {
    const texts = Object.values(czech).flatMap((m) =>
      typeof m === "string" ? [m] : Object.values(m).filter((x): x is string => typeof x === "string"),
    );
    expect(texts.filter((text) => text.trim() === "")).toEqual([]);
  });

  it("chooses the form by the Czech rules and writes numbers the Czech way", () => {
    const files = (count: number): string => translate(cs, "cs", "files.count", { count });
    expect([1, 3, 5, 0, 1.5].map(files)).toEqual(["1 soubor", "3 soubory", "5 souborů", "0 souborů", "1,5 souboru"]);
    expect(files(12345)).toBe(`${new Intl.NumberFormat("cs").format(12345)} souborů`);
  });
});
