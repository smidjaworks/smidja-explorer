// What the description model's work says (boards 91 to 93): its chips, its
// Why lines and its lines of Found from; its two lines of the Queue; the
// toasts of Suggest tags; about how long, in words.

import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Evidence, ReviewEntry, Tag } from "../api";
import { describerOf, fromChecked, fromNamesRead, isFoundFrom } from "../foundfrom";
import { names, shorts } from "../modelnames";
import { vocabulary } from "../tagging";
import { lineOf } from "../test/fakeApi";
import { failKey } from "../queuelines";
import { cardDetail, cardName, nowText, stateText, stepText } from "./linesText";
import { sentence } from "./Notice";
import { whyRows } from "./reviewText";
import { evidenceSource, foundFromOptions } from "./sourceText";
import { aboutText } from "./workText";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const QWEN = "qwen3.5-2b";

const tag = (id: number, name: string): Tag => ({
  id,
  name,
  type: "general",
  series: [],
  characters: 0,
  otherNames: [],
  count: 0,
  suggested: 0,
  description: "",
  media: "any",
  byFace: false,
  foundByFace: 0,
  builtin: "",
  links: [],
  aliases: [],
});

const piece = (more: Partial<Evidence>): Evidence => ({
  producer: "matcher",
  format: "",
  from: "",
  text: "",
  score: 0.6,
  model: QWEN,
  ...more,
});

beforeEach(() => {
  names.value = new Map([[QWEN, "Qwen3.5 2B"]]);
  shorts.value = new Map([[QWEN, "Qwen3.5-2B"]]);
  vocabulary.value = [tag(7, "rim light")];
});

describe("the description model in review (board 92)", () => {
  it("is one source, the book, by what it did", () => {
    const checked = evidenceSource(piece({}), 7);
    expect([checked.source, checked.label, checked.detail, checked.score]).toEqual([
      "caption",
      "Description model (Qwen3.5-2B)",
      "checked",
      "60%",
    ]);
    const read = evidenceSource(
      piece({ producer: "resolver", text: "rim_lighting", source: "sidecar", format: "txt" }),
      7,
    );
    expect([read.source, read.detail]).toEqual(["caption", "new name read"]);
    expect(read.title).toBe('Qwen3.5-2B read "rim_lighting", a tag of the .txt sidecar, as rim light · 60%');
  });

  it("says in its Why lines what it looked at and what it read", () => {
    const entry: ReviewEntry = {
      kind: "suggested",
      key: ",7,",
      item: 1,
      type: "general",
      name: "",
      score: 0.6,
      disagreed: [],
      candidates: [
        {
          tag: 7,
          score: 0.6,
          evidence: [piece({}), piece({ producer: "resolver", text: "rim_lighting", source: "filename" })],
        },
      ],
    };
    expect(whyRows(entry).slice(0, 2)).toEqual([
      {
        label: "Description model",
        value: "Qwen3.5-2B looked at the picture with the tag's description and saw it · 60%",
      },
      { label: "New name read", value: 'Qwen3.5-2B read "rim_lighting", a name in the file name, as rim light · 60%' },
    ]);
  });

  it("has two lines of Found from, in a part of their own, kept while chosen", () => {
    const sources = { taggers: [], embedder: "", describer: QWEN, recogniser: "" };
    const got = foundFromOptions(sources, "").slice(-2);
    expect(got).toEqual([
      { value: "matcher:qwen3.5-2b", label: "Description model (Qwen3.5-2B): checked", divided: true },
      { value: "resolver:qwen3.5-2b", label: "Description model (Qwen3.5-2B): new names read" },
    ]);
    const kept = foundFromOptions({ ...sources, describer: "" }, fromNamesRead(QWEN)).map((o) => o.value);
    expect(kept).toContain("resolver:qwen3.5-2b");
    expect(foundFromOptions({ ...sources, describer: "" }, "").map((o) => o.value)).not.toContain(fromChecked(QWEN));
  });

  it("reads its codes of Found from", () => {
    expect(isFoundFrom("matcher:m")).toBe(true);
    expect(isFoundFrom("resolver:m")).toBe(true);
    expect(isFoundFrom("matcher:")).toBe(false);
    expect(describerOf(fromChecked("m"))).toBe("m");
    expect(describerOf("tagger:m")).toBe("");
  });
});

describe("the description model's lines of the Queue (board 93)", () => {
  it("names the cards and their failures", () => {
    const match = lineOf({ kind: "match", model: QWEN, role: "captioner:image" });
    expect(cardName(match)).toBe("Suggesting tags");
    expect(cardDetail(match)).toBe("Qwen3.5 2B");
    expect(cardName(lineOf({ kind: "resolve", model: QWEN }))).toBe("New names");
    expect(failKey(match)).toBe("match:qwen3.5-2b");
    expect(stepText("match:qwen3.5-2b")).toBe("Suggesting tags");
    expect(stepText("resolve:qwen3.5-2b")).toBe("New names");
  });

  it("says what asked for the checks, and nothing asked while the switch is off", () => {
    const now = (code: string, path: string, count: number): string | null =>
      nowText(lineOf({ kind: "match", state: "working", now: { code, path, count, model: "" } }));
    expect(now("picked", "", 24)).toBe("Suggest tags on the 24 files you picked");
    expect(now("tag", "rim light", 214)).toBe('Find images for "rim light": its best 214');
    expect(now("library", "", 37)).toBe("The whole library, as nothing else waits · 37 described tags");
    expect(stateText(lineOf({ kind: "match", reason: "not_asked" }))).toBe("Nothing asked");
  });
});

describe("the words of Suggest tags (board 91)", () => {
  it("says what the run did, and how the checks went", () => {
    expect(sentence({ kind: "suggested", end: "checking", count: 24, checks: 18 })).toBe(
      "Tags suggested for 24 files. The description model looks at 18 of them next.",
    );
    expect(sentence({ kind: "suggested", end: "noModel", count: 3, checks: 0 })).toMatch(
      /^Tags suggested for 3 files by/,
    );
    expect(sentence({ kind: "checked", count: 18, failed: 0 })).toBe(
      "The description model looked at 18 pictures for tags",
    );
    expect(sentence({ kind: "checked", count: 18, failed: 2 })).toBe(
      "The description model looked at 18 pictures for tags; 2 could not be read",
    );
  });

  it("says about how long, never in seconds", () => {
    expect(aboutText(20)).toBe("under a minute");
    expect(aboutText(60)).toBe("about 1 minute");
    expect(aboutText(15 * 60)).toBe("about 15 minutes");
    expect(aboutText(2 * 3600)).toBe("about 2 hours");
    expect(aboutText(2 * 3600 + 25 * 60)).toBe("about 2 hours 25 minutes");
  });
});
