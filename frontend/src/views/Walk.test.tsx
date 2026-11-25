// The expanded view of a folder outside the library (board 8): "With
// subfolders" walks everything below it, says how far the walk is, and
// can be stopped; what it found stays listed. Pictures (folder 4) is open
// and outside the library.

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

/** The toolbar and the open folder, drawn. */
async function drawn(before?: Parameters<typeof startedApp>[0]) {
  const app = await startedApp(before);
  const { Toolbar } = await import("./Toolbar");
  const { Folder } = await import("./Folder");
  render(
    <>
      <Toolbar />
      <Folder />
    </>,
  );
  return app;
}

describe("with subfolders outside the library", () => {
  it("is offered, walks the folder, counts up and stops with what it found listed", async () => {
    const { api, fake, s } = await drawn();
    fireEvent.click(await screen.findByRole("button", { name: "With subfolders" }));
    await vi.waitFor(() => expect(api.walk).toHaveBeenCalledWith(4));
    expect(await screen.findByText("Looking through the folders below…")).toBeTruthy();

    fake.walked(4, 1, 1);
    expect(await screen.findByText("Found 1 file in one folder so far")).toBeTruthy();
    fake.walked(4, 12, 1200);
    expect(await screen.findByText("Found 1,200 files in 12 folders so far")).toBeTruthy();

    const asked = api.filesIn.mock.calls.length;
    fireEvent.click(screen.getByRole("button", { name: "Stop" }));
    await vi.waitFor(() => expect(api.stopWalk).toHaveBeenCalledWith(4));
    await vi.waitFor(() => expect(screen.queryByText(/so far$/)).toBeNull());
    await vi.waitFor(() => expect(api.filesIn.mock.calls.length).toBeGreaterThan(asked));
    expect(api.filesIn).toHaveBeenLastCalledWith(4, expect.objectContaining({ recursive: true }));
    expect(s.ids.value).toHaveLength(64);
  });

  it("is not walked again by a sort, and stops when the view goes back to this folder", async () => {
    const { api, s } = await drawn();
    s.setExpanded(true);
    await vi.waitFor(() => expect(api.walk).toHaveBeenCalledTimes(1));
    s.setSort("size");
    await vi.waitFor(() =>
      expect(api.filesIn).toHaveBeenLastCalledWith(4, expect.objectContaining({ recursive: true })),
    );
    expect(api.walk).toHaveBeenCalledTimes(1);
    fireEvent.click(screen.getByRole("button", { name: "This folder" }));
    await vi.waitFor(() => expect(api.stopWalk).toHaveBeenCalledWith(4));
    expect(screen.queryByRole("button", { name: "Stop" })).toBeNull();
  });

  it("stops when the tab goes to another folder, and walks that one", async () => {
    const { api, s } = await drawn();
    s.setExpanded(true);
    await vi.waitFor(() => expect(api.walk).toHaveBeenCalledWith(4));
    await s.openDir(7);
    expect(api.stopWalk).toHaveBeenCalledWith(4);
    expect(api.walk).toHaveBeenLastCalledWith(7);
  });
});

describe("with subfolders in a library folder", () => {
  it("lists what the library's own walk stored, without a walk of its own", async () => {
    const { api, s } = await drawn(async (a) => {
      const { controlsOf } = await import("../test/fakeApi");
      controlsOf(a).libraryFolder(4);
    });
    s.setExpanded(true);
    await vi.waitFor(() => expect(s.ids.value).toHaveLength(64));
    expect(api.walk).not.toHaveBeenCalled();
    expect(screen.queryByRole("button", { name: "Stop" })).toBeNull();
  });
});
