// The bar of the files picked offers what the menu offers on them (review
// 2026-12-04, D27): Find similar only with images among them, Suggest tags
// while an image similarity model is in use, and Make a sequence named as
// the menu names it.

import { cleanup, fireEvent, render, screen } from "@testing-library/preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import * as api from "../api";
import { none } from "../filter";
import * as filtering from "../filtering";
import { fileRow } from "../test/fakeApi";
import { noFaceScoring } from "../test/fakeModels";
import * as scoring from "../tagscoring";
import { FilesBar } from "./SelectionActions";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The bar over these files, its buttons' names. */
function barOver(ids: readonly number[], sequence = false, moving = false): string[] {
  render(
    <FilesBar
      summary=""
      aria-label="Selection"
      files={ids}
      rows={ids.map(fileRow)}
      onFindSimilar={() => undefined}
      onMakeSequence={sequence ? () => undefined : undefined}
      onCopyPath={() => undefined}
      onClear={() => undefined}
      moving={moving}
    />,
  );
  return screen.getAllByRole("button").map((b) => b.textContent ?? "");
}

describe("the selection bar", () => {
  afterEach(() => {
    scoring.state.value = null;
    filtering.filter.value = none;
  });

  it("offers Find similar only with an image among the files, as the menu", () => {
    expect(barOver([301])).not.toContain("Find similar");
    expect(barOver([101])).toContain("Find similar");
  });

  it("offers Suggest tags while an image similarity model is in use", () => {
    expect(barOver([101])).not.toContain("Suggest tags");
    scoring.state.value = { embedder: "siglip", minExamples: 3, tags: [], faces: noFaceScoring() };
    expect(barOver([101])).toContain("Suggest tags");
  });

  it("leads with Copy to…, Move to… and the bin in the browse grid, then Tags and Find, Clear last (board 169)", () => {
    const names = barOver([101], false, true);
    expect(names.slice(0, 2)).toEqual(["Copy to…", "Move to…"]);
    expect(names[2]).toMatch(/^Move to the recycle bin/); // then why it is greyed
    expect(names.slice(3, 5)).toEqual(["Tags", "Find similar"]);
    expect(names.at(-1)).toBe("Clear");
    cleanup();
    expect(barOver([101])).not.toContain("Move to…");
  });

  it("greys the bin with its reason while deleting is off, in a collection too, where it takes nothing out", () => {
    for (const collection of [0, 1]) {
      filtering.filter.value = { ...none, collection };
      barOver([101], false, true);
      const bin = screen.getByRole("button", { name: "Move to the recycle bin" });
      expect(bin.getAttribute("aria-disabled")).toBe("true");
      expect(bin.getAttribute("title")).toBe("Switched off in Settings");
      fireEvent.click(bin);
      expect(api.removeFromCollection).not.toHaveBeenCalled();
      cleanup();
    }
  });

  it("names Make a sequence as the menu does", () => {
    expect(barOver([101, 102], true)).toContain("Make a sequence of 2");
  });
});
