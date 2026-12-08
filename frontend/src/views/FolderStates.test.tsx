// The states of the open folder that board 8 and board 2 draw: a library
// folder that cannot be reached, a folder outside the library, a thumbnail
// that failed for good, and the count of a long first listing.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

/** The path of folder 5 on the fake disk. */
const ART = "C:\\Users\\me\\Pictures\\Art";

/** The open folder drawn, with Pictures (folder 4) open. */
async function drawn(before?: Parameters<typeof startedApp>[0]) {
  const app = await startedApp(before);
  const { Folder } = await import("./Folder");
  const view = render(<Folder />);
  return { ...app, view };
}

describe("a library folder that cannot be reached", () => {
  it("draws its files gone, without words, with a banner naming the drive, and Look again walks the library", async () => {
    const { api, fake, s, view } = await drawn();
    fake.away.set(5, "drive");
    await s.openDir(5);
    const banner = await screen.findByText("Drive C: is not connected.");
    expect(banner.parentElement?.textContent).toContain("Thumbnails and tags are kept.");
    await vi.waitFor(() => expect(view.container.querySelectorAll(".ap-tile--gone").length).toBeGreaterThan(0));
    expect(view.container.querySelectorAll(".ap-tile:not(.ap-tile--gone)")).toHaveLength(0);
    expect(view.container.querySelectorAll(".ap-tile__gone")).toHaveLength(0);
    expect(view.container.querySelectorAll(".ap-tile--cut")).toHaveLength(0);
    fireEvent.click(screen.getByRole("button", { name: "Look again" }));
    await vi.waitFor(() => expect(api.rescan).toHaveBeenCalled());
    await vi.waitFor(() => expect(api.roots).toHaveBeenCalledTimes(2));
  });

  it("says the folder cannot be found when its drive is there", async () => {
    const { fake, s } = await drawn();
    fake.away.set(5, "folder");
    await s.openDir(5);
    expect(await screen.findByText("This library folder cannot be found.")).toBeTruthy();
  });

  it("is a muted row in the tree that says it is not connected", async () => {
    const { fake } = await startedApp(async (api) => {
      await api.addLibraryDir(ART);
    });
    const boot = await import("../boot");
    fake.away.set(5, "drive");
    await boot.reloadRoots();
    const { Sidebar } = await import("./Sidebar");
    render(<Sidebar />);
    const row = await screen.findByTitle(ART);
    expect(row.className).toContain("is-muted");
    expect(row.textContent).toContain("Not connected");
  });
});

describe("a folder that is not in the library", () => {
  it("offers to add it, and the banner goes once it is in", async () => {
    const { api, fake, s } = await drawn();
    fake.offered.add(5);
    await s.openDir(5);
    expect(await screen.findByText(/This folder is not in the library\./)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Add to library" }));
    await vi.waitFor(() => expect(api.addLibraryDir).toHaveBeenCalledWith(ART));
    await vi.waitFor(() => expect(screen.queryByText(/This folder is not in the library\./)).toBeNull());
  });

  it("closes for that folder alone, is remembered, and is shown again from Settings › Folders (board 168)", async () => {
    const { api, fake, s } = await drawn();
    fake.offered.add(5);
    await s.openDir(5);
    fireEvent.click(await screen.findByRole("button", { name: "Hide for this folder" }));
    await vi.waitFor(() => expect(screen.queryByText(/This folder is not in the library\./)).toBeNull());
    expect(api.saveNotInLibraryHidden).toHaveBeenLastCalledWith([ART]);
    const { HiddenNotes } = await import("./HiddenNotes");
    const { unmount } = render(<HiddenNotes />);
    const table = await screen.findByRole("table", { name: "Folders whose note is hidden" });
    expect(within(table).getByText(ART)).toBeTruthy();
    fireEvent.click(within(table).getByRole("button", { name: "Show again" }));
    expect(await screen.findByText(/This folder is not in the library\./)).toBeTruthy();
    expect(api.saveNotInLibraryHidden).toHaveBeenLastCalledWith([]);
    unmount();
  });

  it("is not offered where the Go side says it may not be added", async () => {
    await drawn();
    expect(screen.queryByRole("button", { name: "Add to library" })).toBeNull();
  });
});

describe("a thumbnail that failed for good", () => {
  it("marks its tile with why", async () => {
    const { fake, s, view } = await drawn();
    fake.thumbFailed.set(101, "decode_failed");
    fake.thumbFailed.set(102, "something_new");
    s.refresh();
    await vi.waitFor(() => expect(view.container.querySelectorAll(".ap-tile--error")).toHaveLength(2));
    expect(screen.getByText("Damaged")).toBeTruthy();
    expect(screen.getByText("Failed")).toBeTruthy();
  });

  it("draws a file without an embedded preview as the plain tile of its type, its tooltip saying so (board 81)", async () => {
    const { fake, s, view } = await drawn();
    fake.thumbFailed.set(101, "no_preview");
    s.refresh();
    const tile = await vi.waitFor(() => {
      const found = view.container.querySelector(".ap-tile--kind[title$=', no embedded preview']");
      expect(found).not.toBeNull();
      return found;
    });
    expect(tile?.getAttribute("title")).toMatch(/^file_101\.\w+, no embedded preview$/);
    expect(tile?.querySelector(".ap-tile__img > img:not(.ap-tile__icon)")).toBeNull(); // the type and its icon, no thumbnail
    expect(view.container.querySelectorAll(".ap-tile--error")).toHaveLength(0);
  });

  it("draws a file not found as gone, not failed, saying so at the top left", async () => {
    const { fake, s, view } = await drawn();
    fake.thumbFailed.set(103, "not_found");
    s.refresh();
    await vi.waitFor(() => expect(view.container.querySelectorAll(".ap-tile--gone")).toHaveLength(1));
    expect(view.container.querySelector(".ap-tile--gone .ap-tile__gone")?.textContent).toBe("Not found");
    expect(view.container.querySelectorAll(".ap-tile--error")).toHaveLength(0);
  });
});

describe("a long first listing", () => {
  it("counts the files found so far, and Stop keeps the folder on screen", async () => {
    const { fake, s } = await drawn();
    const release = fake.hold(5);
    const slow = s.openDir(5);
    await vi.waitFor(() => expect(s.loading.value).toBe(true));
    expect(screen.getByText("Reading the folder…")).toBeTruthy();
    fake.listing(4000);
    expect(await screen.findByText("Found 4,000 files so far")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Stop" }));
    await vi.waitFor(() => expect(s.loading.value).toBe(false));
    expect(s.listed.value).toBeNull();
    release();
    await slow;
    expect(s.location.value?.dir.id).toBe(4);
  });

  it("shows the files found so far while the listing goes on, and the folder once it ends", async () => {
    const { fake, s } = await drawn();
    const release = fake.hold(5);
    const slow = s.openDir(5);
    await vi.waitFor(() => expect(s.loading.value).toBe(true));
    fake.listing(4000, 5);
    await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(5));
    expect(s.filling.value).toBe(true);
    expect(s.loading.value).toBe(false);
    expect(screen.getByText("Found 4,000 files so far")).toBeTruthy();
    expect(s.history.value.entries.map((v) => v.dir)).toEqual([4, 5]);
    release();
    await slow;
    expect(s.location.value?.dir.id).toBe(5);
    expect(s.filling.value).toBe(false);
    expect(screen.queryByText("Found 4,000 files so far")).toBeNull();
    expect(s.history.value.entries.map((v) => v.dir)).toEqual([4, 5]);
  });

  it("does not show another folder's listing in place of the one asked for", async () => {
    const { fake, s } = await drawn();
    const release = fake.hold(5);
    const slow = s.openDir(5);
    fake.listing(4000, 8);
    await vi.waitFor(() => expect(s.listed.value).toBe(4000));
    expect(s.location.value?.dir.id).toBe(4);
    expect(s.filling.value).toBe(false);
    release();
    await slow;
  });
});
