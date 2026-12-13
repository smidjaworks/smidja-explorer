// Settings › Storage (board 70), over a fake API: the quick part at once,
// library.db by table and the duplicates once storage.measured says the
// slow part is there, "Measure again", and the actions, only those that
// exist.

import { fireEvent, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { controlsOf } from "../test/fakeApi";
import { openSettingsAt, startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The settings open on Storage, with the quick part drawn. */
async function opened() {
  const { api } = await startedApp();
  await openSettingsAt("Storage");
  await screen.findByRole("table", { name: "Data folder" });
  return { api, fake: controlsOf(api) };
}

const table = (name: string): HTMLElement => screen.getByRole("table", { name });
const rowOf = (tableName: string, text: string): HTMLElement => {
  const row = within(table(tableName))
    .getAllByRole("row")
    .find((r) => r.textContent?.includes(text));
  if (!row) throw new Error(`no row with ${text} in ${tableName}`);
  return row;
};

describe("Settings, storage", () => {
  it("comes after Thumbnails and shows the facts and the drives at once", async () => {
    await opened();
    const names = screen.getAllByRole("button").map((b) => b.textContent);
    expect(names.indexOf("Storage")).toBe(names.indexOf("Thumbnails") + 1);
    expect(screen.getAllByRole("heading", { name: "Your pictures" })).toHaveLength(1); // the part
    expect(screen.getAllByText("Your pictures")).toHaveLength(2); // and the fact's term (Facts)
    expect(screen.getByText("Measuring")).toBeTruthy();
    expect(screen.getByText(/Under 10 % free/)).toBeTruthy();
    expect(screen.getAllByRole("progressbar")).toHaveLength(2);
  });

  it("lists the pictures by folder and by format", async () => {
    await opened();
    expect(rowOf("Library folders", "D:\\Refs").textContent).toContain("JPEG");
    expect(rowOf("By format", "Videos").textContent).toContain("MP4");
  });

  it("fills in library.db by table and the duplicates when the slow part is there", async () => {
    const { fake } = await opened();
    expect(screen.getByText(/Measuring each table/)).toBeTruthy();
    expect(screen.queryByRole("table", { name: "library.db by table" })).toBeNull();
    fake.storageMeasured();
    await screen.findByRole("table", { name: "library.db by table" });
    expect(rowOf("library.db by table", "files")).toBeTruthy();
    expect(rowOf("What can be won back", "Exact duplicates").textContent).toContain("38 groups");
    expect(within(rowOf("Data folder", "Thumbnails, large size")).queryByRole("button")).toBeNull();
    expect(rowOf("Data folder", "Thumbnails, large size").textContent).not.toContain("proposed");
  });

  it("draws each list largest first and sorts it by a press on a header", async () => {
    await opened();
    const folders = (): string[] =>
      within(table("Library folders"))
        .getAllByRole("row")
        .slice(1)
        .map((r) => within(r).getAllByRole("cell")[0]?.textContent ?? "");
    const size = within(table("Library folders")).getByRole("columnheader", { name: /Size/ });
    expect(size.getAttribute("aria-sort")).toBe("descending");
    expect(folders()).toEqual(["D:\\Refs", "D:\\Inspiration"]);
    fireEvent.click(within(size).getByRole("button"));
    expect(size.getAttribute("aria-sort")).toBe("ascending");
    expect(folders()).toEqual(["D:\\Inspiration", "D:\\Refs"]);
    const name = within(table("Library folders")).getByRole("columnheader", { name: /Library folder/ });
    fireEvent.click(within(name).getByRole("button"));
    expect(name.getAttribute("aria-sort")).toBe("ascending");
    expect(size.getAttribute("aria-sort")).toBeNull();
    expect(folders()).toEqual(["D:\\Inspiration", "D:\\Refs"]);
  });

  it("measures again on the button", async () => {
    const { api } = await opened();
    fireEvent.click(screen.getByRole("button", { name: "Measure again" }));
    await vi.waitFor(() => expect(api.measureStorage).toHaveBeenCalled());
  });

  it("runs the actions that exist today and offers no other", async () => {
    const { api, fake } = await opened();
    fake.storageMeasured();
    await screen.findByRole("table", { name: "library.db by table" });
    fireEvent.click(
      within(rowOf("Data folder", "Thumbnails, normal size")).getByRole("button", { name: "Clean up now" }),
    );
    await vi.waitFor(() => expect(api.cleanUpThumbs).toHaveBeenCalled());
    fireEvent.click(within(rowOf("Data folder", "File log")).getByRole("button", { name: "Show in Explorer" }));
    await vi.waitFor(() => expect(api.revealFileLog).toHaveBeenCalled());
    fireEvent.click(screen.getByRole("button", { name: "Open the models folder" }));
    await vi.waitFor(() => expect(api.revealModelsFolder).toHaveBeenCalled());
    expect(within(rowOf("Data folder", "Copies made before")).queryByRole("button")).toBeNull();
  });
});
