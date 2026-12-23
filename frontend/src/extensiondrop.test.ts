// Extensions dropped on the window (board 189, 3; board 190, 7): each waits
// while a dialog of the extensions or the marketplace is open, none is
// lost, the view stays under that dialog, and an update's review opening in
// Add's place leaves no gap for the next.

import { beforeEach, describe, expect, it, vi } from "vitest";
import { flush } from "./test/flush";
import { reviewFixture } from "./test/fakeMarket";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());
vi.mock("./tabs", async (original) => ({
  ...(await original<typeof import("./tabs")>()),
  openExtensions: vi.fn(),
}));

const api = await import("./api");
const tabs = await import("./tabs");
const drop = await import("./extensiondrop");
const dialogs = await import("./extensiondialogs");
const versions = await import("./extensionupdates");
const ra = await import("./marketreviewall");

const file = (name: string): { path: string; way: "file" } => ({ path: `D:\\${name}.smidja-extension`, way: "file" });
const reviewed = (): string[] => vi.mocked(api.reviewExtensionFile).mock.calls.map((c) => c[0]);

beforeEach(() => {
  drop.reset();
  dialogs.closeDialog();
  versions.closeVersionDialog();
  ra.reviewAll.value = null;
  vi.mocked(api.reviewExtensionFile)
    .mockReset()
    .mockResolvedValue(reviewFixture({ case: "update", installed: "0.1.0" }));
  vi.mocked(tabs.openExtensions).mockClear();
  drop.listen();
});

describe("an extension dropped", () => {
  it("waits behind Review all, the view left as it is, and opens once that closes", async () => {
    ra.reviewAll.value = { items: [], done: 0, busy: false };
    drop.dropped(file("one"));
    expect(tabs.openExtensions).not.toHaveBeenCalled();
    expect(reviewed()).toEqual([]);
    ra.reviewAll.value = null;
    expect(tabs.openExtensions).toHaveBeenCalledWith("installed");
    await flush();
    expect(reviewed()).toEqual([file("one").path]);
    expect(versions.versionDialog.value?.kind).toBe("update");
  });

  it("as an update, opens its review in Add's place; the next waits until that closes", async () => {
    drop.dropped(file("one"));
    drop.dropped(file("two"));
    await flush();
    expect(reviewed()).toEqual([file("one").path]);
    expect(dialogs.dialog.value).toBeNull();
    expect(versions.versionDialog.value?.kind).toBe("update");
    versions.closeVersionDialog();
    await flush();
    expect(reviewed()).toEqual([file("one").path, file("two").path]);
  });
});
