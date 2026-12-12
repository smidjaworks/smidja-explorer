// Files and folders marked NSFW (ADR 0079, boards 232 and 233) over a fake
// API: marking files and folders and what the toasts say, hiding and showing
// them, and where the tabs go meanwhile.

import { describe, expect, it, vi } from "vitest";
import type { Act } from "./noticetext";
import { controlsOf } from "./test/fakeApi";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** The app with its tabs and its toasts; `before` marks the fake disk first. */
async function started(before?: (fake: ReturnType<typeof controlsOf>) => void) {
  vi.resetModules();
  const api = vi.mocked(await import("./api"));
  const fake = controlsOf(api);
  fake.reset();
  before?.(fake);
  const s = await import("./state");
  const tabs = await import("./tabs");
  await import("./tabscreens");
  s.start(tabs.start);
  await vi.waitFor(() => expect(s.location.value).not.toBeNull());
  await vi.waitFor(() => expect(s.busy.value).toBe(false));
  const notice = await import("./notice");
  const words = await import("./views/Notice");
  const said = (): string | undefined => (notice.notice.value ? words.sentence(notice.notice.value) : undefined);
  const buttons = (): (string | undefined)[] =>
    notice.notice.value ? words.actionsOf(notice.notice.value).map((a) => a.label) : [];
  return { api, fake, s, tabs, said, buttons, run: words.run };
}

/** Waits until the open folder is this one and nothing is under way. */
async function at(s: Awaited<ReturnType<typeof started>>["s"], dir: number): Promise<void> {
  await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(dir));
  await vi.waitFor(() => expect(s.busy.value).toBe(false));
}

const ART = { id: 5, name: "Art", path: "C:\\Users\\me\\Pictures\\Art" };

describe("marking files", () => {
  it("says how many, and takes the marks off when every one is marked", async () => {
    const { said, buttons } = await started();
    const nsfw = await import("./nsfw");
    await nsfw.toggleFiles([101, 102]);
    expect(said()).toBe("2 files are marked NSFW.");
    expect(buttons()).toEqual(["Undo"]);
    await nsfw.toggleFiles([101, 102]);
    expect(said()).toBe("The mark is off 2 files.");
  });

  it("says which stay NSFW by their folder, and offers to take that folder's mark off", async () => {
    const { api, fake, said, buttons, run } = await started((f) => void f.nsfw.dirs.add(5));
    const nsfw = await import("./nsfw");
    await nsfw.toggleFiles([201]);
    expect(said()).toBe("This file is NSFW because of the folder Art.");
    expect(buttons()).toEqual(["Take the mark off Art"]);
    fake.nsfw.files.add(101);
    await nsfw.toggleFiles([101, 201]);
    expect(said()).toBe("The mark is off 1 file. 1 file stays NSFW because of the folder Art.");
    const act: Act = { id: "nsfwOff", dir: 5, name: "Art" };
    run(act);
    await vi.waitFor(() => expect(api.setNsfwDirs).toHaveBeenCalledWith([5], false));
    await vi.waitFor(() => expect(said()).toBe("The mark is off Art."));
  });

  it("takes them off the list at once while such files are hidden, and offers to show them", async () => {
    const { s, said, buttons } = await started((f) => (f.nsfw.shown = false));
    const nsfw = await import("./nsfw");
    expect(s.ids.value).toContain(101);
    await nsfw.toggleFiles([101]);
    expect(said()).toBe("1 file is marked NSFW and hidden.");
    expect(buttons()).toEqual(["Undo", "Show NSFW files"]);
    await vi.waitFor(() => expect(s.ids.value).toEqual(expect.not.arrayContaining([101])));
  });
});

describe("marking folders", () => {
  it("marks one with everything in it, and says whose mark a folder in it has", async () => {
    const { said } = await started();
    const nsfw = await import("./nsfw");
    await nsfw.toggleDirs([{ id: 8, name: "Poses", nsfw: false, nsfwBy: null }]);
    expect(said()).toBe("Poses and everything in it is marked NSFW: 1 file.");
    await nsfw.toggleDirs([{ id: 8, name: "Poses", nsfw: true, nsfwBy: ART }]);
    expect(said()).toBe("The mark is off Poses.");
    (await import("./notice")).dismiss(); // a toast without Undo waits behind one that has it
    await nsfw.toggleDirs([{ id: 8, name: "Poses", nsfw: false, nsfwBy: ART }]);
    expect(said()).toBe("This folder is NSFW because of the folder Art.");
  });
});

describe("hiding and showing", () => {
  it("moves a tab in a hidden folder to the nearest one shown, and back", async () => {
    const { api, s } = await started((f) => void f.nsfw.dirs.add(5));
    const hiding = await import("./nsfwhiding");
    await s.openDir(8);
    await at(s, 8);
    await hiding.setShown(false);
    expect(api.saveSettings).toHaveBeenLastCalledWith(expect.objectContaining({ showNsfw: false }));
    await at(s, 4);
    expect(s.location.value?.dirs?.map((d) => d.name)).not.toContain("Art");
    await hiding.setShown(true);
    await at(s, 8);
  });

  it("does not say a hidden folder's name when its path is typed, and starts tabs above it", async () => {
    const kept = {
      active: 0,
      tabs: [{ kind: "folder", path: ART.path, name: "Art" }],
    };
    const { s, tabs } = await started((f) => {
      f.nsfw.dirs.add(5);
      f.nsfw.shown = false;
      f.keptTabs(JSON.stringify(kept));
    });
    await at(s, 4);
    expect(tabs.tabs.value.map((t) => t.path)).not.toContain(ART.path);
  });
});
