import { describe, expect, it } from "vitest";
import { allGroups, groups, isToolGroup, matching, stepGroup, toolGroups, type Row } from "./keyhelp";

const texts = (row: Row): readonly string[] => [row.id, row.id === "address" ? "Ctrl L" : ""];
const every = [...groups, ...toolGroups];

describe("keyhelp", () => {
  it("keeps every group and row when nothing is searched", () => {
    const found = matching("  ", texts);
    expect(found.map((g) => g.id)).toEqual(every.map((g) => g.id));
    expect(found.flatMap((g) => g.rows)).toHaveLength(every.flatMap((g): readonly Row[] => g.rows).length);
  });

  it("lists every tool's keys from the registry, a label's keys on one row", () => {
    const dupes = toolGroups.find((g) => g.id === "dupes");
    const choose = dupes?.rows.find((r) => r.label === "dupes.keys.choose");
    expect(choose?.keys).toEqual(["ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown"]);
    expect(dupes?.rows.find((r) => r.label === "dupes.keys.keep")?.keys).toEqual(["d"]);
    expect(toolGroups.map((g) => g.id)).toContain("review");
    expect(toolGroups.find((g) => g.id === "review")?.rows.some((r) => r.keys.includes("1"))).toBe(true);
  });

  it("finds a row by its key, ignoring case, and leaves out the groups without one", () => {
    expect(matching("ctrl l", texts)).toEqual([{ id: "move", rows: [{ id: "address", keys: ["ctrl+l"] }] }]);
  });

  it("finds nothing for a text no row holds", () => {
    expect(matching("nothing like this", texts)).toEqual([]);
  });
});

describe("keyhelp's list of groups (board 216)", () => {
  it("lists the board's groups, then the tools', and steps through them, staying at either end", () => {
    expect(allGroups.map((g) => g.id)).toEqual(every.map((g) => g.id));
    expect(isToolGroup("viewer")).toBe(false);
    expect(isToolGroup("review")).toBe(true);
    expect(stepGroup("move", -1)).toBe("move");
    expect(stepGroup("move", 1)).toBe("tabs");
    const last = allGroups[allGroups.length - 1]?.id ?? "move";
    expect(stepGroup(last, 1)).toBe(last);
  });
});
