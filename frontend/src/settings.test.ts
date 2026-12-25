// The settings over a fake API: a change sends only its own fields, so changes
// made close together, or by Go meanwhile (the models' pause), keep each other.

import { describe, expect, it, vi } from "vitest";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

async function started() {
  const app = await startedApp();
  await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
  const set = await import("./settings");
  return { ...app, set };
}

describe("changes close together", () => {
  it("keep each other: each sends only its own field", async () => {
    const { api, set } = await started();
    const boot = await import("./boot");
    const first = set.setAllowDelete(true);
    const second = set.setThumbCleanup("month");
    await Promise.all([first, second]);
    expect(api.saveSettings.mock.calls).toEqual([[{ allowDelete: true }], [{ thumbCleanup: "month" }]]);
    expect(boot.info.value?.settings).toEqual(expect.objectContaining({ allowDelete: true, thumbCleanup: "month" }));
  });

  it("go on after one that failed, without its change", async () => {
    const { api, fake, set } = await started();
    const problem = await import("./problem");
    fake.refuse("busy");
    const first = set.setAllowDelete(true);
    const second = set.setThumbCleanup("day");
    expect(await set.updateSettings({ showHidden: false })).toBe(true);
    await Promise.all([first, second]);
    expect(set.allowDelete()).toBe(false);
    expect(problem.problem.value?.reason).toBe("busy");
    expect(set.cleanupChoice()).toBe("day");
    expect(api.saveSettings).toHaveBeenLastCalledWith({ showHidden: false });
  });

  it("build a list from the one before them when their turn comes", async () => {
    const { set } = await started();
    const bg = await import("./bgrules");
    await Promise.all([bg.addProgram("blender.exe"), bg.addProgram("obs64.exe")]);
    expect(bg.rules().programs).toEqual(["blender.exe", "obs64.exe"]);
    await Promise.all([bg.removeProgram("blender.exe"), set.setAllowDelete(true)]);
    expect(bg.rules().programs).toEqual(["obs64.exe"]);
  });
});

describe("the models' pause", () => {
  it("stays through a change of another setting, and shows as the mode at once", async () => {
    const { api, set } = await started();
    const jobs = await import("./jobs");
    const bg = await import("./bgrules");
    jobs.start();
    await jobs.pauseKind("describe");
    expect(bg.rules().mode).toBe("manual");
    await set.setCloseAction("quit");
    expect((await api.boot()).settings.backgroundMode).toBe("manual");
    await jobs.resumeKind("describe");
    expect(bg.rules().mode).toBe("auto");
  });
});
