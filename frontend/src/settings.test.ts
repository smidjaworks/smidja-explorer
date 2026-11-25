// The settings over a fake API: changes made one after another, before the
// first is stored, each keep the others.

import { describe, expect, it, vi } from "vitest";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

async function started() {
  const app = await startedApp();
  await vi.waitFor(() => expect(app.s.info.value).not.toBeNull());
  const set = await import("./settings");
  return { ...app, set };
}

describe("changes close together", () => {
  it("keep each other: the second is sent with the first in it", async () => {
    const { api, s, set } = await started();
    const first = set.setAllowDelete(true);
    const second = set.setThumbCleanup("month");
    await Promise.all([first, second]);
    expect(api.saveSettings).toHaveBeenLastCalledWith(
      expect.objectContaining({ allowDelete: true, thumbCleanup: "month" }),
    );
    expect(s.info.value?.settings).toEqual(expect.objectContaining({ allowDelete: true, thumbCleanup: "month" }));
  });

  it("go on after one that failed, without its change", async () => {
    const { api, fake, s, set } = await started();
    fake.refuse("busy");
    const first = set.setAllowDelete(true);
    const second = set.setThumbCleanup("day");
    expect(await set.updateSettings({ showHidden: false })).toBe(true);
    await Promise.all([first, second]);
    expect(set.allowDelete()).toBe(false);
    expect(s.problem.value?.reason).toBe("busy");
    expect(api.saveSettings).toHaveBeenLastCalledWith(
      expect.objectContaining({ allowDelete: false, thumbCleanup: "day" }),
    );
  });
});
