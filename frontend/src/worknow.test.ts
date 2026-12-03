// Now's lanes before Go first answers (board 110): one per process the
// lines name, each with nothing in hand, so the cards keep their place.

import { describe, expect, it, vi } from "vitest";
import { controlsOf } from "./test/fakeApi";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("the lanes shown", () => {
  it("are the thumbnails' and each model's in a role until Go answers, then Go's", async () => {
    vi.resetModules();
    const api = vi.mocked(await import("./api"));
    const fake = controlsOf(api);
    fake.reset();
    const lines = await import("./queuelines");
    lines.reset();
    lines.start();
    const work = await import("./worknow");
    work.reset();
    fake.lines(2, [{ kind: "thumbnail" }, { kind: "describe", model: "pixai", role: "tagger:image" }]);
    await vi.waitFor(() => expect(lines.lines.value).toHaveLength(2));
    expect(work.lanesShown().map((l) => [l.key, l.files.length])).toEqual([
      ["thumbnail", 0],
      ["pixai", 0],
    ]);
    const stop = work.watch();
    await vi.waitFor(() => expect(work.lanesRead.value).toBe(true));
    expect(work.lanesShown()).toBe(work.lanes.value);
    stop();
  });
});
