import { describe, expect, it } from "vitest";
import { groups, matching, type Row } from "./keyhelp";

const texts = (row: Row): readonly string[] => [row.id, row.id === "address" ? "Ctrl L" : ""];

describe("keyhelp", () => {
  it("keeps every group and row when nothing is searched", () => {
    const found = matching("  ", texts);
    expect(found.map((g) => g.id)).toEqual(groups.map((g) => g.id));
    expect(found.flatMap((g) => g.rows)).toHaveLength(groups.flatMap((g): readonly Row[] => g.rows).length);
  });

  it("finds a row by its key, ignoring case, and leaves out the groups without one", () => {
    expect(matching("ctrl l", texts)).toEqual([{ id: "move", rows: [{ id: "address", keys: ["ctrl+l"] }] }]);
  });

  it("finds nothing for a text no row holds", () => {
    expect(matching("nothing like this", texts)).toEqual([]);
  });
});
