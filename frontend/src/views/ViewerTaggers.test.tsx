// A new name a tagger gave (board 39): "No tag has the name X.", the model
// by its catalogue name and score, the kind as it reads in a sentence, the
// series it proposes, and "Create it".

import { render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { ReviewEntry } from "../api";
import { freshApi } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** A new name from the tagger, of a kind, with the series it proposes. */
function newName(type: string, series: readonly string[]): ReviewEntry {
  const piece = { producer: "tagger", format: "", from: "", text: "", score: 0.84, model: "pixai-v0.9", raw: 0.84 };
  return {
    kind: "unresolved",
    key: "cartethyia",
    item: 0,
    type,
    name: "cartethyia",
    score: 0.84,
    series,
    candidates: [{ tag: 0, score: 0.84, evidence: [piece] }],
    disagreed: [],
  };
}

describe("a tagger's new name", () => {
  it("names the model and the kind in a sentence, with the series", async () => {
    await freshApi();
    const names = await import("../modelnames");
    await vi.waitFor(() => expect(names.nameOf("pixai-v0.9")).toBe("PixAI tagger v0.9"));
    const { TaggerName } = await import("./ViewerTaggers");
    render(<TaggerName entry={newName("character", ["wuthering waves"])} />);
    expect(screen.getByText("No tag has the name cartethyia.")).toBeTruthy();
    expect(
      screen.getByText("PixAI tagger v0.9, 84%: a character, of the series wuthering waves.", { exact: false }),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Create it" })).toBeTruthy();
  });

  it("says a general tag, not its heading", async () => {
    await freshApi();
    const { TaggerName } = await import("./ViewerTaggers");
    render(<TaggerName entry={newName("general", [])} />);
    expect(screen.getByText(/: a general tag\.$/)).toBeTruthy();
  });
});
