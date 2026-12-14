// The tag list's columns by its own width, and the compact set beside the files (board 248).

import { describe, expect, it } from "vitest";
import { columnSet } from "./TagManagerColumns";

describe("the tag list's columns", () => {
  it("are gained by the list's own width, at the narrow and wide breakpoints", () => {
    expect(columnSet(400, false)).toEqual(["name", "files", "suggested"]);
    expect(columnSet(639, false)).toEqual(["name", "files", "suggested"]);
    expect(columnSet(640, false)).toEqual(["name", "kind", "aliases", "files", "suggested"]);
    expect(columnSet(1100, false)).toEqual(["name", "kind", "media", "aliases", "description", "files", "suggested"]);
    expect(columnSet(2000, false)).toEqual(["name", "kind", "media", "aliases", "description", "files", "suggested"]);
  });

  it("are the compact set beside the chosen tag's files, whatever the width", () => {
    expect(columnSet(560, true)).toEqual(["name", "kind", "files", "suggested"]);
    expect(columnSet(1400, true)).toEqual(["name", "kind", "files", "suggested"]);
  });
});
