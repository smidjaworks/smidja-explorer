// The library folders in the settings as they are drawn, over a fake API.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { openSettingsAt, startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const ART = "C:\\Users\\me\\Pictures\\Art";
const OTHER = "C:\\Users\\me\\Downloads";

/** The settings open on their first section, over a new fake disk. */
async function opened() {
  const { api, fake } = await startedApp();
  const lib = await import("../library");
  lib.start();
  await openSettingsAt();
  const add = await screen.findByRole("button", { name: "Add a folder" });
  return { api, fake, lib, add };
}

describe("Settings, library folders", () => {
  it("opens on the folders and lists what is added", async () => {
    const { fake, add } = await opened();
    expect(screen.getByRole("heading", { name: "Library folders" })).toBeTruthy();
    expect(screen.queryByText(ART)).toBeNull();

    expect(screen.getByText("No library folders yet. Add one to tag and search its files.")).toBeTruthy();
    fake.pick(ART);
    fireEvent.click(add);
    await screen.findByText(ART);
    const table = within(screen.getByRole("table", { name: "Library folders" }));
    const row = within(table.getAllByRole("row")[1] ?? document.body);
    expect(row.getAllByRole("cell").map((c) => c.textContent)).toEqual([
      ART,
      "60",
      "Waiting to be scanned",
      "Remove from library…",
    ]);
  });

  it("sorts the folders by path at first, by Files most first on a press", async () => {
    const { add, fake } = await opened();
    fake.pick(ART);
    fireEvent.click(add);
    await screen.findByText(ART);
    fake.pick(OTHER);
    fireEvent.click(add);
    await screen.findByText(OTHER);
    const table = within(screen.getByRole("table", { name: "Library folders" }));
    const paths = (): (string | null)[] =>
      table
        .getAllByRole("row")
        .slice(1)
        .map((r) => r.firstElementChild?.textContent ?? null);
    await vi.waitFor(() => expect(paths()).toEqual([OTHER, ART]));
    expect(table.getByRole("columnheader", { name: "Folder" }).getAttribute("aria-sort")).toBe("ascending");
    fireEvent.click(table.getByRole("button", { name: "Files" }));
    expect(table.getByRole("columnheader", { name: "Files" }).getAttribute("aria-sort")).toBe("descending");
    expect(paths()[0]).toBe(ART);
    fireEvent.click(table.getByRole("button", { name: "Folder" }));
    fireEvent.click(table.getByRole("button", { name: "Folder" }));
    expect(paths()).toEqual([ART, OTHER]);
  });

  it("shows how far the walk is, that the folder is watched, and nothing when it is neither", async () => {
    const { fake, add } = await opened();
    fake.pick(ART);
    fireEvent.click(add);
    await screen.findByText(ART);

    fake.scan({ rev: 2, path: ART, state: "scanning", folders: 1, files: 1 });
    await screen.findByText("Scanning: 1 file so far");
    fake.scan({ rev: 3, path: ART, state: "missing", folders: 0, files: 0 });
    await screen.findByText("Folder not found");
    fake.scan({ rev: 4, path: ART, state: "watching", folders: 2, files: 61 });
    await screen.findByText("Watching");
    fake.scan({ rev: 5, path: ART, state: "ready", folders: 2, files: 61 });
    await vi.waitFor(() => expect(screen.queryByText("Watching")).toBeNull());
    expect(screen.queryByText(/Scanning|Folder not found/)).toBeNull();
  });

  it("says why a folder was refused, until the banner is closed", async () => {
    const { fake, add } = await opened();
    fake.pick("\\\\nas\\art");
    fireEvent.click(add);
    await screen.findByText(/\\\\nas\\art is on a network drive/);
    expect(screen.getByText("This folder cannot be a library folder")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Close" }));
    await vi.waitFor(() => expect(screen.queryByText(/network drive/)).toBeNull());
  });

  it("removes a folder with its button once asked, naming its files and what is kept (board 170)", async () => {
    const { api, fake, add } = await opened();
    const { LeavingDialogs } = await import("./LeavingDialogs");
    render(<LeavingDialogs />);
    fake.pick(ART);
    fireEvent.click(add);
    await screen.findByText(ART);
    fireEvent.click(screen.getByRole("button", { name: `Remove from library: ${ART}` }));
    const question = await screen.findByRole("dialog", { name: "Remove “Art” from the library?" });
    expect(within(question).getByText(/^The 60 files stay on disk, with their tags, notes and sources/)).toBeTruthy();
    expect(within(question).getAllByRole("button")[0]?.textContent).toBe("Cancel");
    fireEvent.click(within(question).getByRole("button", { name: "Remove from library" }));
    await vi.waitFor(() => expect(screen.queryByText(ART)).toBeNull());
    expect(api.removeLibraryDir).toHaveBeenCalledWith(ART);
  });

  it("removes nothing when the question is cancelled", async () => {
    const { api, fake, add } = await opened();
    const { LeavingDialogs } = await import("./LeavingDialogs");
    render(<LeavingDialogs />);
    fake.pick(ART);
    fireEvent.click(add);
    await screen.findByText(ART);
    fireEvent.click(screen.getByRole("button", { name: `Remove from library: ${ART}` }));
    const question = await screen.findByRole("dialog");
    fireEvent.click(within(question).getByRole("button", { name: "Cancel" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(api.removeLibraryDir).not.toHaveBeenCalled();
  });

  it("moves to the other section from the list at the left", async () => {
    await opened();
    const sections = within(screen.getByRole("navigation", { name: "Sections of the settings" }));
    fireEvent.click(sections.getByRole("button", { name: "Files" }));
    await screen.findByRole("switch", { name: "Allow deleting files" });
    expect(screen.queryByRole("button", { name: "Add a folder" })).toBeNull();
  });

  it("says each overlap with the app's folders made before, with the way to the section that moves it (board 160)", async () => {
    const { fake } = await startedApp();
    fake.overlaps([
      { library: "D:\\Refs", folder: "D:\\Refs\\models", which: "models", inside: true },
      { library: "D:\\Art", folder: "D:\\Art\\.reflib", which: "data", inside: true },
    ]);
    const lib = await import("../library");
    lib.start();
    await openSettingsAt();
    await screen.findByText(
      "The library folder D:\\Refs holds the models folder D:\\Refs\\models. Your files there are kept in the file log; move the models folder out of the library.",
    );
    expect(screen.getAllByText("Folders overlap")).toHaveLength(2);
    expect(
      screen.getByText(
        "The library folder D:\\Art holds the data folder D:\\Art\\.reflib. Move the data folder out of the library.",
      ),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Move the models folder" }));
    const set = await import("../settings");
    expect(set.section.value).toBe("models");
  });
});
