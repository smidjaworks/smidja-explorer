// The first start (board 177), over a fake API: while the boot says no
// library folder was marked and none is, the folder view shows the card in
// place of the banner, naming Pictures; the sidebar keeps Library folders
// with None yet; the card goes with the first library folder.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { BootInfo } from "../api";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

/** The path of folder 5 on the fake disk. */
const ART = "C:\\Users\\me\\Pictures\\Art";

/** The app started for the first time, Pictures (folder 4) open and offered to the library. */
async function firstStart() {
  const app = await startedApp(async (api) => {
    const boot = await api.boot();
    vi.mocked(api.boot).mockResolvedValue({ ...boot, firstRun: true } satisfies BootInfo);
  });
  app.fake.offered.add(4);
  app.s.refresh();
  const { Folder } = await import("./Folder");
  render(<Folder />);
  return app;
}

describe("the first start", () => {
  it("shows the card in place of the banner, naming Pictures, and the data folder's place", async () => {
    await firstStart();
    const card = (await screen.findByRole("heading", { name: "Start with a library folder" })).closest(".ap-card");
    if (!(card instanceof HTMLElement)) throw new Error("no card");
    expect(within(card).getByRole("button", { name: "Make Pictures a library folder" })).toBeTruthy();
    expect(within(card).getByRole("button", { name: "Add another folder…" })).toBeTruthy();
    expect(await within(card).findByRole("button", { name: "Change…" })).toBeTruthy();
    expect(screen.queryByText(/This folder is not in the library\./)).toBeNull();
  });

  it("goes with the first library folder", async () => {
    const { api } = await firstStart();
    fireEvent.click(await screen.findByRole("button", { name: "Make Pictures a library folder" }));
    await vi.waitFor(() => expect(api.addLibraryDir).toHaveBeenCalled());
    await vi.waitFor(() => expect(screen.queryByRole("heading", { name: "Start with a library folder" })).toBeNull());
  });

  it("is not shown while the library has a folder", async () => {
    const { api, boot } = await firstStart();
    await screen.findByRole("heading", { name: "Start with a library folder" });
    await api.addLibraryDir(ART);
    await boot.reloadRoots();
    await vi.waitFor(() => expect(screen.queryByRole("heading", { name: "Start with a library folder" })).toBeNull());
    expect(screen.getByText(/This folder is not in the library./)).toBeTruthy();
  });
});

describe("the sidebar with no library folder", () => {
  it("keeps Library folders and says None yet", async () => {
    await startedApp();
    const { Sidebar } = await import("./Sidebar");
    render(<Sidebar />);
    const library = within(await screen.findByRole("region", { name: "Library folders" }));
    expect(library.getByText("None yet")).toBeTruthy();
  });
});
