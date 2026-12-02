// "Taggers on this file" (boards 39 and 48): closed at first, the choice
// kept with the panel's folds, the banner for a missing photo tagger outside
// the fold. A new name a tagger gave (board 39): "No tag has the name X.",
// the model by its catalogue name and score, the kind as it reads in a
// sentence, the series it proposes, and "Create it".

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { ModelOnFile, ReviewEntry } from "../api";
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

const model = (role: string, state: string): ModelOnFile => ({
  role,
  model: "",
  state,
  readMs: 0,
  tags: 0,
  why: "",
  folder: "",
  score: 0,
  min: 0,
  held: "",
});

describe("the taggers on a file", () => {
  it("are folded at first, open on the heading, and the choice is kept", async () => {
    const { api } = await freshApi();
    const fm = await import("../filemodels");
    const sugg = await import("../suggestions");
    const { ViewerTaggers } = await import("./ViewerTaggers");
    sugg.inLibrary.value = true;
    fm.shown.value = { file: 7, models: [model("tagger:image", "failed"), model("tagger:image:photo", "not_present")] };
    render(<ViewerTaggers id={7} />);
    expect(screen.queryByText("Could not read it")).toBeNull();
    expect(screen.getByRole("button", { name: "Open Models" })).toBeTruthy(); // the banner stays outside the fold
    fireEvent.click(screen.getByRole("button", { name: "Taggers on this file" }));
    expect(await screen.findByText("Could not read it")).toBeTruthy();
    expect(api.savePanel).toHaveBeenLastCalledWith(expect.objectContaining({ taggers: true }));
  });
});

describe("a tagger's new name", () => {
  it("names the model and the kind in a sentence, with the series", async () => {
    await freshApi();
    const names = await import("../modelnames");
    await vi.waitFor(() => expect(names.nameOf("pixai-v0.9")).toBe("PixAI tagger v0.9"));
    const { TaggerName } = await import("./ViewerTaggers");
    render(<TaggerName entry={newName("character", ["wuthering waves"])} />);
    expect(screen.getByText("No tag has the name cartethyia.")).toBeTruthy();
    expect(screen.getByText(/^PixAI tagger v0\.9 read .*: a character, of the series wuthering waves\.$/)).toBeTruthy();
    expect(screen.getByRole("button", { name: "Create it" })).toBeTruthy();
  });

  it("says a general tag, not its heading", async () => {
    await freshApi();
    const { TaggerName } = await import("./ViewerTaggers");
    render(<TaggerName entry={newName("general", [])} />);
    expect(screen.getByText(/: a general tag\.$/)).toBeTruthy();
  });
});
