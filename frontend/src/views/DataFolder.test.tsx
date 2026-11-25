// The section "Data and thumbnails" of the settings, over a fake API: the
// data folder with its size, opening and moving it, and the old folder a
// move kept, named until the note is hidden.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { DataFolderInfo } from "../api";
import { startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const OLD = "C:\\Users\\me\\AppData\\Local\\reflib";
const NEW = "D:\\RefData";

/** The settings open on "Data and thumbnails", the data folder as given. */
async function opened(data: Partial<DataFolderInfo> = {}) {
  const { api, fake } = await startedApp();
  fake.dataFolder(data);
  const folder = await import("../datafolder");
  folder.target.value = null;
  folder.refused.value = null;
  const set = await import("../settings");
  const { Settings } = await import("./Settings");
  set.show();
  render(<Settings />);
  fireEvent.click(await screen.findByRole("button", { name: "Data and thumbnails" }));
  await screen.findByText(/ · 2/);
  return { api, fake, folder };
}

describe("Settings, data folder", () => {
  it("shows where the data folder is and opens it", async () => {
    const { api } = await opened();
    fireEvent.click(screen.getByRole("button", { name: "Open" }));
    await vi.waitFor(() => expect(api.openDataFolder).toHaveBeenCalled());
  });

  it("asks before it moves, and Cancel moves nothing", async () => {
    const { api, fake } = await opened();
    fake.pick(NEW);
    fireEvent.click(screen.getByRole("button", { name: "Move" }));
    await screen.findByText("Move the data folder?");
    expect(screen.getByText(NEW)).toBeTruthy();
    expect(screen.getByText(/The old folder is kept as it is/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
    await vi.waitFor(() => expect(screen.queryByText("Move the data folder?")).toBeNull());
    expect(api.moveDataFolder).not.toHaveBeenCalled();

    fireEvent.click(screen.getByRole("button", { name: "Move" }));
    fireEvent.click(await screen.findByRole("button", { name: "Move and restart" }));
    await vi.waitFor(() => expect(api.moveDataFolder).toHaveBeenCalledWith(NEW));
  });

  it("says why a folder was refused", async () => {
    const { api, fake } = await opened();
    fake.pick(NEW);
    fake.refuse("move_has_library");
    fireEvent.click(screen.getByRole("button", { name: "Move" }));
    await screen.findByText("The data folder cannot move there.");
    expect(api.moveDataFolder).not.toHaveBeenCalled();
  });

  it("names the old folder a move kept until the note is hidden, and opens it", async () => {
    const { api } = await opened({ path: NEW, keptCopy: OLD, keptBytes: 4096 });
    await screen.findByText("The old data folder was kept.");
    expect(screen.getByText(new RegExp(`no longer uses C:\\\\Users\\\\me\\\\AppData\\\\Local\\\\reflib`))).toBeTruthy();
    const note = screen.getByText("The old data folder was kept.").closest(".ap-banner");
    const open = [...(note?.querySelectorAll("button") ?? [])].find((b) => b.textContent === "Open");
    if (!(open instanceof HTMLButtonElement)) throw new Error("the note has no button");
    fireEvent.click(open);
    await vi.waitFor(() => expect(api.openKeptCopy).toHaveBeenCalled());
    fireEvent.click(screen.getByRole("button", { name: "Hide this note" }));
    await vi.waitFor(() => expect(screen.queryByText("The old data folder was kept.")).toBeNull());
    expect(api.hideKeptCopy).toHaveBeenCalled();
  });

  it("says when a move did not happen", async () => {
    await opened({ moveFailed: "check_failed" });
    await screen.findByText("The data folder was not moved.");
    expect(screen.getByText(/A copy did not pass its check/)).toBeTruthy();
  });

  it("tells how a move went on the first start after it", async () => {
    const { fake, folder } = await opened();
    const { notice } = await import("../notice");
    fake.dataFolder({ moved: true, keptCopy: OLD, keptBytes: 4096 });
    await folder.announce();
    expect(notice.value).toEqual({ kind: "dataMoved" });
    fake.dataFolder({ moveFailed: "copy_failed" });
    await folder.announce();
    expect(notice.value).toEqual({ kind: "dataNotMoved" });
  });
});
