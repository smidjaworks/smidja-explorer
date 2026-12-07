// Why with the face that matched (board 146, section 3): an item a face
// found shows the face cut out of the picture beside its evidence.

import { render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { Evidence, ReviewEntry } from "../api";
import { measured } from "../thumbsize";
import { matchedFace } from "./reviewText";
import { WHY_FACE, WhyRows } from "./WhyRows";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const base = { format: "", from: "", text: "" };
const box = { x: 0.25, y: 0.25, w: 0.5, h: 0.5 };
const byFace: Evidence = { ...base, producer: "face_match", score: 0.8, model: "sface", raw: 0.91, face: box };
const byImage: Evidence = { ...base, producer: "classifier", score: 0.5, model: "siglip", rule: "centroid" };

const entry = (evidence: Evidence[], kind: ReviewEntry["kind"] = "suggested"): ReviewEntry => ({
  kind,
  key: "",
  item: 1,
  type: "person",
  name: "",
  score: 0.8,
  disagreed: [],
  candidates: [{ tag: 7, score: 0.8, evidence }],
});

describe("the face that matched", () => {
  it("is the box of the evidence a face gave, and none for an item no face found or a conflict", () => {
    expect(matchedFace(entry([byImage, byFace]))).toEqual(box);
    expect(matchedFace(entry([byImage]))).toBeUndefined();
    expect(matchedFace(entry([byFace], "conflict"))).toBeUndefined();
    expect(matchedFace(entry([{ ...byFace, face: { x: 0, y: 0, w: 0, h: 0 } }]))).toBeUndefined();
  });

  it("is drawn at 72 px beside the evidence, from the file's thumbnail once its shape is known", () => {
    measured("/thumb/260?v=v1&s=l", { width: 800, height: 400 });
    const { container } = render(<WhyRows entry={entry([byFace])} file={{ id: 260, thumbV: "v1" }} />);
    const cut = screen.getByRole("img", { name: "The matched face, cut out of the picture" });
    expect(cut.style.width).toBe(`${WHY_FACE}px`);
    expect(container.querySelector(".ap-cutout img")?.getAttribute("src")).toBe("/thumb/260?v=v1&s=l");
  });

  it("is not drawn for an item no face found", () => {
    const { container } = render(<WhyRows entry={entry([byImage])} file={{ id: 260, thumbV: "v1" }} />);
    expect(container.querySelector(".ap-cutout")).toBeNull();
  });
});
