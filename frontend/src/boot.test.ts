// What the app reads once, over a fake API: the boot information, the top
// of the tree, and the worker's state, which follows the newer revision.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("the start", () => {
  it("reads the boot information and the top of the tree, then opens what is shown first", async () => {
    await freshApi();
    const boot = await import("./boot");
    const first = vi.fn();
    const info = await boot.start(first);
    expect(info).not.toBeNull();
    expect(boot.info.value).toBe(info);
    await vi.waitFor(() => expect(first).toHaveBeenCalledWith(info));
    expect(boot.roots().map((d) => d.name)).toEqual(["Pictures", "Downloads", "C:", "D:"]);
    expect(boot.startDir()?.name).toBe("Pictures");
    expect(boot.worker.value).toEqual(info?.worker);
  });

  it("has no top of the tree before it is read", async () => {
    await freshApi();
    const boot = await import("./boot");
    expect(boot.roots()).toEqual([]);
    expect(boot.startDir()).toBeUndefined();
  });

  it("resolves to null and shows why when Boot fails; what is shown first still opens", async () => {
    const { api } = await freshApi();
    const boot = await import("./boot");
    const problem = await import("./problem");
    api.boot.mockRejectedValueOnce(new Error("no boot"));
    const first = vi.fn();
    await expect(boot.start(first)).resolves.toBeNull();
    expect(boot.info.value).toBeNull();
    expect(problem.problem.value?.message).toBe("no boot");
    await vi.waitFor(() => expect(first).toHaveBeenCalledWith(null));
  });

  it("follows the worker's events, the newer revision only", async () => {
    const { fake } = await freshApi();
    const boot = await import("./boot");
    await boot.start(() => undefined);
    const before = boot.worker.value;
    fake.workerState("failed");
    expect(boot.worker.value?.state).toBe("failed");
    expect(boot.worker.value?.rev).toBeGreaterThan(before?.rev ?? 0);
  });

  it("reads the top of the tree again", async () => {
    const { api } = await freshApi();
    const boot = await import("./boot");
    await boot.reloadRoots();
    expect(api.roots).toHaveBeenCalledTimes(1);
    expect(boot.places.value?.known?.map((d) => d.name)).toEqual(["Pictures", "Downloads"]);
  });
});
