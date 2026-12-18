// Every key of en.ts is read by some code (the review of 2026-12-02,
// round 5). The test reads the sources as text, finds their string
// literals and the fixed heads of their template literals, and counts a
// key as read when
//   - a literal is the key itself: t("toolbar.back"), a table of keys;
//   - a template starts with a head the key starts with: `lines.name.${kind}`;
//   - a literal that is no key names a family the key is in:
//     segments(modes, "view") reads "view.grid", textFor("tags.kind." + kind)
//     reads "tags.kind.artist".
// A family the scan cannot see is in `families` below, with its reason.

import { describe, expect, it } from "vitest";
import { en } from "./en";

/** The sources of the app, without the tests and the catalogues themselves: another language and the Linux texts hold keys, and read none. */
const sources: Readonly<Record<string, string>> = import.meta.glob<string>(
  ["../**/*.{ts,tsx}", "!../**/*.test.{ts,tsx}", "!../test/**", "!./en.ts", "!./cs.ts", "!./linux/**"],
  { query: "?raw", import: "default", eager: true },
);

/**
 * Families read by code the scan cannot follow, each with why. Keep it
 * short: a key whose name the code writes in full needs no line here.
 */
const families: readonly string[] = [
  // segments(set.thumbQualities, "settings.thumbs.quality") reads "settings.thumbs.quality.80";
  // the head is a key of its own (the label), so it does not count as a family by itself.
  "settings.thumbs.quality.",
  // segments(copies.intervals, "copies.every") reads "copies.every.day"; the head is a key of its own too.
  "copies.every.",
];

/** What a source says in quotes: whole literals, and the heads of templates with a value in them. */
interface Literals {
  whole: string[];
  heads: string[];
}

/** Where the scan is: in code, a comment, a string, or a template (with how deep in `${}` each template is). */
type Mode = "code" | "line" | "block" | "'" | '"' | "`";

/** Reads the literals of one source. Regular expressions are taken as code, which is good enough here. */
function literalsOf(src: string): Literals {
  const out: Literals = { whole: [], heads: [] };
  const braces: number[] = []; // per open `${`, the depth of plain braces inside it
  let mode: Mode = "code";
  let text = "";
  let head = true; // in a template, before its first `${`
  for (let i = 0; i < src.length; i++) {
    const c = src[i] ?? "";
    const next = src[i + 1] ?? "";
    if (mode === "line") {
      if (c === "\n") mode = "code";
    } else if (mode === "block") {
      if (c === "*" && next === "/") [mode, i] = ["code", i + 1];
    } else if (mode === "'" || mode === '"') {
      if (c === "\\") [text, i] = [text + next, i + 1];
      else if (c !== mode) text += c;
      else {
        out.whole.push(text);
        [mode, text] = ["code", ""];
      }
    } else if (mode === "`") {
      if (c === "\\") [text, i] = [text + next, i + 1];
      else if (c === "`") {
        if (head) out.whole.push(text);
        [mode, text] = ["code", ""];
      } else if (c === "$" && next === "{") {
        if (head) out.heads.push(text);
        [mode, head, text, i] = ["code", false, "", i + 1];
        braces.push(0);
      } else if (head) text += c;
    } else {
      [mode, head, i] = codeStep(src, i, braces, mode, head);
    }
  }
  return out;
}

/** One character of code: a comment or a literal starts, or a `${` closes back into its template. */
function codeStep(src: string, i: number, braces: number[], mode: Mode, head: boolean): [Mode, boolean, number] {
  const c = src[i] ?? "";
  const next = src[i + 1] ?? "";
  if (c === "/" && next === "/") return ["line", head, i + 1];
  if (c === "/" && next === "*") return ["block", head, i + 1];
  if (c === "'" || c === '"') return [c, head, i];
  if (c === "`") return ["`", true, i];
  const depth = braces.length - 1;
  if (depth >= 0 && c === "{") braces[depth] = (braces[depth] ?? 0) + 1;
  if (depth >= 0 && c === "}") {
    if (braces[depth] === 0) {
      braces.pop();
      return ["`", false, i]; // the rest of this template is no head
    }
    braces[depth] = (braces[depth] ?? 0) - 1;
  }
  return [mode, head, i];
}

/** The keys of en.ts no source reads. */
function unusedKeys(): string[] {
  const keys = Object.keys(en);
  const known = new Set(keys);
  const whole = new Set<string>();
  const prefixes: string[] = [...families];
  for (const src of Object.values(sources)) {
    const lit = literalsOf(src);
    lit.whole.forEach((w) => whole.add(w));
    prefixes.push(...lit.heads.filter((h) => h.includes(".")));
  }
  for (const w of whole) {
    if (w.endsWith(".")) prefixes.push(w);
    else if (!known.has(w) && /^[a-zA-Z][\w:]*(\.[\w:]+)+$/.test(w)) prefixes.push(`${w}.`);
  }
  return keys.filter((k) => !whole.has(k) && !prefixes.some((p) => k.startsWith(p)));
}

describe("the catalogue", () => {
  it("finds the sources", () => {
    expect(Object.keys(sources).length).toBeGreaterThan(100);
  });

  it("has no key that no code reads", () => {
    expect(unusedKeys()).toEqual([]);
  });
});

describe("literalsOf", () => {
  it("reads literals, the heads of templates, and skips comments", () => {
    const src =
      'const a = t("x.y"); // "not.this"\n/* `nor.this` */ f(`lines.name.${k}`, \'q.r\', `whole`, `${a}.tail`);';
    expect(literalsOf(src)).toEqual({ whole: ["x.y", "q.r", "whole"], heads: ["lines.name.", ""] });
  });

  it("follows braces inside a template's value", () => {
    expect(literalsOf("`a.${f({ b: 1 })}.c` + 'd'")).toEqual({ whole: ["d"], heads: ["a."] });
  });
});
