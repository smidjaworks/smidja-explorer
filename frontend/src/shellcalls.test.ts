// What Windows is asked to do with a file, over a fake API: each call goes
// to Go with what it is for, and a refusal shows as the window's problem.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("the calls to Windows", () => {
  it("open a file, show a file or a folder, and copy paths", async () => {
    const { api } = await freshApi();
    const shell = await import("./shellcalls");
    await expect(shell.openFile(101)).resolves.toBe(true);
    await expect(shell.revealFile(102)).resolves.toBe(true);
    await expect(shell.revealDir(5)).resolves.toBe(true);
    await expect(shell.copyPaths([101, 102], [5])).resolves.toBe(true);
    expect(api.openExternal).toHaveBeenCalledWith(101);
    expect(api.reveal).toHaveBeenCalledWith(102);
    expect(api.revealDir).toHaveBeenCalledWith(5);
    expect(api.copyPaths).toHaveBeenCalledWith([101, 102], [5]);
  });

  it("resolve to false and show why when Windows refuses", async () => {
    const { fake } = await freshApi();
    const shell = await import("./shellcalls");
    const problem = await import("./problem");
    fake.refuse("open_failed");
    await expect(shell.openFile(101)).resolves.toBe(false);
    expect(problem.problem.value?.reason).toBe("open_failed");
  });
});
