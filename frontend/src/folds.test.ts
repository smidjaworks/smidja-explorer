import { describe, expect, it, vi } from "vitest";
import { toggled } from "./folds";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("the folds of the sidebar", () => {
  it("folds an open heading and opens a folded one", () => {
    expect(toggled([], "pins")).toEqual(["pins"]);
    expect(toggled(["pins", "pc"], "pins")).toEqual(["pc"]);
  });

  it("shows a fold at once and keeps it", async () => {
    const { api } = await startedApp();
    const folds = await import("./folds");
    expect(folds.isFolded("library")).toBe(false);
    await folds.toggle("library");
    expect(folds.isFolded("library")).toBe(true);
    expect(api.saveFolded).toHaveBeenCalledWith(["library"]);
  });
});
