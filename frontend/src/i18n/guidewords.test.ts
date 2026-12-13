// The guide's words on screen are the app's (board 142, D6; docs/guide/style.md):
// every bold phrase of an article in docs/guide is a text of the catalogue of
// its language, en.ts for English and cs.ts for Czech, so the guide never
// names a button the app no longer has or calls by another name. A renamed
// button fails here until the guide follows.
//
// A bold phrase is known when it is
//   - a text of the catalogue, as it is: **Confirm sequence**;
//   - a text with its values filled in: **Make a sequence of 4** is
//     "Make a sequence of {count}"; the count of a plural message is a number;
//   - a name the app writes with a value after it, without the value:
//     **Conflicts** is "Conflicts {count}", **In Review** is "In Review: {name}";
//   - a path of such names: **Settings › Folders**.
// The first bold words of a callout (Note, Tip, Caution: its title) are its
// tone, not words on screen, and the blocks in fences are not read.

import { describe, expect, it } from "vitest";
import { cs } from "./cs";
import { en } from "./en";

/** A language's messages: a sentence, or its plural forms. */
type Messages = Readonly<Record<string, string | Readonly<Record<string, string>>>>;

/** The articles of both languages, by path. */
const articles: Readonly<Record<string, string>> = import.meta.glob<string>("../../../docs/guide/{en,cs}/*.md", {
  query: "?raw",
  import: "default",
  eager: true,
});

/** One text of the catalogue; counted when it is a plural form, whose {count} is a number. */
interface Text {
  text: string;
  counted: boolean;
}

const VALUE = /(\{[^}]+\})/;
const NUMBER = "\\d[\\d\\s.,]*";
const CALLOUT = /^>\s*\*\*(Note|Tip|Caution(:[^*]*)?)\*\*\s*$/;

/** Every text of a catalogue, the plural forms each on its own. */
function textsOf(catalogue: Messages): Text[] {
  return Object.values(catalogue).flatMap((m): Text[] =>
    typeof m === "string" ? [{ text: m, counted: false }] : Object.values(m).map((text) => ({ text, counted: true })),
  );
}

const escaped = (s: string): string => s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

/**
 * What a text with values matches once they are filled in, or null for a text too loose to hold anything to:
 * one that starts with a value and has under two words of its own ("{a} and {b}"). A text with under three
 * letters of its own ("{step} / {steps}") takes numbers only.
 */
function patternOf({ text, counted }: Text): RegExp | null {
  const words = text.replace(new RegExp(VALUE, "g"), " ").match(/\p{L}+/gu) ?? [];
  const weak = words.join("").length < 3;
  const countFirst = counted && text.startsWith("{count}");
  if (!weak && text.startsWith("{") && !countFirst && words.length < 2) return null;
  const parts = text.split(VALUE).map((part) => {
    if (!VALUE.test(part)) return escaped(part);
    return weak || (counted && part === "{count}") ? NUMBER : ".+";
  });
  return new RegExp(`^${parts.join("")}$`, "u");
}

/** Whether a catalogue has a phrase, by the rules at the top. */
function knows(catalogue: Messages): (phrase: string) => boolean {
  const plain = new Set<string>();
  const patterns: RegExp[] = [];
  for (const t of textsOf(catalogue)) {
    if (!t.text.includes("{")) {
      plain.add(t.text);
      continue;
    }
    const name = t.text.replace(/:? \{[^}]+\}$/, "");
    if (name !== t.text && !name.includes("{")) plain.add(name);
    const pattern = patternOf(t);
    if (pattern) patterns.push(pattern);
  }
  const one = (name: string): boolean => plain.has(name) || patterns.some((p) => p.test(name));
  return (phrase) => phrase.split(" › ").every(one);
}

/** The bold phrases of an article's body, without its header, its fenced blocks and its callouts' tones. */
function boldOf(article: string): string[] {
  const body = article
    .replace(/\r\n/g, "\n")
    .replace(/^---\n[\s\S]*?\n---\n/, "")
    .replace(/^```[\s\S]*?^```/gm, "");
  return body
    .split("\n")
    .filter((line) => !CALLOUT.test(line))
    .flatMap((line) => [...line.matchAll(/\*\*([^*]+)\*\*/g)].map((m) => m[1] ?? ""));
}

/** The bold phrases of a language's articles that its catalogue lacks, each with its file. */
function unknownIn(lang: string, catalogue: Messages): string[] {
  const known = knows(catalogue);
  return Object.entries(articles)
    .filter(([path]) => path.includes(`/guide/${lang}/`))
    .flatMap(([path, text]) => {
      const file = path.slice(path.lastIndexOf("/") + 1);
      return [...new Set(boldOf(text))]
        .filter((phrase) => !known(phrase))
        .map((phrase) => `${lang}/${file}: ${phrase}`);
    });
}

describe("the guide's bold words", () => {
  it("are read from the articles of both languages", () => {
    const paths = Object.keys(articles);
    const english = paths.filter((p) => p.includes("/guide/en/")).length;
    expect(english).toBeGreaterThan(0);
    expect(paths.length).toBe(2 * english);
  });

  it("are texts of the English catalogue", () => {
    expect(unknownIn("en", en)).toEqual([]);
  });

  it("are texts of the Czech catalogue", () => {
    expect(unknownIn("cs", cs)).toEqual([]);
  });
});

describe("what counts as a text of the catalogue", () => {
  const known = knows({
    confirm: "Confirm sequence",
    settings: "Settings",
    folders: "Folders",
    make: "Make a sequence of {count}",
    conflicts: { one: "Conflicts {count}", other: "Conflicts {count}" },
    inReview: "In Review: {name}",
    files: { one: "{count} file", other: "{count} files" },
    list: "{a} and {b}",
    badge: "{step} / {steps}",
    missing: "{runtime} was not found",
  });

  it("takes a text as it is, and no other", () => {
    expect(known("Confirm sequence")).toBe(true);
    expect(known("Confirm the sequence")).toBe(false);
    expect(known("confirm sequence")).toBe(false);
  });

  it("takes a text with its values filled in", () => {
    expect(known("Make a sequence of 4")).toBe(true);
    expect(known("Node.js was not found")).toBe(true);
    expect(known("2 / 5")).toBe(true);
    expect(known("a / b")).toBe(false);
  });

  it("takes a plural message's count only as a number", () => {
    expect(known("12 files")).toBe(true);
    expect(known("1,200 files")).toBe(true);
    expect(known("Move 3 files")).toBe(false);
  });

  it("takes a name without the value the app writes after it", () => {
    expect(known("Conflicts")).toBe(true);
    expect(known("Conflicts 2")).toBe(true);
    expect(known("In Review")).toBe(true);
    expect(known("Make a sequence")).toBe(false);
  });

  it("takes a path of names, each known", () => {
    expect(known("Settings › Folders")).toBe(true);
    expect(known("Settings › Colours")).toBe(false);
  });

  it("holds nothing to a text that is only values and a word", () => {
    expect(known("Data and thumbnails")).toBe(false);
  });

  it("leaves out a callout's tone and the fenced blocks", () => {
    const article = [
      "---",
      "id: guide.sample",
      "---",
      "",
      "Press **Confirm sequence**.",
      "",
      "> **Caution: your answers are remembered**",
      "> After **Not a sequence**, they are never suggested again.",
      "",
      "```props",
      "**Not read**: a value",
      "```",
    ].join("\n");
    expect(boldOf(article)).toEqual(["Confirm sequence", "Not a sequence"]);
  });
});
