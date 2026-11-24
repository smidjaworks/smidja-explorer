// The library folders in the settings as they are drawn, over a fake API.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { controlsOf } from "../test/fakeApi";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const ART = "C:\\Users\\me\\Pictures\\Art";

/** The settings open on their first section, over a new fake disk. */
async function opened() {
  vi.resetModules();
  const api = vi.mocked(await import("../api"));
  const fake = controlsOf(api);
  fake.reset();
  const s = await import("../state");
  const set = await import("../settings");
  const lib = await import("../library");
  const { Settings } = await import("./Settings");
  s.start();
  lib.start();
  await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
  set.show();
  render(<Settings />);
  const add = await screen.findByRole("button", { name: "Add a folder" });
  return { api, fake, lib, add };
}

describe("Settings, library folders", () => {
  it("opens on the folders and lists what is added", async () => {
    const { fake, add } = await opened();
    expect(screen.getByRole("heading", { name: "Library folders" })).toBeTruthy();
    expect(screen.queryByText(ART)).toBeNull();

    fake.pick(ART);
    fireEvent.click(add);
    await screen.findByText(ART);
    expect(screen.getByText("60 files")).toBeTruthy();
    expect(screen.getByText("Waiting to be scanned")).toBeTruthy();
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

  it("removes a folder with its button", async () => {
    const { api, fake, add } = await opened();
    fake.pick(ART);
    fireEvent.click(add);
    await screen.findByText(ART);
    fireEvent.click(screen.getByRole("button", { name: "Remove" }));
    await vi.waitFor(() => expect(screen.queryByText(ART)).toBeNull());
    expect(api.removeLibraryDir).toHaveBeenCalledWith(ART);
  });

  it("moves to the other section from the list at the left", async () => {
    await opened();
    fireEvent.click(screen.getByRole("button", { name: "Files" }));
    await screen.findByRole("switch", { name: "Allow deleting files" });
    expect(screen.queryByRole("button", { name: "Add a folder" })).toBeNull();
  });
});
