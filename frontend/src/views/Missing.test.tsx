// The missing files as they are drawn (design board 18), over a fake API:
// the row in the sidebar, the list over the open folder, choosing, removing.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { MissingFile } from "../api";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

const DAY = 24 * 3600 * 1000;
const PICTURES = "C:\\Users\\me\\Pictures";
const DOWNLOADS = "C:\\Users\\me\\Downloads";
const lost: MissingFile[] = [
  {
    id: 501,
    name: "old.png",
    dirPath: "D:\\Refs\\Lighting",
    size: 2048,
    seenMs: 10 * DAY,
    missingMs: 10 * DAY,
    away: "",
  },
  {
    id: 502,
    name: "gone.jpg",
    dirPath: "D:\\Refs\\Lighting",
    size: 4096,
    seenMs: 9 * DAY,
    missingMs: 9 * DAY,
    away: "",
  },
];

/** Answers the question before removing: it can't be undone, so it is asked (board 42). */
async function confirmRemove(count: number): Promise<void> {
  const title = count === 1 ? "Remove 1 file from the library?" : `Remove ${count} files from the library?`;
  const question = await screen.findByRole("dialog", { name: title });
  fireEvent.click(within(question).getByRole("button", { name: `Remove ${count} from library` }));
}

/** The app with two missing files, the sidebar, the folder, the status line and the toast drawn. */
async function started() {
  const st = await startedApp();
  st.fake.lost(lost, [502]);
  const missing = await import("../missing");
  missing.listen();
  const { Sidebar } = await import("./Sidebar");
  const { Folder } = await import("./Folder");
  const { WindowStatus } = await import("./WindowStatus");
  const { Notice } = await import("./Notice");
  render(
    <>
      <Sidebar />
      <Folder />
      <WindowStatus />
      <Notice />
    </>,
  );
  return { ...st, missing };
}

/** The app with the two missing files and one more on a drive that is not connected. */
async function startedAway() {
  const st = await started();
  const away: MissingFile = {
    id: 601,
    name: "kyoto.jpg",
    dirPath: "E:\\Photos 2019",
    size: 4096,
    seenMs: 8 * DAY,
    missingMs: 8 * DAY,
    away: "drive",
  };
  st.fake.lost([...lost, away], [502]);
  fireEvent.click(await screen.findByRole("button", { name: /Missing files/ }));
  await screen.findByText("kyoto.jpg");
  return st;
}

describe("missing files by folder (board 170)", () => {
  it("are grouped by folder, the drive away a muted group with its reason and a warn banner", async () => {
    await startedAway();
    const table = screen.getByRole("grid", { name: "Missing files" });
    expect(within(table).getByRole("rowgroup", { name: "E:\\Photos 2019" })).toBeTruthy();
    expect(within(table).getByText("The drive E: is not connected")).toBeTruthy();
    expect(within(table).getByText("Moved or deleted")).toBeTruthy();
    expect(
      screen.getByText(
        "Drive E: is not connected. Its 1 file is not missing; it comes back when the drive is plugged in.",
      ),
    ).toBeTruthy();
  });

  it("never choose a file whose drive is away, by Select all or a click", async () => {
    const { missing } = await startedAway();
    fireEvent.click(screen.getByText("kyoto.jpg"));
    expect(missing.chosen.value.size).toBe(0);
    fireEvent.click(screen.getByRole("button", { name: "Select all 2" }));
    expect([...missing.chosen.value].sort()).toEqual([501, 502]);
  });

  it("ask naming the folders and saying the files away are not in it", async () => {
    await startedAway();
    fireEvent.click(screen.getByRole("button", { name: "Select all 2" }));
    fireEvent.click(screen.getByRole("button", { name: "Remove from the library" }));
    const question = await screen.findByRole("dialog", { name: "Remove 2 files from the library?" });
    expect(within(question).getByText("2 files from D:\\Refs\\Lighting.")).toBeTruthy();
    expect(within(question).getByText(/^The 1 file that cannot be reached is not in this/)).toBeTruthy();
  });

  it("give both counts in the toast when some were on disk again", async () => {
    await started();
    fireEvent.click(await screen.findByRole("button", { name: /Missing files/ }));
    fireEvent.click(await screen.findByRole("button", { name: "Select all 2" }));
    fireEvent.click(screen.getByRole("button", { name: "Remove from the library" }));
    await confirmRemove(2);
    expect(
      await screen.findByText("1 missing file removed from the library; 1 was on disk again and kept"),
    ).toBeTruthy();
  });
});

describe("missing files", () => {
  it("say when they could not be read, and Try again reads them", async () => {
    const { api } = await started();
    api.missing.mockRejectedValueOnce(new Error("the library is busy"));
    fireEvent.click(await screen.findByRole("button", { name: /Missing files/ }));
    expect(await screen.findByText("The missing files could not be read")).toBeTruthy();
    expect(screen.queryByText("Reading the missing files")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(await screen.findByText("old.png")).toBeTruthy();
    expect(screen.queryByText("The missing files could not be read")).toBeNull();
  });

  it("are counted in the sidebar and listed over the open folder", async () => {
    const { missing } = await started();
    const row = await screen.findByRole("button", { name: /Missing files/ });
    fireEvent.click(row);
    expect(await screen.findByText("2 files are no longer where they were.")).toBeTruthy();
    expect(screen.getByText("old.png")).toBeTruthy();
    expect(screen.getByText("2 missing files, 0 selected")).toBeTruthy();
    const table = screen.getByRole("grid", { name: "Missing files" });
    const heads = within(table).getAllByRole("columnheader");
    expect(heads.map((h) => h.textContent)).toEqual(["", "Name", "Where it was", "Last seen", "Size"]);
    expect(heads[4]?.className).toContain("is-end");
    fireEvent.click(row);
    expect(missing.shown.value).toBe(false);
  });

  it("are a row of To sort out, a level 3 section that folds and keeps its fold (board 65)", async () => {
    await started();
    const section = await screen.findByRole("region", { name: "To sort out" });
    expect(section.classList.contains("ap-disclosure--l3")).toBe(true);
    const row = within(section).getByRole("button", { name: /Missing files/ });
    expect(row.querySelector(".ap-icon")).not.toBeNull();
    const folds = await import("../folds");
    fireEvent.click(within(section).getByRole("button", { name: "To sort out" }));
    await vi.waitFor(() => expect(folds.isFolded("work")).toBe(true));
    expect(screen.queryByRole("button", { name: /Missing files/ })).toBeNull();
  });

  it("are chosen and removed; one back on disk is kept and the toast says so", async () => {
    const { api, missing } = await started();
    fireEvent.click(await screen.findByRole("button", { name: /Missing files/ }));
    fireEvent.click(await screen.findByText("old.png"));
    expect(screen.getByText("2 missing files, 1 selected")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Remove from the library" }));
    await confirmRemove(1);
    await vi.waitFor(() => expect(missing.list.value?.map((f) => f.id)).toEqual([502]));
    expect(api.removeMissing).toHaveBeenCalledWith([501]);
    expect(await screen.findByText("1 missing file removed from the library")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Select all 1" }));
    fireEvent.click(screen.getByRole("button", { name: "Remove from the library" }));
    await confirmRemove(1);
    expect(await screen.findByText(/1 file is on disk again, so it was kept/)).toBeTruthy();
    expect(missing.list.value?.map((f) => f.id)).toEqual([502]);
  });

  it("asks first, saying it can't be undone, with Cancel first; Cancel removes nothing", async () => {
    const { api, missing } = await started();
    fireEvent.click(await screen.findByRole("button", { name: /Missing files/ }));
    fireEvent.click(await screen.findByRole("button", { name: "Select all 2" }));
    fireEvent.click(screen.getByRole("button", { name: "Remove from the library" }));
    const question = await screen.findByRole("dialog", { name: "Remove 2 files from the library?" });
    expect(
      within(question).getByText(/^This can't be undone\. Their tags, notes and sources go with them/),
    ).toBeTruthy();
    // A modal dialog focuses its first button: Cancel comes before the removal.
    expect(within(question).getAllByRole("button")[0]?.textContent).toBe("Cancel");
    fireEvent.click(within(question).getByRole("button", { name: "Cancel" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(api.removeMissing).not.toHaveBeenCalled();
    expect(missing.list.value?.length).toBe(2);
  });

  it("look again walks the library folders and reads the list when the last walk ends", async () => {
    const { api, fake, missing } = await started();
    await api.addLibraryDir(PICTURES);
    await api.addLibraryDir(DOWNLOADS);
    fireEvent.click(await screen.findByRole("button", { name: /Missing files/ }));
    await screen.findByText("old.png");
    fireEvent.click(screen.getByRole("button", { name: "Look again" }));
    await vi.waitFor(() => expect(api.libraryDirs).toHaveBeenCalled());
    await Promise.resolve();
    expect(missing.looking.value).toBe(true);
    fake.lost([]);
    fake.scan({ rev: 1, path: PICTURES, state: "watching", folders: 1, files: 0 });
    await Promise.resolve();
    expect(missing.looking.value).toBe(true);
    fake.scan({ rev: 2, path: DOWNLOADS, state: "watching", folders: 1, files: 0 });
    expect(await screen.findByText(/No file is missing/)).toBeTruthy();
    await vi.waitFor(() => expect(missing.looking.value).toBe(false));
  });

  it("look again ends when there is no library folder to walk", async () => {
    const { api, missing } = await started();
    await missing.lookAgain();
    expect(api.rescan).toHaveBeenCalled();
    await vi.waitFor(() => expect(missing.looking.value).toBe(false));
  });

  it("are left when another folder opens", async () => {
    const { s, missing } = await started();
    fireEvent.click(await screen.findByRole("button", { name: /Missing files/ }));
    await screen.findByText("old.png");
    await s.openDir(7);
    expect(missing.shown.value).toBe(false);
  });
});

describe("the missing files over a folder that changes", () => {
  it("stay shown when the open folder is read again after a change on disk, and go when another folder opens", async () => {
    const { s, missing } = await started();
    fireEvent.click(await screen.findByRole("button", { name: /Missing files/ }));
    await screen.findByText("old.png");
    const before = s.location.value;
    s.changedOnDisk([4]);
    await vi.waitFor(() => expect(s.location.value).not.toBe(before));
    expect(missing.shown.value).toBe(true);
    await s.openDir(7);
    expect(missing.shown.value).toBe(false);
  });
});
