// Pins the key hints as the catalogue wrote them before they were formatted
// from the bindings (commands.ts): every key.* text there was but the names
// of keys, in English and Czech, by the key it had in the catalogue. Those
// the catalogue no longer has are written from the registry now, by the
// rows of the key help and the commands below; the list is a file, and a
// hint that changes shows as a difference.

import { describe, expect, it } from "vitest";
import { hintOf } from "./commandtext";
import { languages, setLanguage, textFor } from "./i18n";
import { en } from "./i18n/en";
import { groups, type HelpRow } from "./keyhelp";
import { keysOf } from "./views/KeysHelp";

/** The hints that were no row of the help, by their old key: the command each was written beside. */
const beside: Readonly<Record<string, () => string | undefined>> = {
  "key.cut": () => hintOf("browser", "cut"),
  "key.copy": () => hintOf("browser", "copy"),
  "key.paste": () => hintOf("browser", "paste"),
  "key.pinUp": () => hintOf("pin", "up"),
  "key.pinDown": () => hintOf("pin", "down"),
  "key.why": () => hintOf("lookalikes", "why"),
};

/** Every hint now, by its old key: the rows of the help, the commands above, and what the catalogue still says itself. */
function hints(): Map<string, () => string | undefined> {
  const all = new Map<string, () => string | undefined>(Object.entries(beside));
  const rows = groups.flatMap((g): readonly HelpRow[] => g.rows);
  for (const row of rows) all.set(`key.${row.id}`, () => keysOf(row));
  const said = Object.keys(en).filter((k) => k.startsWith("key.") && !k.startsWith("key.name.") && k !== "key.list");
  for (const key of said) if (!all.has(key)) all.set(key, () => textFor(key));
  return all;
}

/** The list: one line per hint and language, in the order of the letters. */
function listed(): string {
  const lines: string[] = [];
  for (const language of languages) {
    setLanguage(language);
    for (const [key, text] of hints()) lines.push(`${key}\t${language}\t${text() ?? ""}`);
  }
  setLanguage("en");
  return `${lines.sort().join("\n")}\n`;
}

describe("the key hints", () => {
  it("are those pinned before the registry", async () => {
    await expect(listed()).toMatchFileSnapshot("./test/pinned/hints.txt");
  });
});
