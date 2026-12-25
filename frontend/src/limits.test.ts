// Settings › Background work › Limits (board 61) over a fake API: read with
// their defaults and bounds, one stored at a time, a value out of its bounds
// refused by Go and marked, text that is no number marked, and all seven
// back to the defaults at once.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

async function loaded() {
  const { api, fake } = await freshApi();
  const limits = await import("./limits");
  await limits.load();
  return { api, fake, limits };
}

describe("the limits", () => {
  it("reads a whole number, with spaces and group commas, and nothing else", async () => {
    const { limits } = await loaded();
    expect(limits.parse(" 1,024 ")).toBe(1024);
    expect(limits.parse("16 384")).toBe(16384);
    expect(limits.parse("2.5")).toBeNull();
    expect(limits.parse("-3")).toBeNull();
    expect(limits.parse("")).toBeNull();
  });

  it("puts the limits in force into the help's words, as set (UX I3)", async () => {
    const { limits } = await loaded();
    expect(limits.words()).toEqual({ hold: "15%", quiet: "5%", window: "10 s", wait: "2 min" });
    await limits.set("gpuHoldPct", "25");
    await limits.set("quietSeconds", "300");
    expect(limits.words()).toMatchObject({ hold: "25%", wait: "5 min" });
    await limits.set("gpuWindowSeconds", "30");
    expect(limits.words().window).toBe("30 s");
    expect(limits.wholeCardWords()).toMatchObject({ hold: "25%", window: "10 s" }); // one check, whatever is set
  });

  it("stores one limit, says it changed, and leaves the same value alone", async () => {
    const { api, fake, limits } = await loaded();
    expect(limits.changed("gpuHoldPct")).toBe(false);
    expect(await limits.set("gpuHoldPct", "25")).toBe(true);
    expect(fake.limits.values.gpuHoldPct).toBe(25);
    expect(limits.limits.value?.values.gpuHoldPct).toBe(25);
    expect(limits.changed("gpuHoldPct")).toBe(true);
    api.setBackgroundLimits.mockClear();
    expect(await limits.set("gpuHoldPct", "25")).toBe(false);
    expect(api.setBackgroundLimits).not.toHaveBeenCalled();
  });

  it("marks a value Go refuses out of its bounds, and text that is no number, storing neither", async () => {
    const { fake, limits } = await loaded();
    expect(await limits.set("gpuWindowSeconds", "2")).toBe(false);
    expect(limits.problems.value.gpuWindowSeconds).toBe("range");
    expect(fake.limits.values.gpuWindowSeconds).toBe(10);
    expect(await limits.set("quietSeconds", "soon")).toBe(false);
    expect(limits.problems.value.quietSeconds).toBe("number");
    expect(await limits.set("gpuWindowSeconds", "20")).toBe(true);
    expect(limits.problems.value.gpuWindowSeconds).toBeUndefined();
  });

  it("goes back to all the defaults at once, its problems gone", async () => {
    const { limits } = await loaded();
    await limits.set("runNowMinutes", "240");
    await limits.set("quietSeconds", "5");
    expect(limits.runNowMinutes()).toBe(240);
    await limits.reset();
    expect(limits.limits.value?.values.runNowMinutes).toBe(120);
    expect(limits.runNowMinutes()).toBe(120);
    expect(limits.problems.value).toEqual({});
  });

  it("says so in a toast whose Put back restores what was there (UX I5)", async () => {
    const { fake, limits } = await loaded();
    const notice = await import("./notice");
    await limits.set("runNowMinutes", "240");
    await limits.reset();
    expect(notice.notice.value).toEqual({ kind: "defaultsBack", what: "limits" });
    await limits.putBack();
    expect(fake.limits.values.runNowMinutes).toBe(240);
    expect(limits.limits.value?.values.runNowMinutes).toBe(240);
  });
});
