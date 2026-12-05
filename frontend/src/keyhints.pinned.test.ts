// Pins the key hints as the catalogue wrote them before they were formatted
// from the bindings (commands.ts): every key.* text but the names of keys,
// in English and Czech. The list is a file; a hint that changes shows as a
// difference.

import { describe, expect, it } from "vitest";
import { languages, setLanguage, t, type Language, type MessageKey } from "./i18n";
import { en } from "./i18n/en";

/** The hints the list names: every key.* of the catalogue as it was, but the names of keys. */
const hintKeys = (): MessageKey[] =>
  Object.keys(en)
    .filter((k): k is MessageKey => Object.hasOwn(en, k))
    .filter((k) => k.startsWith("key.") && !k.startsWith("key.name."));

/** The text of a hint in the language set. */
const textOf = (key: MessageKey): string => (typeof en[key] === "string" ? t(key as "key.cut") : "");

/** The list: one line per hint and language. */
function listed(): string {
  const lines: string[] = [];
  for (const language of languages) {
    setLanguage(language as Language);
    for (const key of hintKeys()) lines.push(`${key}\t${language}\t${textOf(key)}`);
  }
  setLanguage("en");
  return `${lines.join("\n")}\n`;
}

describe("the key hints", () => {
  it("are those pinned before the registry", async () => {
    await expect(listed()).toMatchFileSnapshot("./test/pinned/hints.txt");
  });
});
