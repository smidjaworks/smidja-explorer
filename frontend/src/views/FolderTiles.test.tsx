// The folder tiles with what they hold, and the expanded view, over a fake
// API. Pictures is open: the files 101 to 103, the folders Art (60 files,
// and Poses below it with one) and Empty.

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

/** The text of the folder tiles on screen. */
const tileTexts = (root: Element): string[] =>
  [...root.querySelectorAll(".ap-folder")].map((tile) => tile.textContent ?? "");

describe("a folder tile", () => {
  it("says how many files are in its folder", async () => {
    await startedApp();
    const { Folder } = await import("./Folder");
    const view = render(<Folder />);
    await vi.waitFor(() => expect(tileTexts(view.container)).toEqual(["Art60 files", "Empty0 files"]));
  });

  it("says nothing of a folder that was never listed", async () => {
    await startedApp(async (api) => {
      const { controlsOf } = await import("../test/fakeApi");
      controlsOf(api).unlisted.add(6);
    });
    const { Folder } = await import("./Folder");
    const view = render(<Folder />);
    await vi.waitFor(() => expect(tileTexts(view.container)).toEqual(["Art60 files", "Empty"]));
  });
});

describe("the expanded view", () => {
  it("is not offered outside the library", async () => {
    await startedApp();
    const { Toolbar } = await import("./Toolbar");
    render(<Toolbar />);
    await screen.findByRole("button", { name: "Grid" });
    expect(screen.queryByRole("button", { name: "With subfolders" })).toBeNull();
  });

  it("lists the files of everything below a library folder, without folder tiles", async () => {
    const { api, s } = await startedApp(async (a) => {
      const { controlsOf } = await import("../test/fakeApi");
      controlsOf(a).libraryFolder(4);
    });
    const { Toolbar } = await import("./Toolbar");
    const { StatusLine } = await import("./StatusLine");
    render(
      <>
        <Toolbar />
        <StatusLine />
      </>,
    );
    fireEvent.click(await screen.findByRole("button", { name: "With subfolders" }));
    await vi.waitFor(() => expect(s.ids.value).toHaveLength(64));
    expect(s.dirs()).toEqual([]);
    expect(api.filesIn).toHaveBeenLastCalledWith(4, expect.objectContaining({ recursive: true }));
    expect(screen.getByRole("button", { name: "With subfolders" }).getAttribute("aria-pressed")).toBe("true");
    await screen.findByText("64 files");
    expect(screen.queryByText(/^\d+ folders?$/)).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "This folder" }));
    await vi.waitFor(() => expect(s.ids.value).toHaveLength(3));
    expect(s.dirs()).toHaveLength(2);
  });

  it("stays on in the tab as it goes to another folder, and is the tab's own", async () => {
    const { s } = await startedApp(async (a) => {
      const { controlsOf } = await import("../test/fakeApi");
      controlsOf(a).libraryFolder(4);
    });
    s.setExpanded(true);
    await vi.waitFor(() => expect(s.ids.value).toHaveLength(64));
    await s.openDir(5);
    expect(s.ids.value).toHaveLength(61);
    const kept = s.save();
    s.load(s.blank());
    expect(s.expanded.value).toBe(false);
    s.load(kept);
    expect(s.expanded.value).toBe(true);
    await s.openDir(7); // Downloads, outside the library: listed alone
    expect(s.ids.value).toEqual([301]);
    expect(s.isExpanded()).toBe(false);
  });
});
