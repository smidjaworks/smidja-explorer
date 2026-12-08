// Following the model server's block (board 110): the status bar, the Queue
// and Models may follow it at once and share one listener.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("following the model server", () => {
  it("hears server.changed once however many screens follow, and stops with the last", async () => {
    const { api } = await freshApi();
    const server = await import("./modelserver");
    const first = server.follow();
    const second = server.follow();
    expect(api.onServerChanged).toHaveBeenCalledTimes(1);
    expect(api.server).toHaveBeenCalledTimes(2);
    first();
    first();
    const third = server.follow();
    expect(api.onServerChanged).toHaveBeenCalledTimes(1);
    second();
    third();
    server.follow()();
    expect(api.onServerChanged).toHaveBeenCalledTimes(2);
  });
});
