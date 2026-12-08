// segments: each value labelled by the catalogue's text under the prefix.

import { describe, expect, it } from "vitest";
import { segments } from "./segments";

describe("segments", () => {
  it("labels each value with its text, in order", () => {
    expect(segments(["grid", "list"], "view")).toEqual([
      { value: "grid", label: "Grid" },
      { value: "list", label: "List" },
    ]);
  });

  it("does not compile for a value the catalogue has no text for, and labels it by its key", () => {
    // @ts-expect-error: view.nope is no key of the catalogue
    expect(segments(["nope"], "view")).toEqual([{ value: "nope", label: "nope" }]);
  });
});
