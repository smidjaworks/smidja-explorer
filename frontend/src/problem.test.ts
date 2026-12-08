// The window's errors over a fake API: a failure handed over shows as the
// problem, and a call that is attempted tells whether it worked.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("the window's problem", () => {
  it("is nothing at first, and takes what is complained of", async () => {
    await freshApi();
    const problem = await import("./problem");
    expect(problem.problem.value).toBeNull();
    expect(problem.failure.value).toBeNull();
    problem.complain(new Error("gone"));
    expect(problem.problem.value).toEqual({ code: "internal", message: "gone" });
    expect(problem.failure.value).toBeNull();
  });

  it("stays empty when an attempt works, which resolves to true", async () => {
    await freshApi();
    const problem = await import("./problem");
    const call = vi.fn(async () => 1);
    await expect(problem.attempt(call)).resolves.toBe(true);
    expect(call).toHaveBeenCalledTimes(1);
    expect(problem.problem.value).toBeNull();
  });

  it("takes why an attempt failed, which resolves to false", async () => {
    const { fake } = await freshApi();
    const api = await import("./api");
    const problem = await import("./problem");
    fake.refuse("write_failed");
    await expect(problem.attempt(() => api.openExternal(101))).resolves.toBe(false);
    expect(problem.problem.value?.reason).toBe("write_failed");
  });
});
