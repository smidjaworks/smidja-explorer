// The folder tiles with what they hold, and the expanded view, over a fake
// API. Pictures is open: the files 101 to 103, the folders Art (60 files,
// and Poses below it with one) and Empty.

import { render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";
import { chooseIn, isChecked } from "../test/toolbar";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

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

  it("is named by its folder's name alone, as a file's tile by the file's (found by the M1 live check)", async () => {
    await startedApp();
    const { Folder } = await import("./Folder");
    render(<Folder />);
    expect(await screen.findByRole("option", { name: "Art" })).toBeTruthy();
    expect(screen.getByRole("option", { name: "Empty" })).toBeTruthy();
    await vi.waitFor(() => {
      const names = screen.getAllByRole("option").map((o) => o.getAttribute("aria-label") ?? "");
      expect(names.length).toBeGreaterThan(2);
      expect(names.every((n) => n !== "")).toBe(true);
    });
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
  it("lists the files of everything below a library folder, without folder tiles", async () => {
    const { api, s } = await startedApp(async (a) => {
      const { controlsOf } = await import("../test/fakeApi");
      controlsOf(a).libraryFolder(4);
    });
    const { Toolbar } = await import("./Toolbar");
    const { WindowStatus } = await import("./WindowStatus");
    render(
      <>
        <Toolbar />
        <WindowStatus />
      </>,
    );
    await chooseIn("Which files", "With subfolders");
    await vi.waitFor(() => expect(s.ids.value).toHaveLength(64));
    expect(s.dirs()).toEqual([]);
    expect(api.filesIn).toHaveBeenLastCalledWith(4, expect.objectContaining({ recursive: true }));
    expect(await isChecked("Which files", "With subfolders")).toBe(true);
    await screen.findByText("64 files");
    expect(screen.queryByText(/^\d+ folders?$/)).toBeNull();

    await chooseIn("Which files", "This folder");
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
    const tabstate = await import("../tabstate");
    const kept = tabstate.save();
    tabstate.load(tabstate.blank());
    expect(s.expanded.value).toBe(false);
    tabstate.load(kept);
    expect(s.expanded.value).toBe(true);
    await s.openDir(7); // Downloads, outside the library: walked, and listed with what is below
    expect(s.ids.value).toEqual([301]);
    expect(s.isExpanded()).toBe(true);
  });
});
