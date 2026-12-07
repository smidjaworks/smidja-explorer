// The words of a suggestion's sources and of Found from (board 60), from
// the evidence Go sends.

import { beforeEach, describe, expect, it } from "vitest";
import type { Evidence } from "../api";
import { fromTagger, isFoundFrom, taggerOf } from "../foundfrom";
import { names, shorts } from "../modelnames";
import { evidenceSource, evidenceSources, foundFromOptions, producerSources } from "./sourceText";
import { reviewFiles } from "../test/fakeReview";

const piece = (more: Partial<Evidence>): Evidence => ({
  producer: "sidecar",
  format: "",
  from: "",
  text: "raiden_shogun",
  score: 0.8,
  ...more,
});

/** A chip in the board's words: source, label, detail, score. */
const words = (e: Evidence): string[] => {
  const s = evidenceSource(e);
  return [s.source, s.label, s.detail, s.score];
};

describe("the sources of a suggestion", () => {
  beforeEach(() => {
    names.value = new Map([
      ["pixai-v0.9", "PixAI tagger v0.9"],
      ["siglip2-v1", "SigLIP 2 so400m/16, 384 px"],
    ]);
    shorts.value = new Map([
      ["pixai-v0.9", "PixAI v0.9"],
      ["siglip2-v1", "SigLIP 2"],
    ]);
  });

  it("says the pictures' descriptions as Its description, by its words or as read by the text model (board 111)", () => {
    shorts.value = new Map([["qwen3-embedding", "Qwen3-Embedding-0.6B"]]);
    const words1 = piece({ producer: "caption_match", from: "words", text: "", score: 0.5 });
    expect(words(words1)).toEqual(["caption", "Its description", "its words", "50%"]);
    expect(evidenceSource(words1).title).toBe("Its description has the tag's words · 50%");
    const read = piece({ producer: "caption_match", from: "reads_like", model: "qwen3-embedding", score: 0.4 });
    expect(words(read)).toEqual(["caption", "Its description", "reads like the tag", "40%"]);
    expect(evidenceSource(read).title).toBe("Its description reads like the tag's to Qwen3-Embedding-0.6B · 40%");
    expect(isFoundFrom("caption_match")).toBe(true);
  });

  it("says each producer as the board's table does", () => {
    expect(words(piece({ producer: "filename", score: 0.5 }))).toEqual(["filename", "File name", "", "50%"]);
    expect(words(piece({ producer: "filename", from: "artist", score: 0.7 }))).toEqual([
      "filename",
      "File name",
      "artist",
      "70%",
    ]);
    expect(words(piece({ producer: "embedded_metadata", from: "keyword" }))).toEqual([
      "metadata",
      "Metadata",
      "keyword",
      "80%",
    ]);
    expect(words(piece({ producer: "sidecar", format: "txt" }))).toEqual(["sidecar", "Sidecar .txt", "", "80%"]);
    expect(words(piece({ producer: "origin", score: 0.9 }))).toEqual(["origin", "Download record", "", "90%"]);
    expect(words(piece({ producer: "tagger", model: "pixai-v0.9", raw: 0.84, score: 0.76 }))).toEqual([
      "tagger",
      "Tagger",
      "PixAI v0.9",
      "76%",
    ]);
    expect(
      words(piece({ producer: "classifier", model: "siglip2-v1", rule: "phrase", raw: 0.14, score: 0.55 })),
    ).toEqual(["description", "Image model (SigLIP 2)", "description", "55%"]);
    expect(
      words(piece({ producer: "classifier", model: "siglip2-v1", rule: "centroid", raw: 0.91, score: 0.88 })),
    ).toEqual(["examples", "Image model (SigLIP 2)", "your examples", "88%"]);
  });

  it("calls a model by its short name on the chip, its whole name in the tooltip, one score in both (board 60)", () => {
    const tagger = evidenceSource(piece({ producer: "tagger", model: "pixai-v0.9", raw: 0.84, score: 0.76 }));
    expect([tagger.detail, tagger.score, tagger.title]).toEqual([
      "PixAI v0.9",
      "76%",
      "PixAI tagger v0.9 read raiden_shogun: 76%",
    ]);
    const described = evidenceSource(
      piece({ producer: "classifier", model: "siglip2-v1", rule: "phrase", raw: 0.14, score: 0.55 }),
    );
    expect([described.label, described.score, described.title]).toEqual([
      "Image model (SigLIP 2)",
      "55%",
      "SigLIP 2 so400m/16, 384 px, description: 55%",
    ]);
    shorts.value = new Map();
    expect(evidenceSource(piece({ producer: "tagger", model: "pixai-v0.9" })).detail).toBe("PixAI tagger v0.9");
  });

  it("gives each chip its Why line as the tooltip", () => {
    expect(evidenceSource(piece({ producer: "sidecar", format: "txt" })).title).toBe(
      "Sidecar .txt: raiden_shogun · 80%",
    );
    const rule = piece({ producer: "classifier", model: "siglip2-v1", rule: "linear", positives: 14, negatives: 3 });
    expect(evidenceSource(rule).title).toBe("SigLIP 2 so400m/16, 384 px, your examples: 80%");
  });

  it("shows one source once, the surest first", () => {
    const got = evidenceSources([
      piece({ producer: "filename", score: 0.5 }),
      piece({ producer: "tagger", model: "pixai-v0.9", raw: 0.9, score: 0.8 }),
      piece({ producer: "filename", score: 0.6 }),
    ]);
    expect(got.map((s) => [s.label, s.score])).toEqual([
      ["Tagger", "80%"],
      ["File name", "60%"],
    ]);
  });

  it("names the producers behind a group's files, the most files first", () => {
    const files = [...reviewFiles([1, 2], 0.8, ["classifier", "sidecar"]), ...reviewFiles([3], 0.8, ["sidecar"])];
    expect(producerSources(files).map((s) => [s.label, s.title])).toEqual([
      ["Sidecar", "On 3 files"],
      ["Image model", "On 2 files"],
    ]);
  });
});

describe("Found from", () => {
  beforeEach(() => {
    names.value = new Map([
      ["pixai-v0.9", "PixAI tagger v0.9"],
      ["wd-eva02", "WD EVA02-Large tagger v3"],
      ["siglip2-v1", "SigLIP 2 so400m/16, 384 px"],
    ]);
    shorts.value = new Map([
      ["pixai-v0.9", "PixAI v0.9"],
      ["wd-eva02", "WD EVA02"],
      ["siglip2-v1", "SigLIP 2"],
    ]);
  });

  it("has a line per tagger and the image model's two rules, in parts", () => {
    const got = foundFromOptions(
      { taggers: ["pixai-v0.9", "wd-eva02"], embedder: "siglip2-v1", describer: "", recogniser: "" },
      "",
    );
    expect(got.map((o) => [o.value, o.label, o.divided === true])).toEqual([
      ["", "Any source", false],
      ["filename", "File name", true],
      ["keyword", "Metadata", false],
      ["sidecar", "Sidecar", false],
      ["download", "Download record", false],
      ["tagger:pixai-v0.9", "Tagger: PixAI v0.9", true],
      ["tagger:wd-eva02", "Tagger: WD EVA02", false],
      ["description", "Image model (SigLIP 2): description", true],
      ["examples", "Image model (SigLIP 2): your examples", false],
      ["caption_match", "Its description", true],
    ]);
  });

  it("keeps the line of a chosen tagger no longer counted, and has no rules without an image model; Its description always", () => {
    const got = foundFromOptions({ taggers: [], embedder: "", describer: "", recogniser: "" }, "tagger:wd-eva02").map(
      (o) => o.value,
    );
    expect(got).toEqual(["", "filename", "keyword", "sidecar", "download", "tagger:wd-eva02", "caption_match"]);
  });

  it("has the face model's line while a recogniser is in use or the line is chosen, and its chip and Why line (ADR 0065)", () => {
    shorts.value = new Map([["sface-2021dec", "SFace"]]);
    const none = { taggers: [], embedder: "", describer: "", recogniser: "" };
    const got = foundFromOptions({ ...none, recogniser: "sface-2021dec" }, "").at(-1);
    expect([got?.value, got?.label]).toEqual(["face", "Face model (SFace): your example faces"]);
    expect(foundFromOptions(none, "face").map((o) => o.value)).toContain("face");
    expect(foundFromOptions(none, "").map((o) => o.value)).not.toContain("face");
    expect(isFoundFrom("face")).toBe(true);
    const face = piece({
      producer: "face_match",
      model: "sface-2021dec",
      rule: "centroid",
      positives: 6,
      negatives: 2,
      text: "",
    });
    expect(words(face)).toEqual(["examples", "Face model (SFace)", "your example faces", "80%"]);
    expect(evidenceSource(face).title).toBe("sface-2021dec, your example faces: 80%");
  });

  it("reads and writes the code of a tagger", () => {
    expect(fromTagger("pixai-v0.9")).toBe("tagger:pixai-v0.9");
    expect(taggerOf("tagger:pixai-v0.9")).toBe("pixai-v0.9");
    expect(taggerOf("tagger")).toBe("");
    expect(isFoundFrom("tagger:pixai-v0.9")).toBe(true);
    expect(isFoundFrom("description")).toBe(true);
    expect(isFoundFrom("tagger:")).toBe(false);
    expect(isFoundFrom("nonsense")).toBe(false);
  });
});
