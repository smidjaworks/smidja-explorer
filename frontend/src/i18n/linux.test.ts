// Tests of the Linux texts (ADR 0030): every text of a language that names a
// thing of Windows's has a Linux one, or is in the list below with its
// reason; no Linux text names one; and `t` reads the Linux text on Linux
// and the language's own everywhere else.

import { afterEach, describe, expect, it } from "vitest";
import { defineOverrides, type Catalogue } from "./catalogue";
import { cs } from "./cs";
import { en } from "./en";
import { setLanguage, setSystem, t } from "./index";
import { linuxCs } from "./linux/cs";
import { linuxEn } from "./linux/en";
import type { Message } from "./message";

/**
 * Words that name a thing of Windows's. English: Windows, Explorer (with a
 * capital: "smidja explorer" is the app), the recycle bin, a drive letter,
 * a program's .exe, WebView2, This PC, the Store and the C++ runtime.
 * Czech: the same, with Průzkumník in any case; "koš" alone is Linux's
 * word too, and "tento počítač" is this computer except as the section's
 * name, which ends the text or is followed by "v" ("z položky Tento
 * počítač v cestě").
 */
const windowsWords: Readonly<Record<"en" | "cs", RegExp>> = {
  en: /\bWindows\b|\bExplorer\b|recycle bin|[A-Z]:\\|\.exe\b|WebView2|\b[Tt]his PC\b|Microsoft Stor|Visual C\+\+/,
  cs: /\bWindows\b|Průzkumní|[A-Z]:\\|\.exe\b|WebView2|Tento počítač(?= v |$)|Microsoft Stor|Visual C\+\+/,
};

/** Texts that name a thing of Windows's and need no Linux text, each with why. */
const windowsOnly: Readonly<Record<string, string>> = {
  "ext.run.status.store_alias":
    "Only Windows finds the Store's stand-in of a program (platform/windows sets StoreAlias); no other system reports it.",
};

const texts = (message: Message): string[] =>
  typeof message === "string" ? [message] : Object.values(message).filter((x): x is string => typeof x === "string");
const forms = (message: Message): string => (typeof message === "string" ? "" : Object.keys(message).sort().join());
const names = (catalogue: Partial<Catalogue>): Readonly<Record<string, Message>> => catalogue;

const languages = [
  { code: "en", base: names(en), linux: names(linuxEn) },
  { code: "cs", base: names(cs), linux: names(linuxCs) },
] as const;

describe.each(languages)("the Linux texts of $code", ({ code, base, linux }) => {
  const words = windowsWords[code];
  const naming = Object.keys(base).filter((key) => texts(base[key] ?? "").some((text) => words.test(text)));

  it("give every text that names a thing of Windows's a Linux one, or a reason it has none", () => {
    expect(naming.filter((key) => !(key in linux) && !(key in windowsOnly))).toEqual([]);
  });

  it("keep the reasons to those texts, without a Linux text beside them", () => {
    const stale = Object.keys(windowsOnly).filter((key) => key in linux || !naming.includes(key));
    expect(stale).toEqual([]);
  });

  it("name no thing of Windows's themselves", () => {
    const named = Object.entries(linux).filter(([, message]) => texts(message).some((text) => words.test(text)));
    expect(named.map(([key]) => key)).toEqual([]);
  });

  it("differ from the language's own text and have its plural forms", () => {
    const entries = Object.entries(linux);
    expect(entries.filter(([key, message]) => texts(message).join() === texts(base[key] ?? "").join())).toEqual([]);
    expect(entries.filter(([key, message]) => forms(message) !== forms(base[key] ?? ""))).toEqual([]);
  });
});

describe("the lookup", () => {
  afterEach(() => {
    setSystem("windows");
    setLanguage("en");
  });

  it("reads the Linux text on Linux and the language's own on Windows and any other system", () => {
    setSystem("linux");
    expect(t("action.reveal")).toBe(linuxEn["action.reveal"]);
    expect(t("toolbar.back")).toBe(en["toolbar.back"]);
    setLanguage("cs");
    expect(t("action.reveal")).toBe(linuxCs["action.reveal"]);
    setSystem("windows");
    expect(t("action.reveal")).toBe(cs["action.reveal"]);
    setSystem("other");
    setLanguage("en");
    expect(t("action.reveal")).toBe(en["action.reveal"]);
  });

  it("checks a Linux text as a language's (a test of types)", () => {
    // @ts-expect-error a key the catalogue does not have
    defineOverrides({ "no.such.key": "Text" });
    // @ts-expect-error a value the English text does not name
    defineOverrides({ "error.reveal_failed": "Could not show {path}" });
    // @ts-expect-error a sentence where English has plural forms
    defineOverrides({ "toast.deleted": "Moved files to the trash" });
    expect(true).toBe(true);
  });
});
