// "Taggers on this file" (boards 39, 48 and 88): closed at first, the
// choice kept with the panel's folds, a missing photo tagger a row inside
// the fold and no card in the panel. A new name a tagger gave (board 39): "No tag has the name X.",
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

const model = (role: string, state: string, over: Partial<ModelOnFile> = {}): ModelOnFile => ({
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
  ...over,
});

describe("the taggers on a file", () => {
  it("are folded at first, open on the heading, and the choice is kept", async () => {
    const { api } = await freshApi();
    const fm = await import("../filemodels");
    const sugg = await import("../suggestions");
    const { ViewerTaggers } = await import("./ViewerTaggers");
    sugg.inLibrary.value = true;
    const photo = model("tagger:image:photo", "not_present", { why: "score", score: 0.84, min: 0.5 });
    fm.shown.value = { file: 7, models: [model("tagger:image", "failed"), photo] };
    render(<ViewerTaggers id={7} />);
    expect(screen.queryByText("Could not read it")).toBeNull();
    expect(screen.queryByRole("button", { name: "Open Models" })).toBeNull(); // no card in the panel (board 88)
    expect(screen.queryByText(/main tagger/)).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Taggers on this file" }));
    expect(await screen.findByText("Could not read it")).toBeTruthy();
    expect(
      screen.getByText("Not installed: this photo has the main tagger's tags only. Models offers it."),
    ).toBeTruthy();
    expect(api.savePanel).toHaveBeenLastCalledWith(expect.objectContaining({ taggers: true }));
  });

  it("says only Not installed for a file the photo tagger would not read", async () => {
    await freshApi();
    const fm = await import("../filemodels");
    const meta = await import("../metadata");
    const sugg = await import("../suggestions");
    const { ViewerTaggers } = await import("./ViewerTaggers");
    sugg.inLibrary.value = true;
    meta.takePanel({ ...meta.panel.value, taggers: true });
    const drawing = model("tagger:image:photo", "not_present", { why: "score", score: 0.12, min: 0.5 });
    fm.shown.value = { file: 7, models: [drawing] };
    render(<ViewerTaggers id={7} />);
    expect(screen.getByText("Photo tagger")).toBeTruthy();
    expect(screen.getByText("Not installed")).toBeTruthy();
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

  it("says a person and a meta tag as such, not as a general tag", async () => {
    await freshApi();
    const { TaggerName } = await import("./ViewerTaggers");
    render(
      <>
        <TaggerName entry={newName("person", [])} />
        <TaggerName entry={newName("meta", [])} />
      </>,
    );
    expect(screen.getByText(/: a person\.$/)).toBeTruthy();
    expect(screen.getByText(/: a meta tag\.$/)).toBeTruthy();
  });
});
