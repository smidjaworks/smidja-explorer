// The library folders over a fake API: adding through the folder dialog,
// a refusal, removing, and the walks' events.

import { describe, expect, it, vi } from "vitest";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const ART = "C:\\Users\\me\\Pictures\\Art";

async function started() {
  const app = await startedApp();
  const lib = await import("./library");
  lib.start();
  return { ...app, lib };
}

describe("library folders", () => {
  it("adds the folder the dialog gave, pins it in the tree, and says its pictures are read in the background", async () => {
    const { api, fake, lib } = await started();
    const boot = await import("./boot");
    const notice = await import("./notice");
    fake.pick(ART);
    await lib.add("Choose");
    expect(api.pickFolder).toHaveBeenCalledWith("Choose");
    expect(lib.folders.value.map((f) => f.path)).toEqual([ART]);
    expect(boot.places.value?.library?.map((d) => d.id)).toEqual([5]);
    expect(lib.refused.value).toBeNull();
    expect(notice.notice.value).toEqual({ kind: "libraryAdded" });
  });

  it("changes nothing when the dialog is cancelled", async () => {
    const { api, lib } = await started();
    await lib.add("Choose");
    expect(api.addLibraryDir).not.toHaveBeenCalled();
    expect(lib.folders.value).toEqual([]);
  });

  it("keeps the reason of a refusal until it is dismissed or the next try", async () => {
    const { fake, lib } = await started();
    fake.pick("\\\\nas\\art");
    await lib.add("Choose");
    expect(lib.refused.value?.reason).toBe("network_drive");
    expect(lib.folders.value).toEqual([]);
    lib.dismiss();
    expect(lib.refused.value).toBeNull();

    fake.pick("\\\\nas\\art");
    await lib.add("Choose");
    fake.pick(ART);
    await lib.add("Choose");
    expect(lib.refused.value).toBeNull();
  });

  it("removes a folder from the list and from the tree", async () => {
    const { fake, lib } = await started();
    const boot = await import("./boot");
    fake.pick(ART);
    await lib.add("Choose");
    await lib.remove(ART);
    expect(lib.folders.value).toEqual([]);
    expect(boot.places.value?.library).toEqual([]);

    fake.pick(ART);
    await lib.add("Choose");
    fake.refuse("read_failed");
    await lib.remove(ART);
    expect(lib.refused.value?.reason).toBe("read_failed");
    expect(lib.folders.value).toHaveLength(1);
  });

  it("shows how far a walk is, and reads the counts again when it ends", async () => {
    const { api, fake, lib } = await started();
    fake.pick(ART);
    await lib.add("Choose");
    api.libraryDirs.mockClear();

    fake.scan({ rev: 2, path: ART, state: "scanning", folders: 1, files: 40 });
    expect(lib.folders.value[0]).toMatchObject({ state: "scanning", scanned: 40 });
    expect(api.libraryDirs).not.toHaveBeenCalled();

    fake.scan({ rev: 3, path: ART, state: "ready", folders: 2, files: 61 });
    await vi.waitFor(() => expect(api.libraryDirs).toHaveBeenCalledTimes(1));
    expect(lib.folders.value[0]?.state).toBe("ready");
  });

  it("reads the list when a folder it does not know is walked", async () => {
    const { api, fake, lib } = await started();
    await api.addLibraryDir(ART); // marked elsewhere, not through the settings
    fake.scan({ rev: 1, path: ART, state: "scanning", folders: 0, files: 0 });
    await vi.waitFor(() => expect(lib.folders.value.map((f) => f.path)).toEqual([ART]));
  });
});

describe("changes on disk", () => {
  it("reads the open folder again when the Go side names it", async () => {
    const { fake, s } = await started();
    fake.addFile(4, 104);
    fake.changedOnDisk([4]);
    await vi.waitFor(() => expect(s.ids.value).toContain(104));
  });
});
