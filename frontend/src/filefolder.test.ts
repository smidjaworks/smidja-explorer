// The folder a file is in, over a fake API: what stands in for it when Go cannot say.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** The module and the window's problem over a new fake disk. */
async function fresh() {
  const { api } = await freshApi();
  const folder = await import("./filefolder");
  const { problem } = await import("./problem");
  return { api, folder, problem };
}

describe("the folder a file is in", () => {
  it("is the whole library for a search, without a word, when it cannot be read", async () => {
    const { api, folder, problem } = await fresh();
    api.similarFolder.mockResolvedValueOnce({ dir: 4, name: "Pictures" });
    expect(await folder.similarFolderOf(101)).toEqual({ dir: 4, name: "Pictures" });
    api.similarFolder.mockRejectedValueOnce(new Error("disk gone"));
    expect(await folder.similarFolderOf(101)).toEqual({ dir: 0, name: "" });
    expect(problem.value).toBeNull();
  });

  it("is no path, and the window's problem, when it cannot be read", async () => {
    const { api, folder, problem } = await fresh();
    const { path } = await api.detail(101);
    expect(path.startsWith(await folder.folderPathOf(101))).toBe(true);
    expect(await folder.folderPathOf(101)).not.toBe("");
    api.detail.mockRejectedValueOnce(new Error("disk gone"));
    expect(await folder.folderPathOf(101)).toBe("");
    expect(problem.value?.message).toBe("disk gone");
  });
});
