// Several tags merged into one (board 74), over a fake API: picked with Ctrl
// and a click, the panel of the tags picked, the name kept, two kinds
// refused, a name another tag has offered to be picked too, the menu of a
// picked row, and Escape.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const type = (field: HTMLElement, text: string): boolean => fireEvent.input(field, { target: { value: text } });

/** The app started with four tags, the manager open in its tab and drawn. */
async function opened() {
  const app = await startedApp(async (api) => {
    await api.addNewTag([101, 102, 103], "rim light");
    await api.addNewTag([103, 104], "rim lite");
    await api.addNewTag([105], "backlight");
    await api.addNewTag([], "glow");
  });
  const tabs = await import("../tabs");
  const { TagManager } = await import("./TagManager");
  tabs.openTags();
  render(<TagManager />);
  await screen.findByRole("grid", { name: "Tags" });
  await vi.waitFor(() => expect(tableNames()).toEqual(["rim light", "rim lite", "backlight", "glow"]));
  return app;
}

/** The tag table's row of a tag. */
const row = (name: string): HTMLElement => {
  const cell = within(screen.getByRole("grid", { name: "Tags" })).getByText(name);
  const found = cell.closest<HTMLElement>("[role=row]");
  if (!found) throw new Error(`no row for ${name}`);
  return found;
};

const tableNames = (): string[] =>
  within(screen.getByRole("grid", { name: "Tags" }))
    .queryAllByRole("row")
    .slice(1)
    .map((r) => r.querySelector("[role=gridcell]")?.textContent ?? "");

/** Chooses the first tag and picks the others beside it with Ctrl and a click. */
function pick(first: string, ...more: string[]): void {
  fireEvent.click(row(first));
  for (const name of more) fireEvent.click(row(name), { ctrlKey: true });
}

describe("merging several tags (board 74)", () => {
  it("picks with Ctrl and a click, keeps the tag on most files, and merges at once as one call", async () => {
    const { api } = await opened();
    pick("rim lite", "rim light", "backlight");
    await screen.findByText(/^3 of \d+ tags selected$/);
    expect(row("rim lite").getAttribute("aria-selected")).toBe("true");
    expect(row("backlight").getAttribute("aria-selected")).toBe("true");
    expect(row("glow").getAttribute("aria-selected")).toBe("false");
    fireEvent.click(row("backlight"), { ctrlKey: true });
    await screen.findByText(/^2 of \d+ tags selected$/);
    expect(row("backlight").getAttribute("aria-selected")).toBe("false");
    fireEvent.click(row("backlight"), { ctrlKey: true });
    await screen.findByText(/^3 of \d+ tags selected$/);
    const picked = within(screen.getByRole("table", { name: "Tags selected" })).queryAllByRole("row");
    expect(picked.slice(1).map((r) => r.querySelector("[role=cell]")?.textContent)).toEqual([
      "rim light",
      "rim lite",
      "backlight",
    ]);
    screen.getByText('rim lite, backlight become other names of "rim light"');
    fireEvent.click(screen.getByRole("button", { name: 'Merge 3 tags into "rim light"' }));
    expect(screen.queryByRole("dialog")).toBeNull();
    await vi.waitFor(() => expect(api.mergeManyTags).toHaveBeenCalledWith([2, 3], 1, ""));
    await vi.waitFor(() => expect(tableNames()).toEqual(["rim light", "glow"]));
    expect(screen.queryByText(/^3 of \d+ tags selected$/)).toBeNull();
    expect(await screen.findByRole("textbox", { name: "Name" })).toHaveProperty("value", "rim light");
  });

  it("picks a run with Shift and a click, and every tag with Ctrl+A (board 76)", async () => {
    await opened();
    fireEvent.click(row("rim lite"));
    fireEvent.click(row("glow"), { shiftKey: true });
    await screen.findByText(/^3 of \d+ tags selected$/);
    expect(row("rim light").getAttribute("aria-selected")).toBe("false");
    expect(row("backlight").getAttribute("aria-selected")).toBe("true");
    fireEvent.keyDown(row("glow"), { key: "a", ctrlKey: true });
    await screen.findByText(/^4 of \d+ tags selected$/);
    expect(row("rim light").getAttribute("aria-selected")).toBe("true");
  });

  it("keeps another name picked, or one typed, and offers to pick the tag that has it", async () => {
    const { api } = await opened();
    pick("rim light", "rim lite");
    fireEvent.click(await screen.findByRole("button", { name: "rim light" }));
    fireEvent.click(await screen.findByRole("menuitemradio", { name: /Another name/ }));
    const field = await screen.findByRole("textbox", { name: "Keep the name" });
    type(field, "Glow");
    await screen.findByText('"glow" is a general tag already, on no file.');
    expect(screen.getByRole("button", { name: 'Merge 2 tags into "Glow"' })).toHaveProperty("disabled", true);
    fireEvent.click(screen.getByRole("button", { name: 'Pick "glow" too' }));
    await screen.findByText(/^3 of \d+ tags selected$/);
    fireEvent.click(screen.getByRole("button", { name: 'Merge 3 tags into "glow"' }));
    await vi.waitFor(() => expect(api.mergeManyTags).toHaveBeenCalledWith([1, 2], 4, ""));
  });

  it("renames the tag kept to a name typed, in the same call", async () => {
    const { api } = await opened();
    pick("rim light", "rim lite");
    fireEvent.click(await screen.findByRole("button", { name: "rim light" }));
    fireEvent.click(await screen.findByRole("menuitemradio", { name: /Another name/ }));
    type(await screen.findByRole("textbox", { name: "Keep the name" }), "  back  light ");
    screen.getByText('The 2 names become other names of "back light".');
    fireEvent.click(screen.getByRole("button", { name: 'Merge 2 tags into "back light"' }));
    await vi.waitFor(() => expect(api.mergeManyTags).toHaveBeenCalledWith([2], 1, "back light"));
    await vi.waitFor(() => expect(tableNames()).toContain("back light"));
  });

  it("disables the button for tags of two kinds, with the reason", async () => {
    const { api } = await opened();
    await api.setTagKind(3, "artist");
    const tm = await import("../tagmanager");
    await tm.load();
    pick("rim light", "backlight");
    await screen.findByText(/^2 of \d+ tags selected$/);
    screen.getByText(/These are of 2 kinds, General, Artist\./);
    expect(screen.getByRole("button", { name: "Merge 2 tags" })).toHaveProperty("disabled", true);
  });

  it("keeps Merge the panel's primary button, Clear quiet and last (board 113, D4)", async () => {
    await opened();
    pick("rim light", "rim lite");
    await screen.findByText(/^2 of \d+ tags selected$/);
    const merge = screen.getByRole("button", { name: 'Merge 2 tags into "rim light"' });
    const clear = screen.getByRole("button", { name: "Clear" });
    expect(merge.classList.contains("ap-btn--primary")).toBe(true);
    expect(clear.classList.contains("ap-btn--primary")).toBe(false);
    expect(merge.compareDocumentPosition(clear) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });

  it("opens the menu of a picked row, and Escape clears the picks", async () => {
    await opened();
    pick("rim light", "rim lite");
    await screen.findByText(/^2 of \d+ tags selected$/);
    fireEvent.contextMenu(row("glow"));
    expect(screen.queryByRole("menu", { name: "Tags selected" })).toBeNull();
    fireEvent.contextMenu(row("rim lite"));
    const menu = await screen.findByRole("menu", { name: "Tags selected" });
    fireEvent.click(within(menu).getByRole("menuitem", { name: "Merge the 2 selected…" }));
    await vi.waitFor(() =>
      expect(document.activeElement).toBe(screen.getByRole("button", { name: 'Merge 2 tags into "rim light"' })),
    );
    fireEvent.keyDown(document.activeElement ?? document.body, { key: "Escape" });
    await vi.waitFor(() => expect(screen.queryByText(/^2 of \d+ tags selected$/)).toBeNull());
    expect(await screen.findByRole("textbox", { name: "Name" })).toHaveProperty("value", "rim lite");
    expect(row("rim light").getAttribute("aria-selected")).toBe("false");
  });
});
