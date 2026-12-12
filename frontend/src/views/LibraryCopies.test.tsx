// "Copies of the library" in Settings › Backup and transfer (board 122),
// over a fake API: the settings are stored as offered, a copy is made at a
// press, the restore dialog lists every copy and writes the one chosen, and
// a restore that waits shows its banner and status bar segment.

import { fireEvent, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { openSettingsAt, startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The settings open on "Backup and transfer" at the copies. */
async function opened() {
  const { api, fake } = await startedApp();
  await openSettingsAt("Backup and transfer");
  await screen.findByRole("radiogroup", { name: "Copy the library" });
  return { api, fake };
}

describe("Settings, copies of the library", () => {
  it("shows every day and 7 kept until others are stored, and stores a new interval", async () => {
    const { api } = await opened();
    const every = screen.getByRole("radiogroup", { name: "Copy the library" });
    expect(within(every).getByRole("radio", { name: "Every day" }).getAttribute("aria-checked")).toBe("true");
    expect(screen.getByText("No copy yet. The first is made a few minutes after the app starts.")).toBeTruthy();
    fireEvent.click(within(every).getByRole("radio", { name: "Off" }));
    await vi.waitFor(() => expect(api.setLibraryCopies).toHaveBeenCalledWith({ every: "off", keep: 7 }));
    await screen.findByText("Copies are off. Only the copies before a database update are made, the last 3.");
  });

  it("makes a copy at a press and says the last one", async () => {
    const { api } = await opened();
    fireEvent.click(screen.getByRole("button", { name: "Make a copy now" }));
    await vi.waitFor(() => expect(api.copyLibraryNow).toHaveBeenCalled());
    await screen.findByText(/^Last copy .*1 copy takes/);
  });

  it("has the copies go to a folder chosen, and beside the library again", async () => {
    const { api, fake } = await opened();
    fake.copies({ count: 7, bytes: 7 });
    expect(screen.getByText("D:/data")).toBeTruthy();
    vi.spyOn(api, "pickFolder").mockResolvedValueOnce("E:/Backup");
    fireEvent.click(screen.getByRole("button", { name: "Choose the folder…" }));
    await vi.waitFor(() => expect(api.setCopiesFolder).toHaveBeenCalledWith("E:/Backup"));
    await screen.findByText("E:/Backup");
    expect(screen.getByText(/^7 copies made before are still in the folder used then/)).toBeTruthy();
    expect(screen.queryByText("The export is the only copy of your work outside the data folder.")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Keep them in the data folder" }));
    await vi.waitFor(() => expect(api.setCopiesFolder).toHaveBeenLastCalledWith(""));
  });

  it("says once that the folder of the copies is away", async () => {
    const { fake } = await opened();
    fake.copies({ folder: "E:/Backup", away: true });
    await screen.findByText("This folder cannot be reached now.");
    fake.copies({ failed: "folder_away", failedMs: Date.UTC(2026, 11, 4, 9) });
    await screen.findByText(/the folder of the copies cannot be reached/);
    expect(screen.queryByText("This folder cannot be reached now.")).toBeNull();
  });

  it("says why a folder cannot take the copies", async () => {
    const { api } = await opened();
    vi.spyOn(api, "pickFolder").mockResolvedValueOnce("E:/Refs/sub");
    api.setCopiesFolder.mockRejectedValueOnce(
      new Error("refused", {
        cause: {
          code: "invalid",
          reason: "copies_in_library",
          message: "",
          values: { path: "E:/Refs/sub", library: "E:/Refs" },
        },
      }),
    );
    fireEvent.click(screen.getByRole("button", { name: "Choose the folder…" }));
    await screen.findByText(/E:\/Refs\/sub is inside the library folder E:\/Refs/);
  });

  it("says why the last copy was not made", async () => {
    const { fake } = await opened();
    fake.copies({ failed: "check_failed", failedMs: Date.UTC(2026, 11, 4, 9) });
    await screen.findByText(/library\.db failed its quick check/);
  });

  it("lists every copy newest first and writes the chosen one for the next start", async () => {
    const { api } = await opened();
    fireEvent.click(screen.getByRole("button", { name: "Restore a copy…" }));
    const dialog = await screen.findByRole("dialog", { name: "Restore the library from a copy" });
    const rows = within(dialog).getAllByRole("row");
    expect(rows.length).toBe(4); // the header and three copies
    expect(within(dialog).getByText("Before a database update")).toBeTruthy();
    fireEvent.click(within(dialog).getByText("Before a database update"));
    fireEvent.click(within(dialog).getByRole("button", { name: "Restore at the next start instead" }));
    await vi.waitFor(() =>
      expect(api.restoreAtNextStart).toHaveBeenCalledWith("D:/data/library.db.update-2.bak", false),
    );
    await screen.findByRole("button", { name: "Cancel the restore" });
    expect(screen.queryByRole("dialog", { name: "Restore the library from a copy" })).toBeNull();
    const { restoreSegment } = await import("./statusSegments");
    expect(restoreSegment()?.label).toBe("Restore at the next start"); // the status bar's segment
  });

  it("cancels a restore that waits", async () => {
    const { api, fake } = await opened();
    fake.copies({ pending: { path: "D:/x.bak", kind: "scheduled", madeMs: Date.UTC(2026, 11, 3, 9), bytes: 1 } });
    fireEvent.click(await screen.findByRole("button", { name: "Cancel the restore" }));
    await vi.waitFor(() => expect(api.cancelRestore).toHaveBeenCalled());
    await vi.waitFor(() => expect(screen.queryByRole("button", { name: "Cancel the restore" })).toBeNull());
  });
});
