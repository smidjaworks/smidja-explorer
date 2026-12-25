// The duplicates as they are drawn (design board 12), over a fake API: the
// row in the sidebar that opens their tab, the groups and the cards, a chain
// whose far copy stays, the move asked first with its toast or its results,
// deleting switched off, and no duplicates.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { DuplicateGroup } from "../api";
import { startedApp } from "../test/app";
import { dupCopy, dupGroup, dupRow } from "../test/fakeDuplicates";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

const exact = (): DuplicateGroup =>
  dupGroup(true, [dupCopy(dupRow(1, "hands.png")), dupCopy(dupRow(2, "hands copy.png"), { note: "for the cover" })]);

/** 11 like 12, 12 like 13: 13 is no pair of 11, which is kept. */
const chain = (): DuplicateGroup =>
  dupGroup(false, [
    dupCopy(dupRow(11, "aemeath.jpg", 3000), { pairs: [12], siteName: "Pixiv" }),
    dupCopy(dupRow(12, "8841_p0.jpg", 2000), { pairs: [11, 13] }),
    dupCopy(dupRow(13, "image (14).webp", 1000), { pairs: [12] }),
  ]);

/** The app with these groups, deleting on or off, the sidebar, the screen and the toast drawn. */
async function started(groups: DuplicateGroup[], allow = true) {
  const app = await startedApp();
  app.fake.duplicates.groups = groups;
  const set = await import("../settings");
  await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
  if (allow) await set.setAllowDelete(true);
  const dupes = await import("../duplicates");
  const tabs = await import("../tabs");
  tabs.start(app.boot.info.value);
  dupes.listen(tabs.duplicatesShown);
  const { Sidebar } = await import("./Sidebar");
  const { Duplicates } = await import("./Duplicates");
  const { Notice } = await import("./Notice");
  const { PictureMenu } = await import("./PictureMenu");
  render(
    <>
      <Sidebar />
      <Duplicates />
      <Notice />
      <PictureMenu />
    </>,
  );
  return { ...app, dupes, tabs, set };
}

/** Opens the tab from the sidebar and waits for the groups. */
async function open(): Promise<void> {
  fireEvent.click(await screen.findByRole("button", { name: /Duplicates/ }));
  await screen.findByText("In the library folders, the same file first.");
}

/** The card of a copy, found by its name. */
function card(name: string): HTMLElement {
  const found = screen.getByTitle(name).closest<HTMLElement>(".dupes__copy");
  if (!found) throw new Error(`no card for ${name}`);
  return found;
}

/** Every clamped value holds more lines than it shows. */
function longValues(): void {
  vi.spyOn(HTMLElement.prototype, "scrollHeight", "get").mockReturnValue(120);
  vi.spyOn(HTMLElement.prototype, "clientHeight", "get").mockImplementation(function (this: HTMLElement) {
    return this.classList.contains("is-clamped") ? 60 : 120;
  });
}

/** The kinds the groups are listed under, in order: the headings of the table of groups. */
const kinds = (): (string | null)[] =>
  within(screen.getByRole("grid", { name: "Groups of copies" }))
    .getAllByRole("rowgroup")
    .map((g) => g.getAttribute("aria-label"));

describe("a long note", () => {
  it("is shown whole from its button, before the copy goes to the recycle bin", async () => {
    longValues();
    await started([exact()]);
    await open();
    const more = await within(card("hands copy.png")).findByRole("button", { name: "Show all" });
    fireEvent.click(more);
    expect(within(card("hands copy.png")).queryByRole("button", { name: "Show all" })).toBeNull();
    vi.restoreAllMocks();
  });
});

describe("Find similar on a copy (board 71)", () => {
  it("is on each copy's tile and starts its menu, the group kept as it was", async () => {
    const { tabs, dupes } = await started([exact()]);
    await open();
    const copy = card("hands copy.png");
    expect(within(copy).getByRole("button", { name: "Find similar" })).toBeTruthy();
    fireEvent.contextMenu(copy);
    const menu = await screen.findByRole("menu");
    const lines = within(menu).getAllByRole("menuitem");
    expect(lines.map((m) => m.textContent)).toEqual([
      "OpenEnter",
      "Find similarShift S",
      "Like this palette",
      "Show in Explorer",
    ]);
    expect(dupes.cursor.value).toBe(2);
    fireEvent.click(lines[1] ?? menu);
    await vi.waitFor(() => expect(tabs.similarShown()).toBeDefined());
    expect(dupes.current()?.copies.map((c) => c.id)).toEqual([1, 2]);
  });

  it("finds similar to the copy under the cursor with Shift+S", async () => {
    const { api } = await started([exact()]);
    await open();
    fireEvent.keyDown(window, { key: "S", shiftKey: true });
    await vi.waitFor(() => expect(api.findSimilar).toHaveBeenCalled());
    expect(vi.mocked(api.findSimilar).mock.calls[0]?.[0].files).toEqual([1]);
  });
});

describe("the duplicates", () => {
  it("open in a tab from the sidebar, the same file first", async () => {
    const { tabs } = await started([exact(), chain()]);
    await open();
    expect(tabs.activeTab()?.kind).toBe("duplicates");
    expect(kinds()).toEqual(["The same file", "The same picture"]);
    const grid = screen.getByRole("grid", { name: "Groups of copies" });
    const heads = within(grid).getAllByRole("columnheader");
    expect(heads[2]?.className).toContain("is-end");
    expect(grid.querySelector(".ap-heading")?.textContent).toContain("Identical bytes");
    const rows = within(grid).getAllByRole("row").slice(1);
    expect(rows.map((r) => r.getAttribute("aria-selected"))).toEqual(["true", "false"]);
    fireEvent.keyDown(rows[0] ?? grid, { key: "ArrowDown" });
    await vi.waitFor(() => expect(within(grid).getAllByRole("row")[2]?.getAttribute("aria-selected")).toBe("true"));
    fireEvent.keyDown(within(grid).getAllByRole("row")[2] ?? grid, { key: "ArrowUp" });
    await vi.waitFor(() => expect(within(grid).getAllByRole("row")[1]?.getAttribute("aria-selected")).toBe("true"));
    expect(screen.getByText("2 copies of the same file")).toBeTruthy();
    expect(within(card("hands.png")).getByText("The one kept · suggested: the longest on this disk")).toBeTruthy();
    expect(within(card("hands copy.png")).getByText("Goes to the recycle bin")).toBeTruthy();
    expect(within(card("hands copy.png")).getByText('"for the cover"')).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Not a duplicate" })).toBeNull();
  });

  it("keep the answers and the keys at the panel's foot, outside what scrolls with the copies", async () => {
    await started([exact()]);
    await open();
    const panel = card("hands.png").closest<HTMLElement>(".dupes__group");
    const parts = [...(panel?.children ?? [])];
    expect(parts.at(-1)).toBe(screen.getByRole("list", { name: "Keys" }));
    expect(parts.at(-2)).toBe(screen.getByRole("button", { name: "Keep all" }).parentElement);
    expect(parts.at(-3)?.contains(card("hands copy.png"))).toBe(true);
  });

  it("remember a copy's picture that failed, so it is not asked for again", async () => {
    await started([exact()]);
    await open();
    const img = card("hands.png").querySelector("img");
    if (!img) throw new Error("no picture on the card");
    const url = img.getAttribute("src") ?? "";
    fireEvent.error(img);
    const picture = await import("../picture");
    expect(picture.failedPictures.value.has(url)).toBe(true);
    await vi.waitFor(() => expect(card("hands.png").querySelector(`img[src="${url}"]`)).toBeNull());
  });

  it("show a chain's far copy as staying, and keep another copy on request", async () => {
    await started([chain()]);
    await open();
    expect(within(card("aemeath.jpg")).getByText("The one kept · suggested: the largest file")).toBeTruthy();
    expect(within(card("image (14).webp")).getByText(/Stays/)).toBeTruthy();
    const marked = within(card("aemeath.jpg"));
    expect(marked.getByRole("button", { name: "To the recycle bin" }).getAttribute("aria-disabled")).toBe("true");
    expect(marked.getByRole("button", { name: "Not a duplicate" }).getAttribute("aria-disabled")).toBe("true");
    expect(within(card("8841_p0.jpg")).getByRole("button", { name: "Not a duplicate" }).hasAttribute("disabled")).toBe(
      false,
    );
    expect(screen.getByRole("button", { name: "Move the other 1 to the recycle bin" })).toBeTruthy();
    fireEvent.click(within(card("8841_p0.jpg")).getByRole("button", { name: "Keep this one instead" }));
    expect(within(card("8841_p0.jpg")).getByText("The one kept · your choice")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Move the other 2 to the recycle bin" })).toBeTruthy();
  });

  it("move the others after a question with Cancel first", async () => {
    const { api } = await started([exact()]);
    await open();
    fireEvent.click(screen.getByRole("button", { name: "Move the other 1 to the recycle bin" }));
    const dialog = await screen.findByRole("dialog");
    const buttons = within(dialog).getAllByRole("button");
    expect(buttons.map((b) => b.textContent)).toEqual(["Cancel", "Move 1 copy"]);
    fireEvent.click(within(dialog).getByRole("button", { name: "Move 1 copy" }));
    await vi.waitFor(() => expect(api.removeDuplicates).toHaveBeenCalledWith(1, [2]));
    expect(await screen.findByText("No duplicates in the library folders")).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Duplicates/ })).toBeNull();
  });

  it("list what became of each copy when one was not moved", async () => {
    const three = dupGroup(
      true,
      [1, 2, 3].map((id) => dupCopy(dupRow(id, `f${id}.png`))),
    );
    const { fake } = await started([three]);
    fake.duplicates.refusals.set(3, "too_large_for_bin");
    await open();
    fireEvent.click(screen.getByRole("button", { name: "Move the other 2 to the recycle bin" }));
    fireEvent.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "Move 2 copies" }));
    expect(await screen.findByText("1 of 2 copies was not moved.")).toBeTruthy();
    const results = screen.getByRole("table", { name: "What became of each copy" });
    expect(
      within(results)
        .getAllByRole("columnheader")
        .map((h) => h.textContent),
    ).toEqual(["Copy", "Result"]);
    expect(within(results).getByText("In the recycle bin")).toBeTruthy();
    expect(within(results).getByText("Not moved: it is too large for the recycle bin")).toBeTruthy();
  });

  it("say when deleting is off, without the move, and open Settings at Files", async () => {
    const { set, tabs } = await started([chain()], false);
    await open();
    expect(screen.queryByRole("button", { name: /Move the other/ })).toBeNull();
    expect(screen.queryByText(/gets from the other/)).toBeNull();
    expect(within(card("8841_p0.jpg")).getByText("Not answered")).toBeTruthy();
    const bin = within(card("8841_p0.jpg")).getByRole("button", { name: "To the recycle bin" });
    expect(bin.getAttribute("aria-disabled")).toBe("true");
    expect(bin.getAttribute("title")).toBe("Switched off in Settings");
    fireEvent.click(screen.getByRole("button", { name: "Open Settings" }));
    expect(tabs.activeTab()?.kind).toBe("settings");
    expect(set.section.value).toBe("files");
  });

  it("answer keep all, and show when there is none left", async () => {
    const { api } = await started([chain()]);
    await open();
    fireEvent.click(screen.getByRole("button", { name: "Keep all" }));
    expect(await screen.findByText("No duplicates in the library folders")).toBeTruthy();
    expect(api.keepAllDuplicates).toHaveBeenCalledWith([11, 12, 13]);
  });
});

describe("every exact group at once (board 173)", () => {
  it("draws the kept copy's picture first in each row", async () => {
    await started([exact(), chain()]);
    await open();
    const grid = screen.getByRole("grid", { name: "Groups of copies" });
    const rows = within(grid).getAllByRole("row").slice(1);
    expect(rows[0]?.querySelector(".dupes__thumb")).not.toBeNull();
  });

  it("keeps the suggested copy in every exact group shown after one question", async () => {
    const { api } = await started([exact(), chain()]);
    await open();
    expect(screen.queryByRole("button", { name: /Keep the suggested copy/ })).toBeNull();
    fireEvent.click(
      within(screen.getByRole("radiogroup", { name: "Which duplicates" })).getByRole("radio", {
        name: "The same file",
      }),
    );
    const button = await screen.findByRole("button", { name: "Keep the suggested copy in the 1 exact group…" });
    fireEvent.click(button);
    const dialog = await screen.findByRole("dialog", { name: "Keep the suggested copy in 1 exact group?" });
    fireEvent.click(within(dialog).getByRole("button", { name: "Move 1 copy to the recycle bin" }));
    await vi.waitFor(() => expect(api.keepSuggestedInExact).toHaveBeenCalledTimes(1));
    expect(api.keepSuggestedInExact.mock.calls[0]?.[0].kind).toBe("exact");
    expect(await screen.findByText("1 copy moved to the recycle bin from 1 exact group")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Undo" })).toBeTruthy();
  });

  it("says in its toast the copies that stayed where they were", async () => {
    const { api } = await started([exact(), chain()]);
    api.keepSuggestedInExact.mockResolvedValueOnce({ groups: 3, recycled: 4, bytes: 10, left: 2 });
    await open();
    fireEvent.click(
      within(screen.getByRole("radiogroup", { name: "Which duplicates" })).getByRole("radio", {
        name: "The same file",
      }),
    );
    fireEvent.click(await screen.findByRole("button", { name: "Keep the suggested copy in the 1 exact group…" }));
    const dialog = await screen.findByRole("dialog", { name: "Keep the suggested copy in 1 exact group?" });
    fireEvent.click(within(dialog).getByRole("button", { name: "Move 1 copy to the recycle bin" }));
    expect(
      await screen.findByText(
        "4 copies moved to the recycle bin from 3 exact groups; 2 stayed where they were: the recycle bin refused them, or they changed on disk",
      ),
    ).toBeTruthy();
  });

  it("greys the button with its reason while deleting is off", async () => {
    await started([exact()], false);
    await open();
    fireEvent.click(
      within(screen.getByRole("radiogroup", { name: "Which duplicates" })).getByRole("radio", {
        name: "The same file",
      }),
    );
    const button = await screen.findByRole("button", { name: "Keep the suggested copy in the 1 exact group…" });
    expect(button.getAttribute("aria-disabled")).toBe("true");
    expect(button.title).toBe("Moving files to the recycle bin is switched off in Settings › Files.");
  });
});

describe("an undo run elsewhere", () => {
  it("reads the groups again when the import is undone from its toast in Settings", async () => {
    const { api, fake } = await started([exact(), chain()]);
    await open();
    expect(kinds()).toHaveLength(2);
    const ex = await import("../exchange");
    fake.exchange.undoable = 9;
    fake.duplicates.groups = [chain()];
    api.duplicateGroups.mockClear();
    await ex.undoImport(9);
    expect(api.undoStep).toHaveBeenCalledWith(9);
    await vi.waitFor(() => expect(kinds()).toHaveLength(1));
    expect(api.duplicateGroups).toHaveBeenCalled();
  });
});

describe("one copy at a time (board 51)", () => {
  it("keeps a copy with D, and moves one to the bin after a question, greyed in its place", async () => {
    const { api } = await started([chain()]);
    await open();
    const screenRoot = document.querySelector<HTMLElement>(".dupes");
    if (!screenRoot) throw new Error("no screen");
    fireEvent.keyDown(screenRoot, { key: "ArrowRight" });
    fireEvent.keyDown(screenRoot, { key: "d" });
    await vi.waitFor(() => expect(api.keepCopy).toHaveBeenCalledWith(12));
    expect(await within(card("8841_p0.jpg")).findByText("Not removed · your answer")).toBeTruthy();
    fireEvent.click(within(card("image (14).webp")).getByRole("button", { name: "To the recycle bin" }));
    const dialog = await screen.findByRole("dialog");
    expect(
      within(dialog)
        .getAllByRole("button")
        .map((b) => b.textContent),
    ).toEqual(["Cancel", "Move to the recycle bin"]);
    fireEvent.click(within(dialog).getByRole("button", { name: "Move to the recycle bin" }));
    const binned = card("image (14).webp");
    // The tile says where it went at its top left, the status says it too; the card itself is not dimmed.
    expect(await within(binned).findAllByText("In the recycle bin")).toHaveLength(2);
    expect(binned.querySelector(".ap-tile--gone .ap-tile__gone")?.textContent).toBe("In the recycle bin");
    expect(binned.querySelector(".ap-tile--cut")).toBeNull();
    expect(binned.className).toBe("dupes__copy ap-ring-inset");
    expect(api.removeDuplicates).toHaveBeenCalledWith(11, [13]);
  });

  it("finds by a copy's kind with the switch", async () => {
    await started([exact(), chain()]);
    await open();
    fireEvent.click(
      within(screen.getByRole("radiogroup", { name: "Which duplicates" })).getByRole("radio", {
        name: "The same picture",
      }),
    );
    await vi.waitFor(() => expect(kinds()).toEqual(["The same picture"]));
  });
});

describe("the look-only viewer over the copies (board 57)", () => {
  it("opens on a double-click over the group's copies, steps through them, and Escape leaves the copy ended on under the cursor", async () => {
    const { dupes } = await started([chain()]);
    const { Viewer } = await import("./Viewer");
    render(<Viewer />);
    const v = await import("../viewer");
    await open();
    const tile = card("8841_p0.jpg").querySelector(".ap-tile");
    if (!tile) throw new Error("no tile");
    fireEvent.dblClick(tile);
    await screen.findByText("Look only");
    expect(v.ids()).toEqual([11, 12, 13]);
    expect(v.file()).toBe(12);
    expect(screen.getByRole("button", { name: "Duplicates" })).toBeTruthy();
    await vi.waitFor(() => {
      fireEvent.keyDown(window, { key: "ArrowRight" }); // once the viewer listens to the keys
      expect(v.file()).toBe(13);
    });
    fireEvent.keyDown(window, { key: "Delete" });
    expect(dupes.binning.value).toBe(0);
    fireEvent.keyDown(window, { key: "Escape" });
    expect(v.isOpen()).toBe(false);
    expect(dupes.cursor.value).toBe(13);
    expect(screen.getByText("3 copies of the same picture")).toBeTruthy();
  });
});

describe("several copies picked (board 107)", () => {
  it("draws the ring on the picked, not on the marked copy, and from two picked the bar answers them", async () => {
    const { api } = await started([chain()]);
    await open();
    expect(card("aemeath.jpg").querySelector(".ap-tile--selected")).toBeNull();
    fireEvent.click(card("8841_p0.jpg"));
    expect(screen.queryByRole("toolbar", { name: "The copies selected" })).toBeNull();
    fireEvent.click(card("image (14).webp"), { ctrlKey: true });
    const bar = await screen.findByRole("toolbar", { name: "The copies selected" });
    expect(within(bar).getByText("2 of 3 copies selected")).toBeTruthy();
    expect(card("8841_p0.jpg").querySelector(".ap-tile--selected")).not.toBeNull();
    const copies = screen.getByRole("listbox", { name: "Copies" });
    expect(copies.getAttribute("aria-multiselectable")).toBe("true");
    const said = within(copies)
      .getAllByRole("option")
      .map((o) => [o.getAttribute("aria-label"), o.getAttribute("aria-selected")]);
    expect(said).toContainEqual(["8841_p0.jpg", "true"]);
    expect(said).toContainEqual(["aemeath.jpg", "false"]);
    fireEvent.click(within(bar).getByRole("button", { name: "Move these 2 to the recycle bin" }));
    const dialog = await screen.findByRole("dialog");
    expect(within(dialog).getAllByRole("button")[0]?.textContent).toBe("Cancel");
    fireEvent.click(within(dialog).getByRole("button", { name: "Move 2 copies" }));
    await vi.waitFor(() => expect(api.removeDuplicates).toHaveBeenCalledWith(11, [12, 13]));
  });

  it("greys These to the bin while the marked copy is picked, with its reason; Escape unpicks before it goes back", async () => {
    const { tabs } = await started([chain()]);
    await open();
    fireEvent.click(card("aemeath.jpg"));
    fireEvent.click(card("8841_p0.jpg"), { shiftKey: true });
    const bin = await screen.findByRole("button", { name: "Move these 2 to the recycle bin" });
    expect(bin.getAttribute("aria-disabled")).toBe("true");
    expect(bin.getAttribute("title")).toMatch(/Keep this one instead on another copy first/);
    const root = document.querySelector<HTMLElement>(".dupes");
    if (!root) throw new Error("no screen");
    fireEvent.keyDown(root, { key: "Escape" });
    expect(screen.queryByRole("toolbar", { name: "The copies selected" })).toBeNull();
    expect(tabs.duplicatesShown()).toBe(true);
    fireEvent.keyDown(root, { key: "Escape" });
    expect(tabs.duplicatesShown()).toBe(false);
  });
});
