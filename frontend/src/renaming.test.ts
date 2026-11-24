import { describe, expect, it, vi } from "vitest";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const { endingOf, stemLength } = await import("./renaming");

describe("endings", () => {
  it("is the part from the last dot, with the dot", () => {
    expect(endingOf("sheet.png")).toBe(".png");
    expect(endingOf("sheet.final.JPG")).toBe(".JPG");
    expect(endingOf("sheet")).toBe("");
  });

  it("is nothing for a name that starts with its only dot", () => {
    expect(endingOf(".hidden")).toBe("");
    expect(endingOf(".hidden.txt")).toBe(".txt");
  });

  it("selects a file's name without its ending, and the whole of a folder's", () => {
    const at = { id: 1, parent: 2, where: "entries", place: "" } as const;
    expect(stemLength({ ...at, kind: "file", name: "pose.png" })).toBe(4);
    expect(stemLength({ ...at, kind: "dir", name: "art.2026" })).toBe(8);
  });
});
