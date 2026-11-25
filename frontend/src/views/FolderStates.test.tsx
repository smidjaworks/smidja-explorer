// The states of the open folder that board 8 and board 2 draw: a library
// folder that cannot be reached, a folder outside the library, a thumbnail
// that failed for good, and the count of a long first listing.

import { fireEvent, render, screen } from "@testing-library/preact";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { fakeLayout, type FakeLayout } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

let layout: FakeLayout;
beforeEach(() => {
  layout = fakeLayout({ width: 1200, height: 800 });
});
afterEach(() => layout.restore());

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
  it("is greyed out with a banner naming the drive, and Look again walks the library", async () => {
    const { api, fake, s, view } = await drawn();
    fake.away.set(5, "drive");
    await s.openDir(5);
    const banner = await screen.findByText("Drive C: is not connected.");
    expect(banner.parentElement?.textContent).toContain("Thumbnails and tags are kept.");
    await vi.waitFor(() => expect(view.container.querySelectorAll(".entry.is-cut").length).toBeGreaterThan(0));
    expect(view.container.querySelectorAll(".entry:not(.is-cut)")).toHaveLength(0);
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
    const { fake, s } = await startedApp(async (api) => {
      await api.addLibraryDir(ART);
    });
    fake.away.set(5, "drive");
    await s.reloadRoots();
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
});
