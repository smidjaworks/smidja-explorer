// The question before an ask for descriptions (board 97) over a fake API: a
// plan that fails late never closes the question open now.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";
import { flush } from "./test/flush";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("the question before an ask", () => {
  it("stays when a box was ticked and the plan before it fails late", async () => {
    const { api } = await freshApi();
    const ask = await import("./describeask");
    const { problem } = await import("./problem");
    let fail: (err: unknown) => void = () => undefined;
    api.describePlan.mockImplementationOnce(() => new Promise((_resolve, reject) => (fail = reject)));
    ask.askFolder(7);
    ask.setOption("again", true);
    await vi.waitFor(() => expect(ask.asking.value?.plan).not.toBeNull());
    fail(new Error("too late"));
    await flush();
    expect(ask.asking.value?.scope).toMatchObject({ dir: 7, again: true });
    expect(problem.value).toBeNull();
  });

  it("closes when its own plan fails, and says why", async () => {
    const { api } = await freshApi();
    const ask = await import("./describeask");
    const { problem } = await import("./problem");
    api.describePlan.mockRejectedValueOnce(new Error("no"));
    ask.askFolder(7);
    await vi.waitFor(() => expect(ask.asking.value).toBeNull());
    expect(problem.value).not.toBeNull();
  });
});
