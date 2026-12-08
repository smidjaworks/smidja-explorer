import { describe, expect, it, vi } from "vitest";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("the Not in the library banner closed for a folder (board 168)", () => {
  it("hides it at once for that folder alone, keeps it, and shows it again", async () => {
    const { api } = await startedApp();
    const banner = await import("./notinlibrary");
    expect(banner.isHidden("C:\\Downloads")).toBe(false);
    await banner.hide("C:\\Downloads");
    await banner.hide("C:\\Downloads");
    expect(banner.isHidden("C:\\Downloads")).toBe(true);
    expect(banner.isHidden("C:\\Desktop")).toBe(false);
    expect(api.saveNotInLibraryHidden).toHaveBeenCalledTimes(1);
    expect(api.saveNotInLibraryHidden).toHaveBeenLastCalledWith(["C:\\Downloads"]);
    await banner.showAgain("C:\\Downloads");
    expect(banner.hiddenFolders()).toEqual([]);
    expect(api.saveNotInLibraryHidden).toHaveBeenLastCalledWith([]);
  });
});
